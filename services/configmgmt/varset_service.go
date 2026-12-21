package configmgmt

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// VarSetService 变量集 CRUD、敏感值加密/掩码
type VarSetService struct{}

func parseVarSetItems(raw string) ([]VarSetItem, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return []VarSetItem{}, nil
	}
	var items []VarSetItem
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return nil, fmt.Errorf("变量集数据格式不合法")
	}
	if items == nil {
		items = []VarSetItem{}
	}
	return items, nil
}

func marshalVarSetItems(items []VarSetItem) string {
	if items == nil {
		items = []VarSetItem{}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func convertVarSetRequests(items []api.VarSetItemRequest) []VarSetItem {
	out := make([]VarSetItem, 0, len(items))
	for _, it := range items {
		out = append(out, VarSetItem{Name: it.Name, Value: it.Value, Sensitive: it.Sensitive})
	}
	return out
}

func validateVarSetMeta(name, description, enabled string, existing *models.OpsConfigVarSet) (string, string, string, error) {
	nameV := strings.TrimSpace(name)
	if nameV == "" {
		return "", "", "", badRequest("变量集名称不能为空")
	}
	if utf8.RuneCountInString(nameV) > 64 {
		return "", "", "", badRequest("变量集名称不能超过 64 个字符")
	}
	descV := strings.TrimSpace(description)
	if utf8.RuneCountInString(descV) > 500 {
		return "", "", "", badRequest("变量集说明不能超过 500 个字符")
	}
	enabledV := strings.TrimSpace(enabled)
	if enabledV == "" {
		if existing != nil {
			enabledV = existing.Enabled
		} else {
			enabledV = "1"
		}
	}
	if !ValidFlag(enabledV) {
		return "", "", "", badRequest("enabled 仅支持 '1' 或 '0'")
	}
	return nameV, descV, enabledV, nil
}

// Page 变量集分页
func (s *VarSetService) Page(pageNum, pageSize int, keyword, enabled string) (models.PageResult[api.VarSetRow], error) {
	if enabled != "" && !ValidFlag(enabled) {
		return models.PageResult[api.VarSetRow]{}, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	pageNum, pageSize = normalizePage(pageNum, pageSize)
	kw := strings.ToLower(strings.TrimSpace(keyword))
	result, err := models.Paginate[models.OpsConfigVarSet](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if enabled != "" {
			db = db.Where("enabled = ?", enabled)
		}
		if kw != "" {
			db = db.Where("(LOWER(name) LIKE ? OR LOWER(description) LIKE ?)", "%"+kw+"%", "%"+kw+"%")
		}
		return db.Order("updated_at desc, id desc")
	})
	if err != nil {
		logErr("查询变量集失败", err)
		return models.PageResult[api.VarSetRow]{}, errors.New("查询变量集失败")
	}
	out := models.PageResult[api.VarSetRow]{
		Total: result.Total, PageNum: result.PageNum, PageSize: result.PageSize, TotalPage: result.TotalPage,
		Data: make([]api.VarSetRow, 0, len(result.Data)),
	}
	for i := range result.Data {
		row := &result.Data[i]
		items, _ := parseVarSetItems(row.Vars)
		sensitiveCount := 0
		for _, it := range items {
			if it.Sensitive {
				sensitiveCount++
			}
		}
		out.Data = append(out.Data, api.VarSetRow{
			Id: row.ID, Name: row.Name, Description: row.Description, Enabled: row.Enabled,
			VarCount: len(items), SensitiveCount: sensitiveCount, UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

// Detail 变量集详情（敏感值恒 ******）
func (s *VarSetService) Detail(id int) (*api.VarSetDetail, error) {
	var row models.OpsConfigVarSet
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&row).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("变量集不存在")
		}
		return nil, errors.New("查询变量集失败")
	}
	items, err := parseVarSetItems(row.Vars)
	if err != nil {
		return nil, errors.New("变量集数据格式不合法")
	}
	view := MaskVarSetItems(items)
	vars := make([]api.VarSetViewItem, 0, len(view))
	for _, v := range view {
		vars = append(vars, api.VarSetViewItem{Name: v.Name, Value: v.Value, Sensitive: v.Sensitive, HasValue: v.HasValue})
	}
	return &api.VarSetDetail{Id: row.ID, Name: row.Name, Description: row.Description, Enabled: row.Enabled, Vars: vars}, nil
}

// Add 新增变量集（敏感值加密存储）
func (s *VarSetService) Add(req *api.VarSetAddRequest, actor *Actor) (int, error) {
	name, desc, enabled, err := validateVarSetMeta(req.Name, req.Description, req.Enabled, nil)
	if err != nil {
		return 0, err
	}
	items := convertVarSetRequests(req.Vars)
	if err := ValidateVarSetItems(items); err != nil {
		return 0, badRequest(err.Error())
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsConfigVarSet{}).
		Where("name = ? AND del_flag = ?", name, "0").Count(&nameCount).Error; err != nil {
		return 0, errors.New("检查变量集名称失败")
	}
	if nameCount > 0 {
		return 0, badRequest("变量集名称已存在")
	}
	stored := make([]VarSetItem, 0, len(items))
	for _, it := range items {
		it.Name = strings.TrimSpace(it.Name)
		if it.Sensitive && it.Value != "" {
			enc, err := encryptSecret(it.Value)
			if err != nil {
				return 0, errors.New("加密敏感变量失败")
			}
			it.Value = enc
		}
		stored = append(stored, it)
	}
	row := models.OpsConfigVarSet{Name: name, Description: desc, Vars: marshalVarSetItems(stored), Enabled: enabled}
	row.DelFlag = "0"
	row.CreateBy = actor.UserName
	if err := models.DB.Create(&row).Error; err != nil {
		logErr("新增变量集失败", err)
		return 0, errors.New("新增变量集失败")
	}
	return row.ID, nil
}

// Edit 编辑变量集：****** 且原值为敏感时保持原密文；空串清空；敏感开关变更需显式新值
func (s *VarSetService) Edit(req *api.VarSetEditRequest, actor *Actor) error {
	var existing models.OpsConfigVarSet
	if err := models.DB.Where("id = ? AND del_flag = ?", req.Id, "0").First(&existing).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("变量集不存在")
		}
		return errors.New("查询变量集失败")
	}
	name, desc, enabled, err := validateVarSetMeta(req.Name, req.Description, req.Enabled, &existing)
	if err != nil {
		return err
	}
	incoming := convertVarSetRequests(req.Vars)
	if err := ValidateVarSetItems(incoming); err != nil {
		return badRequest(err.Error())
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsConfigVarSet{}).
		Where("name = ? AND del_flag = ? AND id <> ?", name, "0", req.Id).Count(&nameCount).Error; err != nil {
		return errors.New("检查变量集名称失败")
	}
	if nameCount > 0 {
		return badRequest("变量集名称已存在")
	}
	origItems, err := parseVarSetItems(existing.Vars)
	if err != nil {
		return errors.New("变量集数据格式不合法")
	}
	origByName := map[string]VarSetItem{}
	for _, it := range origItems {
		origByName[it.Name] = it
	}
	stored := make([]VarSetItem, 0, len(incoming))
	for _, in := range incoming {
		item := VarSetItem{Name: strings.TrimSpace(in.Name), Sensitive: in.Sensitive}
		val := in.Value
		orig, hasOrig := origByName[item.Name]
		if val == "******" {
			// 只有「原值为敏感且本次仍为敏感」才保留原密文；其余视为空
			if hasOrig && orig.Sensitive && item.Sensitive && orig.Value != "" {
				item.Value = orig.Value
			} else {
				item.Value = ""
			}
		} else if item.Sensitive {
			if val != "" {
				enc, encErr := encryptSecret(val)
				if encErr != nil {
					return errors.New("加密敏感变量失败")
				}
				item.Value = enc
			} else {
				item.Value = ""
			}
		} else {
			item.Value = val
		}
		stored = append(stored, item)
	}
	if err := models.DB.Model(&models.OpsConfigVarSet{}).Where("id = ? AND del_flag = ?", req.Id, "0").
		Updates(map[string]any{
			"name": name, "description": desc, "enabled": enabled,
			"vars": marshalVarSetItems(stored), "update_by": actor.UserName,
		}).Error; err != nil {
		logErr("编辑变量集失败", err)
		return errors.New("编辑变量集失败")
	}
	return nil
}

// Delete 删除变量集（被配置项引用时拒绝）
func (s *VarSetService) Delete(id int) error {
	var row models.OpsConfigVarSet
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&row).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("变量集不存在")
		}
		return errors.New("查询变量集失败")
	}
	var bindingNames []string
	if err := models.DB.Model(&models.OpsConfigBinding{}).
		Where("var_set_id = ? AND del_flag = ?", id, "0").Pluck("name", &bindingNames).Error; err != nil {
		return errors.New("检查配置项引用失败")
	}
	if len(bindingNames) > 0 {
		return badRequest(fmt.Sprintf("该变量集正被配置项「%s」引用，不可删除", strings.Join(bindingNames, "、")))
	}
	if err := models.DB.Model(&models.OpsConfigVarSet{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		logErr("删除变量集失败", err)
		return errors.New("删除变量集失败")
	}
	return nil
}

// Toggle 启停变量集
func (s *VarSetService) Toggle(id int, enabled string) error {
	if !ValidFlag(enabled) {
		return badRequest("enabled 仅支持 '1' 或 '0'")
	}
	var row models.OpsConfigVarSet
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&row).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("变量集不存在")
		}
		return errors.New("查询变量集失败")
	}
	if err := models.DB.Model(&models.OpsConfigVarSet{}).Where("id = ?", id).
		Update("enabled", enabled).Error; err != nil {
		logErr("启停变量集失败", err)
		return errors.New("启停变量集失败")
	}
	return nil
}

// Options 启用变量集下拉（只返回变量名，不返回值）
func (s *VarSetService) Options() ([]api.VarSetOption, error) {
	var rows []models.OpsConfigVarSet
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").
		Order("id asc").Find(&rows).Error; err != nil {
		return nil, errors.New("查询变量集下拉失败")
	}
	out := make([]api.VarSetOption, 0, len(rows))
	for i := range rows {
		items, _ := parseVarSetItems(rows[i].Vars)
		names := make([]string, 0, len(items))
		for _, it := range items {
			names = append(names, it.Name)
		}
		out = append(out, api.VarSetOption{Id: rows[i].ID, Name: rows[i].Name, VarNames: names})
	}
	return out, nil
}

// loadVarSetPlain 加载启用变量集并解密敏感值（仅内存使用）。返回值为明文映射与敏感标记映射。
func loadVarSetPlain(id int) (map[string]string, map[string]bool, error) {
	var row models.OpsConfigVarSet
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&row).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, nil, badRequest("变量集不存在")
		}
		return nil, nil, errors.New("查询变量集失败")
	}
	if row.Enabled != "1" {
		return nil, nil, badRequest("变量集已停用")
	}
	items, err := parseVarSetItems(row.Vars)
	if err != nil {
		return nil, nil, errors.New("变量集数据格式不合法")
	}
	values := make(map[string]string, len(items))
	sensitive := make(map[string]bool, len(items))
	for _, it := range items {
		sensitive[it.Name] = it.Sensitive
		if it.Sensitive {
			if it.Value == "" {
				values[it.Name] = ""
				continue
			}
			plain, decErr := decryptSecret(it.Value)
			if decErr != nil {
				log.Printf("解密变量集敏感变量 %s 失败\n", it.Name)
				return nil, nil, errors.New("解密变量集敏感变量失败，请检查加密密钥或重新填写该变量")
			}
			values[it.Name] = plain
		} else {
			values[it.Name] = it.Value
		}
	}
	return values, sensitive, nil
}
