package configmgmt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/utils"
	"gorm.io/gorm"
)

// AnsibleService Playbook/版本/发布/环境检测/执行记录。
type AnsibleService struct{}

var (
	ansibleStatusMu    sync.Mutex
	ansibleStatusCache AnsibleStatus
	ansibleStatusAt    time.Time

	ansibleCancelMu sync.Mutex
	ansibleCancels  = map[int]context.CancelFunc{}

	// ansibleSem 控制同时运行的 Ansible 进程数（超出的 run 在 goroutine 内排队）。
	ansibleSem = make(chan struct{}, AnsibleMaxConcurrent)
)

func loadPlaybookById(id int) (*models.OpsAnsiblePlaybook, error) {
	if id <= 0 {
		return nil, nil
	}
	var p models.OpsAnsiblePlaybook
	err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&p).Error
	if isRecordNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func loadPlaybookVersionById(id int) (*models.OpsAnsiblePlaybookVersion, error) {
	if id <= 0 {
		return nil, nil
	}
	var v models.OpsAnsiblePlaybookVersion
	err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&v).Error
	if isRecordNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func playbookVersionStats(playbookIds []int) (count map[int]int, maxNo map[int]int, noByID map[int]int, err error) {
	count = map[int]int{}
	maxNo = map[int]int{}
	noByID = map[int]int{}
	if len(playbookIds) == 0 {
		return
	}
	var rows []models.OpsAnsiblePlaybookVersion
	if err = models.DB.Select("id, playbook_id, version_no").
		Where("playbook_id IN ? AND del_flag = ?", playbookIds, "0").Find(&rows).Error; err != nil {
		return
	}
	for _, v := range rows {
		count[v.PlaybookId]++
		if v.VersionNo > maxNo[v.PlaybookId] {
			maxNo[v.PlaybookId] = v.VersionNo
		}
		noByID[v.ID] = v.VersionNo
	}
	return
}

func toAnsibleRow(p *models.OpsAnsiblePlaybook, count, maxNo, noByID map[int]int) api.AnsibleRow {
	return api.AnsibleRow{
		Id:                 p.ID,
		Name:               p.Name,
		Description:        p.Description,
		Enabled:            p.Enabled,
		PublishedVersionId: p.PublishedVersionId,
		PublishedVersionNo: noByID[p.PublishedVersionId],
		PublishedAt:        p.PublishedAt,
		PublishedBy:        p.PublishedBy,
		VersionCount:       count[p.ID],
		UpdatedAt:          p.UpdatedAt,
	}
}

func validatePlaybookMeta(name, description, enabled string, existing *models.OpsAnsiblePlaybook) (string, string, string, error) {
	nameV := strings.TrimSpace(name)
	if nameV == "" {
		return "", "", "", badRequest("Playbook 名称不能为空")
	}
	if utf8.RuneCountInString(nameV) > 64 {
		return "", "", "", badRequest("Playbook 名称不能超过 64 个字符")
	}
	descV := strings.TrimSpace(description)
	if utf8.RuneCountInString(descV) > 500 {
		return "", "", "", badRequest("Playbook 说明不能超过 500 个字符")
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

func normalizePlaybookVersionContent(content, defaultVarsRaw string) (string, error) {
	if err := ValidatePlaybookYAML(content); err != nil {
		return "", err
	}
	defs, err := ParseDefaultVars(defaultVarsRaw)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(defs)
	if err != nil {
		return "", fmt.Errorf("默认变量序列化失败")
	}
	return string(b), nil
}

// Page Playbook 分页
func (s *AnsibleService) Page(pageNum, pageSize int, keyword, enabled string) (models.PageResult[api.AnsibleRow], error) {
	if enabled != "" && !ValidFlag(enabled) {
		return models.PageResult[api.AnsibleRow]{}, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	pageNum, pageSize = normalizePage(pageNum, pageSize)
	kw := strings.ToLower(strings.TrimSpace(keyword))
	result, err := models.Paginate[models.OpsAnsiblePlaybook](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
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
		logErr("查询 Ansible Playbook 失败", err)
		return models.PageResult[api.AnsibleRow]{}, errors.New("查询 Ansible Playbook 失败")
	}
	ids := make([]int, 0, len(result.Data))
	for i := range result.Data {
		ids = append(ids, result.Data[i].ID)
	}
	count, maxNo, noByID, err := playbookVersionStats(ids)
	if err != nil {
		logErr("查询 Playbook 版本统计失败", err)
		return models.PageResult[api.AnsibleRow]{}, errors.New("查询 Ansible Playbook 失败")
	}
	out := models.PageResult[api.AnsibleRow]{
		Total: result.Total, PageNum: result.PageNum, PageSize: result.PageSize, TotalPage: result.TotalPage,
		Data: make([]api.AnsibleRow, 0, len(result.Data)),
	}
	for i := range result.Data {
		out.Data = append(out.Data, toAnsibleRow(&result.Data[i], count, maxNo, noByID))
	}
	return out, nil
}

// Detail Playbook 详情（versionId 缺省取发布版本，无发布版本取最新版本）
func (s *AnsibleService) Detail(id, versionId int) (*api.AnsibleDetailResponse, error) {
	pb, err := loadPlaybookById(id)
	if err != nil {
		return nil, errors.New("查询 Ansible Playbook 失败")
	}
	if pb == nil {
		return nil, badRequest("Playbook 不存在")
	}
	count, maxNo, noByID, err := playbookVersionStats([]int{pb.ID})
	if err != nil {
		return nil, errors.New("查询 Ansible Playbook 失败")
	}
	row := toAnsibleRow(pb, count, maxNo, noByID)
	var version *models.OpsAnsiblePlaybookVersion
	switch {
	case versionId > 0:
		v, err := loadPlaybookVersionById(versionId)
		if err != nil {
			return nil, errors.New("查询 Playbook 版本失败")
		}
		if v == nil || v.PlaybookId != pb.ID {
			return nil, badRequest("Playbook 版本不存在")
		}
		version = v
	case pb.PublishedVersionId > 0:
		v, err := loadPlaybookVersionById(pb.PublishedVersionId)
		if err != nil {
			return nil, errors.New("查询 Playbook 版本失败")
		}
		if v != nil && v.PlaybookId == pb.ID {
			version = v
		}
	}
	if version == nil {
		var v models.OpsAnsiblePlaybookVersion
		err := models.DB.Where("playbook_id = ? AND del_flag = ?", pb.ID, "0").
			Order("version_no desc").First(&v).Error
		if err == nil {
			version = &v
		} else if !isRecordNotFound(err) {
			return nil, errors.New("查询 Playbook 版本失败")
		}
	}
	resp := &api.AnsibleDetailResponse{
		Playbook:           row,
		LatestVersionNo:    maxNo[pb.ID],
		PublishedVersionId: pb.PublishedVersionId,
	}
	if version != nil {
		resp.Version = &api.AnsibleVersionDetail{
			Id: version.ID, VersionNo: version.VersionNo, Content: version.Content,
			DefaultVars: version.DefaultVars, Remark: version.Remark,
			CreatedBy: version.CreateBy, CreatedAt: version.CreatedAt,
		}
	}
	return resp, nil
}

// Add 创建 Playbook + 版本 1（未发布）
func (s *AnsibleService) Add(req *api.AnsibleAddRequest, actor *Actor) (*api.AnsibleAddResponse, error) {
	if actor == nil {
		return nil, forbidden("无法识别当前用户")
	}
	name, desc, enabled, err := validatePlaybookMeta(req.Name, req.Description, req.Enabled, nil)
	if err != nil {
		return nil, err
	}
	remark, err := validateRemark(req.Remark)
	if err != nil {
		return nil, err
	}
	defaultVars, err := normalizePlaybookVersionContent(req.Content, req.DefaultVars)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsAnsiblePlaybook{}).
		Where("name = ? AND del_flag = ?", name, "0").Count(&nameCount).Error; err != nil {
		return nil, errors.New("检查 Playbook 名称失败")
	}
	if nameCount > 0 {
		return nil, badRequest("Playbook 名称已存在")
	}
	resp := &api.AnsibleAddResponse{}
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		p := models.OpsAnsiblePlaybook{Name: name, Description: desc, Enabled: enabled}
		p.DelFlag = "0"
		p.CreateBy = actor.UserName
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		v := models.OpsAnsiblePlaybookVersion{PlaybookId: p.ID, VersionNo: 1, Content: req.Content, DefaultVars: defaultVars}
		v.Remark = remark
		v.DelFlag = "0"
		v.CreateBy = actor.UserName
		if err := tx.Create(&v).Error; err != nil {
			return err
		}
		resp.Id, resp.VersionId, resp.VersionNo = p.ID, v.ID, v.VersionNo
		return nil
	})
	if txErr != nil {
		if isDuplicateKey(txErr) {
			return nil, conflict("Playbook 或版本冲突，请刷新后重试")
		}
		logErr("新增 Playbook 失败", txErr)
		return nil, errors.New("新增 Playbook 失败")
	}
	return resp, nil
}

// Edit 编辑 Playbook 元数据
func (s *AnsibleService) Edit(req *api.AnsibleEditRequest, actor *Actor) error {
	if actor == nil {
		return forbidden("无法识别当前用户")
	}
	pb, err := loadPlaybookById(req.Id)
	if err != nil {
		return errors.New("查询 Ansible Playbook 失败")
	}
	if pb == nil {
		return badRequest("Playbook 不存在")
	}
	name, desc, enabled, err := validatePlaybookMeta(req.Name, req.Description, req.Enabled, pb)
	if err != nil {
		return err
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsAnsiblePlaybook{}).
		Where("name = ? AND del_flag = ? AND id <> ?", name, "0", req.Id).Count(&nameCount).Error; err != nil {
		return errors.New("检查 Playbook 名称失败")
	}
	if nameCount > 0 {
		return badRequest("Playbook 名称已存在")
	}
	if err := models.DB.Model(&models.OpsAnsiblePlaybook{}).Where("id = ? AND del_flag = ?", req.Id, "0").
		Updates(map[string]any{
			"name": name, "description": desc, "enabled": enabled, "update_by": actor.UserName,
		}).Error; err != nil {
		logErr("编辑 Playbook 失败", err)
		return errors.New("编辑 Playbook 失败")
	}
	return nil
}

// Delete 删除 Playbook（存在 pending/running 执行时拒绝）
func (s *AnsibleService) Delete(id int) error {
	pb, err := loadPlaybookById(id)
	if err != nil {
		return errors.New("查询 Ansible Playbook 失败")
	}
	if pb == nil {
		return badRequest("Playbook 不存在")
	}
	var runCount int64
	if err := models.DB.Model(&models.OpsAnsibleRun{}).
		Where("playbook_id = ? AND status IN ? AND del_flag = ?", id, []string{AnsibleRunPending, AnsibleRunRunning}, "0").
		Count(&runCount).Error; err != nil {
		return errors.New("检查执行记录失败")
	}
	if runCount > 0 {
		return badRequest("该 Playbook 存在待执行或运行中的执行记录，不可删除")
	}
	if err := models.DB.Model(&models.OpsAnsiblePlaybook{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		logErr("删除 Playbook 失败", err)
		return errors.New("删除 Playbook 失败")
	}
	return nil
}

// SaveVersion 保存不可变新版本
func (s *AnsibleService) SaveVersion(req *api.AnsibleVersionSaveRequest, actor *Actor) (*api.VersionSaveResponse, error) {
	if actor == nil {
		return nil, forbidden("无法识别当前用户")
	}
	pb, err := loadPlaybookById(req.PlaybookId)
	if err != nil {
		return nil, errors.New("查询 Ansible Playbook 失败")
	}
	if pb == nil {
		return nil, badRequest("Playbook 不存在")
	}
	remark, err := validateRemark(req.Remark)
	if err != nil {
		return nil, err
	}
	defaultVars, err := normalizePlaybookVersionContent(req.Content, req.DefaultVars)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	resp := &api.VersionSaveResponse{}
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		var maxNo int
		if err := tx.Model(&models.OpsAnsiblePlaybookVersion{}).
			Where("playbook_id = ? AND del_flag = ?", pb.ID, "0").
			Select("COALESCE(MAX(version_no), 0)").Scan(&maxNo).Error; err != nil {
			return err
		}
		v := models.OpsAnsiblePlaybookVersion{
			PlaybookId: pb.ID, VersionNo: maxNo + 1, Content: req.Content, DefaultVars: defaultVars,
		}
		v.Remark = remark
		v.DelFlag = "0"
		v.CreateBy = actor.UserName
		if err := tx.Create(&v).Error; err != nil {
			return err
		}
		resp.VersionId, resp.VersionNo = v.ID, v.VersionNo
		return nil
	})
	if txErr != nil {
		if isDuplicateKey(txErr) {
			return nil, conflict("版本冲突，请刷新后重试")
		}
		logErr("保存 Playbook 版本失败", txErr)
		return nil, errors.New("保存 Playbook 版本失败")
	}
	return resp, nil
}

// VersionList 版本列表（按 versionNo 倒序）
func (s *AnsibleService) VersionList(playbookId int) ([]api.VersionListItem, error) {
	pb, err := loadPlaybookById(playbookId)
	if err != nil {
		return nil, errors.New("查询 Ansible Playbook 失败")
	}
	if pb == nil {
		return nil, badRequest("Playbook 不存在")
	}
	var versions []models.OpsAnsiblePlaybookVersion
	if err := models.DB.Where("playbook_id = ? AND del_flag = ?", playbookId, "0").
		Order("version_no desc").Find(&versions).Error; err != nil {
		return nil, errors.New("查询 Playbook 版本失败")
	}
	out := make([]api.VersionListItem, 0, len(versions))
	for i := range versions {
		v := &versions[i]
		out = append(out, api.VersionListItem{
			Id: v.ID, VersionNo: v.VersionNo, Remark: v.Remark,
			CreatedBy: v.CreateBy, CreatedAt: v.CreatedAt, Published: v.ID == pb.PublishedVersionId,
		})
	}
	return out, nil
}

// VersionDetail 版本详情（版本必须属于该 Playbook）
func (s *AnsibleService) VersionDetail(playbookId, versionId int) (*api.AnsibleVersionDetail, error) {
	var v models.OpsAnsiblePlaybookVersion
	err := models.DB.Where("id = ? AND playbook_id = ? AND del_flag = ?", versionId, playbookId, "0").
		First(&v).Error
	if isRecordNotFound(err) {
		return nil, badRequest("Playbook 版本不存在")
	}
	if err != nil {
		return nil, errors.New("查询 Playbook 版本失败")
	}
	return &api.AnsibleVersionDetail{
		Id: v.ID, VersionNo: v.VersionNo, Content: v.Content, DefaultVars: v.DefaultVars,
		Remark: v.Remark, CreatedBy: v.CreateBy, CreatedAt: v.CreatedAt,
	}, nil
}

// VersionDiff 内容行级 diff + default_vars 键级 diff
func (s *AnsibleService) VersionDiff(playbookId, fromVersionId, toVersionId int) (*api.VersionDiffResponse, error) {
	var fromV, toV models.OpsAnsiblePlaybookVersion
	if err := models.DB.Where("id = ? AND playbook_id = ? AND del_flag = ?", fromVersionId, playbookId, "0").
		First(&fromV).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("原版本不存在")
		}
		return nil, errors.New("查询 Playbook 版本失败")
	}
	if err := models.DB.Where("id = ? AND playbook_id = ? AND del_flag = ?", toVersionId, playbookId, "0").
		First(&toV).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("目标版本不存在")
		}
		return nil, errors.New("查询 Playbook 版本失败")
	}
	diffRes, err := UnifiedDiff(fmt.Sprintf("v%d", fromV.VersionNo), fmt.Sprintf("v%d", toV.VersionNo), fromV.Content, toV.Content)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	fromDefs, err := ParseDefaultVars(fromV.DefaultVars)
	if err != nil {
		return nil, badRequest("原版本默认变量解析失败：" + err.Error())
	}
	toDefs, err := ParseDefaultVars(toV.DefaultVars)
	if err != nil {
		return nil, badRequest("目标版本默认变量解析失败：" + err.Error())
	}
	keyDiffs := DiffDefaultVars(fromDefs, toDefs)
	vars := make([]api.KeyDiffItem, 0, len(keyDiffs))
	for _, d := range keyDiffs {
		vars = append(vars, api.KeyDiffItem{Name: d.Name, Change: d.Change, From: d.From, To: d.To})
	}
	return &api.VersionDiffResponse{
		From:      api.VersionRef{VersionId: fromV.ID, VersionNo: fromV.VersionNo},
		To:        api.VersionRef{VersionId: toV.ID, VersionNo: toV.VersionNo},
		Content:   api.ContentDiff{Unified: diffRes.Unified, Added: diffRes.Added, Removed: diffRes.Removed, Changed: diffRes.Changed},
		Variables: vars,
	}, nil
}

// Publish 发布/回滚（按目标版本号与当前发布版本号判定动作）
func (s *AnsibleService) Publish(req *api.AnsiblePublishRequest, actor *Actor) (*api.PublishResponse, error) {
	if actor == nil {
		return nil, forbidden("无法识别当前用户")
	}
	pb, err := loadPlaybookById(req.PlaybookId)
	if err != nil {
		return nil, errors.New("查询 Ansible Playbook 失败")
	}
	if pb == nil {
		return nil, badRequest("Playbook 不存在")
	}
	var target models.OpsAnsiblePlaybookVersion
	if err := models.DB.Where("id = ? AND playbook_id = ? AND del_flag = ?", req.VersionId, pb.ID, "0").
		First(&target).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("目标版本不存在或不属于该 Playbook")
		}
		return nil, errors.New("查询 Playbook 版本失败")
	}
	currentNo := 0
	if pb.PublishedVersionId > 0 {
		current, err := loadPlaybookVersionById(pb.PublishedVersionId)
		if err != nil {
			return nil, errors.New("查询当前发布版本失败")
		}
		if current != nil && current.PlaybookId == pb.ID {
			currentNo = current.VersionNo
		}
	}
	action := ChangeActionPublish
	if target.VersionNo < currentNo {
		action = ChangeActionRollback
	}
	remark := strings.TrimSpace(req.Remark)
	if utf8.RuneCountInString(remark) > MaxRemarkRunes {
		return nil, badRequest("发布备注不能超过 500 个字符")
	}
	oldPublishedId := pb.PublishedVersionId
	now := time.Now()
	res := models.DB.Model(&models.OpsAnsiblePlaybook{}).
		Where("id = ? AND published_version_id = ? AND del_flag = ?", pb.ID, oldPublishedId, "0").
		Updates(map[string]any{
			"published_version_id": target.ID,
			"published_at":         now,
			"published_by":         actor.UserName,
			"update_by":            actor.UserName,
		})
	if res.Error != nil {
		logErr("发布 Playbook 失败", res.Error)
		return nil, errors.New("发布 Playbook 失败")
	}
	if res.RowsAffected == 0 {
		return nil, conflict("发布状态已变化，请刷新后重试")
	}
	_ = remark
	return &api.PublishResponse{Action: action}, nil
}

// Status 检测 ansible-playbook 环境（60 秒缓存）
func (s *AnsibleService) Status() AnsibleStatus {
	ansibleStatusMu.Lock()
	defer ansibleStatusMu.Unlock()
	if !ansibleStatusAt.IsZero() && time.Since(ansibleStatusAt) < 60*time.Second {
		return ansibleStatusCache
	}
	st := DetectAnsibleStatus()
	ansibleStatusCache = st
	ansibleStatusAt = time.Now()
	return st
}

// ValidateExtraVars 校验 extraVars：数量/大小限制、简单值、不能覆盖敏感变量。
func ValidateExtraVars(extraVars map[string]any, sensitiveNames map[string]bool) error {
	if len(extraVars) == 0 {
		return nil
	}
	if len(extraVars) > MaxExtraVars {
		return fmt.Errorf("额外变量数量不能超过 %d", MaxExtraVars)
	}
	for name, val := range extraVars {
		if sensitiveNames != nil && sensitiveNames[name] {
			return fmt.Errorf("敏感变量 %s 不能通过请求覆盖，请保存到变量集", name)
		}
		if err := ValidateSimpleJSONValue(val); err != nil {
			return fmt.Errorf("额外变量 %s 的值不合法：%s", name, err.Error())
		}
	}
	b, err := json.Marshal(extraVars)
	if err != nil {
		return fmt.Errorf("额外变量序列化失败")
	}
	if len(b) > MaxExtraVarsBytes {
		return fmt.Errorf("额外变量总大小不能超过 %dKB", MaxExtraVarsBytes/1024)
	}
	return nil
}

// MaskOutput 对输出中的敏感值做子串替换掩码（展示/审计用）。
func MaskOutput(output string, secrets []string) string {
	return MaskSensitiveText(output, secrets)
}

type ansibleVarSet struct {
	values    map[string]string
	sensitive map[string]bool
	order     []string
}

func loadAnsibleVarSet(varSetId int) (*ansibleVarSet, error) {
	if varSetId <= 0 {
		return nil, nil
	}
	var row models.OpsConfigVarSet
	if err := models.DB.Where("id = ? AND del_flag = ?", varSetId, "0").First(&row).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("变量集不存在")
		}
		return nil, errors.New("查询变量集失败")
	}
	if row.Enabled != "1" {
		return nil, badRequest("变量集已停用")
	}
	items, err := parseVarSetItems(row.Vars)
	if err != nil {
		return nil, errors.New("变量集数据格式不合法")
	}
	vals := make(map[string]string, len(items))
	sens := make(map[string]bool, len(items))
	order := make([]string, 0, len(items))
	for _, it := range items {
		sens[it.Name] = it.Sensitive
		order = append(order, it.Name)
		if it.Sensitive {
			if it.Value == "" {
				vals[it.Name] = ""
				continue
			}
			plain, decErr := decryptSecret(it.Value)
			if decErr != nil {
				log.Printf("解密变量集敏感变量 %s 失败\n", it.Name)
				return nil, errors.New("解密变量集敏感变量失败，请检查加密密钥或重新填写该变量")
			}
			vals[it.Name] = plain
		} else {
			vals[it.Name] = it.Value
		}
	}
	return &ansibleVarSet{values: vals, sensitive: sens, order: order}, nil
}

type ansibleMergedVars struct {
	values  map[string]any // 真实值（含敏感值明文），仅写入 0600 临时文件
	display []api.AnsibleVarItem
	secrets []string
}

func jsonValueDisplay(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func mergeAnsibleVars(defaultVars map[string]any, vs *ansibleVarSet, extraVars map[string]any) (*ansibleMergedVars, error) {
	sensitiveNames := map[string]bool{}
	if vs != nil {
		for k, s := range vs.sensitive {
			if s {
				sensitiveNames[k] = true
			}
		}
	}
	if err := ValidateExtraVars(extraVars, sensitiveNames); err != nil {
		return nil, badRequest(err.Error())
	}
	values := make(map[string]any, len(defaultVars)+8)
	source := map[string]string{}
	for k, v := range defaultVars {
		values[k] = v
		source[k] = "default"
	}
	if vs != nil {
		for k, v := range vs.values {
			values[k] = v
			source[k] = VarSourceVarSet
		}
	}
	for k, v := range extraVars {
		values[k] = v
		source[k] = "extra"
	}
	names := make([]string, 0, len(values))
	for k := range values {
		names = append(names, k)
	}
	sort.Strings(names)
	out := &ansibleMergedVars{values: values, display: make([]api.AnsibleVarItem, 0, len(names))}
	secretSeen := map[string]bool{}
	for _, name := range names {
		val := values[name]
		isSensitive := vs != nil && vs.sensitive[name]
		shown := jsonValueDisplay(val)
		if isSensitive {
			if shown != "" {
				if !secretSeen[shown] {
					secretSeen[shown] = true
					out.secrets = append(out.secrets, shown)
				}
				shown = "******"
			}
		}
		src := source[name]
		if src == VarSourceVarSet {
			src = "varset"
		}
		out.display = append(out.display, api.AnsibleVarItem{
			Name: name, Source: src, Value: shown, Sensitive: isSensitive,
		})
	}
	return out, nil
}

func normalizeAnsibleTimeout(timeout int) (int, error) {
	if timeout == 0 {
		return AnsibleDefaultTimeout, nil
	}
	if timeout < AnsibleMinTimeout || timeout > AnsibleMaxTimeout {
		return 0, badRequest(fmt.Sprintf("超时需在 %d-%d 秒之间", AnsibleMinTimeout, AnsibleMaxTimeout))
	}
	return timeout, nil
}

func normalizeCheckMode(checkMode string) (string, error) {
	v := strings.TrimSpace(checkMode)
	if v == "" {
		return "0", nil
	}
	if !ValidFlag(v) {
		return "", badRequest("checkMode 仅支持 '1' 或 '0'")
	}
	return v, nil
}

func resolvePlaybookForExec(playbookId, versionId int) (*models.OpsAnsiblePlaybook, *models.OpsAnsiblePlaybookVersion, error) {
	pb, err := loadPlaybookById(playbookId)
	if err != nil {
		return nil, nil, errors.New("查询 Ansible Playbook 失败")
	}
	if pb == nil {
		return nil, nil, badRequest("Playbook 不存在")
	}
	var ver *models.OpsAnsiblePlaybookVersion
	if versionId > 0 {
		v, err := loadPlaybookVersionById(versionId)
		if err != nil {
			return nil, nil, errors.New("查询 Playbook 版本失败")
		}
		if v == nil || v.PlaybookId != pb.ID {
			return nil, nil, badRequest("Playbook 版本不存在或不属于该 Playbook")
		}
		ver = v
	} else {
		if pb.PublishedVersionId <= 0 {
			return nil, nil, badRequest("Playbook 尚未发布版本，请先发布")
		}
		v, err := loadPlaybookVersionById(pb.PublishedVersionId)
		if err != nil {
			return nil, nil, errors.New("查询 Playbook 版本失败")
		}
		if v == nil || v.PlaybookId != pb.ID {
			return nil, nil, badRequest("Playbook 发布版本不存在，请重新发布")
		}
		ver = v
	}
	return pb, ver, nil
}

func buildAnsibleInventoryItems(hosts []models.OpsInstance, keys map[int]models.OpsKey) []api.AnsibleInventoryItem {
	out := make([]api.AnsibleInventoryItem, 0, len(hosts))
	for _, h := range hosts {
		key := keys[h.ID]
		port := key.Port
		if port <= 0 {
			port = 22
		}
		authType := "password"
		if key.Type == 2 {
			authType = "key"
		}
		out = append(out, api.AnsibleInventoryItem{
			InstanceId: h.ID, Alias: InventoryAlias(h.ID), Name: h.Name, Ip: h.Ip,
			Port: port, User: key.User, AuthType: authType,
		})
	}
	return out
}

func playbookContentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// prepareAnsibleExecute 校验并解析执行所需的目标、凭证与变量（预览与执行共用）。
func prepareAnsibleExecute(req *api.AnsibleExecuteRequest, actor *Actor, requireEnabled bool) (*models.OpsAnsiblePlaybook, *models.OpsAnsiblePlaybookVersion, []models.OpsInstance, map[int]models.OpsKey, *ansibleMergedVars, string, string, int, error) {
	if actor == nil {
		return nil, nil, nil, nil, nil, "", "", 0, forbidden("无法识别当前用户")
	}
	pb, ver, err := resolvePlaybookForExec(req.PlaybookId, req.VersionId)
	if err != nil {
		return nil, nil, nil, nil, nil, "", "", 0, err
	}
	if requireEnabled && pb.Enabled != "1" {
		return nil, nil, nil, nil, nil, "", "", 0, badRequest("Playbook 已停用，无法发起执行")
	}
	checkMode, err := normalizeCheckMode(req.CheckMode)
	if err != nil {
		return nil, nil, nil, nil, nil, "", "", 0, err
	}
	timeout, err := normalizeAnsibleTimeout(req.Timeout)
	if err != nil {
		return nil, nil, nil, nil, nil, "", "", 0, err
	}
	targetType := strings.TrimSpace(req.TargetType)
	if targetType == "" {
		targetType = TargetTypeHost
	}
	hosts, keys, err := resolveTargetsWithAuth(actor, targetType, req.TargetIds)
	if err != nil {
		return nil, nil, nil, nil, nil, "", "", 0, err
	}
	defaultVars, err := ParseDefaultVars(ver.DefaultVars)
	if err != nil {
		return nil, nil, nil, nil, nil, "", "", 0, badRequest("Playbook 默认变量不合法：" + err.Error())
	}
	vs, err := loadAnsibleVarSet(req.VarSetId)
	if err != nil {
		return nil, nil, nil, nil, nil, "", "", 0, err
	}
	extra := req.ExtraVars
	if extra == nil {
		extra = map[string]any{}
	}
	merged, err := mergeAnsibleVars(defaultVars, vs, extra)
	if err != nil {
		return nil, nil, nil, nil, nil, "", "", 0, err
	}
	return pb, ver, hosts, keys, merged, targetType, checkMode, timeout, nil
}

// ExecutePreview 执行预览（无副作用）
func (s *AnsibleService) ExecutePreview(req *api.AnsibleExecuteRequest, actor *Actor) (*api.AnsibleExecutePreviewResponse, error) {
	_, ver, hosts, keys, merged, _, checkMode, _, err := prepareAnsibleExecute(req, actor, false)
	if err != nil {
		return nil, err
	}
	st := s.Status()
	cmd := "ansible-playbook -i <临时目录>/inventory.yml -e @<临时目录>/extra_vars.json"
	if checkMode == "1" {
		cmd += " --check"
	}
	cmd += " <临时目录>/playbook.yml"
	warnings := []string{"目标机可能需要 Python 3；没有 Python 时请使用 gather_facts: false + raw 模块"}
	if checkMode == "1" {
		warnings = append(warnings, "Check 模式为 Ansible dry-run，仅模拟不修改目标机；部分模块/命令不支持检查模式")
	}
	if !st.Available && st.Message != "" {
		warnings = append(warnings, st.Message)
	}
	return &api.AnsibleExecutePreviewResponse{
		AnsibleAvailable: st.Available,
		BinaryPath:       st.BinaryPath,
		Version:          st.Version,
		Command:          cmd,
		Playbook: api.AnsiblePlaybookRef{
			VersionId: ver.ID, VersionNo: ver.VersionNo, ContentHash: playbookContentHash(ver.Content),
		},
		PlaybookContent: ver.Content,
		Inventory:       buildAnsibleInventoryItems(hosts, keys),
		Vars:            merged.display,
		CheckMode:       checkMode == "1",
		Warnings:        warnings,
	}, nil
}

// Execute 校验后创建执行记录并异步执行
func (s *AnsibleService) Execute(req *api.AnsibleExecuteRequest, actor *Actor) (*api.AnsibleExecuteResponse, error) {
	pb, ver, _, _, merged, targetType, checkMode, timeout, err := prepareAnsibleExecute(req, actor, true)
	if err != nil {
		return nil, err
	}
	st := s.Status()
	if !st.Available {
		msg := st.Message
		if msg == "" {
			msg = ansibleMissingMessage
		}
		return nil, badRequest(msg)
	}
	extraJSON := "{}"
	if len(req.ExtraVars) > 0 {
		if b, err := json.Marshal(req.ExtraVars); err == nil {
			extraJSON = string(b)
		}
	}
	varsJSON, err := json.Marshal(merged.display)
	if err != nil {
		return nil, errors.New("序列化变量快照失败")
	}
	run := models.OpsAnsibleRun{
		PlaybookId: pb.ID, PlaybookVersionId: ver.ID, VersionNo: ver.VersionNo,
		TicketId: req.TicketId, CheckMode: checkMode, TargetType: targetType,
		TargetIds: CanonicalIDs(req.TargetIds), VarSetId: req.VarSetId,
		ExtraVars: extraJSON, VarsSnapshot: string(varsJSON), Timeout: timeout,
		Status: AnsibleRunPending, OperatorId: actor.UserId, OperatorName: actor.UserName,
	}
	run.DelFlag = "0"
	run.CreateBy = actor.UserName
	// 先占位临时 run_no 以避免唯一索引冲突（与下发任务同一模式：插入后回填正式号）
	tmpNo, err := tempTaskNo("AR")
	if err != nil {
		return nil, errors.New("生成执行号失败")
	}
	run.RunNo = tmpNo
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&run).Error; err != nil {
			return err
		}
		no := taskNo("AR", run.ID, time.Now())
		if err := tx.Model(&models.OpsAnsibleRun{}).Where("id = ?", run.ID).Update("run_no", no).Error; err != nil {
			return err
		}
		run.RunNo = no
		return nil
	}); err != nil {
		if isDuplicateKey(err) {
			return nil, conflict("创建执行记录冲突，请重试")
		}
		logErr("创建 Ansible 执行记录失败", err)
		return nil, errors.New("创建 Ansible 执行记录失败")
	}
	go func(runId int) {
		ansibleSem <- struct{}{}
		defer func() { <-ansibleSem }()
		(&AnsibleService{}).executeRun(runId)
	}(run.ID)
	return &api.AnsibleExecuteResponse{RunId: run.ID, RunNo: run.RunNo}, nil
}

type ansibleExecPlan struct {
	run     *models.OpsAnsibleRun
	version *models.OpsAnsiblePlaybookVersion
	hosts   []models.OpsInstance
	keys    map[int]models.OpsKey
	merged  *ansibleMergedVars
}

func (s *AnsibleService) executeRun(runId int) {
	var run models.OpsAnsibleRun
	if err := models.DB.Where("id = ? AND del_flag = ?", runId, "0").First(&run).Error; err != nil {
		return
	}
	if run.Status != AnsibleRunPending {
		return
	}
	now := time.Now()
	res := models.DB.Model(&models.OpsAnsibleRun{}).
		Where("id = ? AND status = ? AND del_flag = ?", runId, AnsibleRunPending, "0").
		Updates(map[string]any{"status": AnsibleRunRunning, "started_at": now})
	if res.Error != nil {
		logErr("启动 Ansible 执行失败", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		return
	}
	run.Status = AnsibleRunRunning
	run.StartedAt = &now

	failRun := func(code int, msg string) {
		fin := time.Now()
		updates := map[string]any{
			"status": AnsibleRunFailed, "exit_code": code, "error": truncateField(msg, 1000),
			"finished_at": fin,
		}
		// 同样避免覆盖 RunCancel 已写入的 cancelled 状态。
		models.DB.Model(&models.OpsAnsibleRun{}).
			Where("id = ? AND status IN ?", runId, []string{AnsibleRunPending, AnsibleRunRunning}).
			Updates(updates)
	}

	ver, err := loadPlaybookVersionById(run.PlaybookVersionId)
	if err != nil || ver == nil {
		failRun(-1, "Playbook 版本不存在")
		return
	}
	// 执行期重新解析目标与凭证（不信任创建后可能变化的环境）
	hosts, err := expandTargetHosts(run.TargetType, ParseIDs(run.TargetIds))
	if err != nil || len(hosts) == 0 {
		failRun(-1, "目标主机不存在或已停用")
		return
	}
	actor := &Actor{UserId: run.OperatorId, UserName: run.OperatorName, IsSuperAdmin: run.OperatorId == 1}
	if err := checkHostAuthorization(actor, hosts); err != nil {
		failRun(-1, err.Error())
		return
	}
	keys, err := resolveCredentials(actor, hosts)
	if err != nil {
		failRun(-1, err.Error())
		return
	}
	defaultVars, err := ParseDefaultVars(ver.DefaultVars)
	if err != nil {
		failRun(-1, "Playbook 默认变量不合法："+err.Error())
		return
	}
	vs, err := loadAnsibleVarSet(run.VarSetId)
	if err != nil {
		failRun(-1, err.Error())
		return
	}
	var extraVars map[string]any
	if strings.TrimSpace(run.ExtraVars) != "" {
		_ = json.Unmarshal([]byte(run.ExtraVars), &extraVars)
	}
	if extraVars == nil {
		extraVars = map[string]any{}
	}
	merged, err := mergeAnsibleVars(defaultVars, vs, extraVars)
	if err != nil {
		failRun(-1, err.Error())
		return
	}
	plan := &ansibleExecPlan{run: &run, version: ver, hosts: hosts, keys: keys, merged: merged}
	s.runAnsibleProcess(plan, failRun)
}

func (s *AnsibleService) runAnsibleProcess(plan *ansibleExecPlan, failRun func(code int, msg string)) {
	run := plan.run
	timeout := run.Timeout
	if timeout <= 0 {
		timeout = AnsibleDefaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	ansibleCancelMu.Lock()
	ansibleCancels[run.ID] = cancel
	ansibleCancelMu.Unlock()
	defer func() {
		ansibleCancelMu.Lock()
		delete(ansibleCancels, run.ID)
		ansibleCancelMu.Unlock()
	}()
	// 补查数据库状态：若在 CAS running 之后、取消注册之前已被取消接口置为 cancelled，直接结束
	var latest models.OpsAnsibleRun
	if err := models.DB.Select("id, status").Where("id = ?", run.ID).First(&latest).Error; err == nil && latest.Status == AnsibleRunCancelled {
		fin := time.Now()
		models.DB.Model(&models.OpsAnsibleRun{}).Where("id = ?", run.ID).Updates(map[string]any{
			"status": AnsibleRunCancelled, "error": "执行已取消", "finished_at": fin,
		})
		return
	}
	st := s.Status()
	if !st.Available || st.BinaryPath == "" {
		failRun(-1, st.Message)
		return
	}
	tmpBase := strings.TrimSpace(os.Getenv("CONFIG_TMP_DIR"))
	if tmpBase == "" {
		tmpBase = os.TempDir()
	}
	_ = os.MkdirAll(tmpBase, 0o700)
	tmpDir, err := os.MkdirTemp(tmpBase, "ops-ansible-")
	if err != nil {
		failRun(-1, "创建 Ansible 临时目录失败")
		return
	}
	defer os.RemoveAll(tmpDir)
	_ = os.Chmod(tmpDir, 0o700)

	playbookPath := filepath.Join(tmpDir, "playbook.yml")
	if err := os.WriteFile(playbookPath, []byte(plan.version.Content), 0o600); err != nil {
		failRun(-1, "写入临时 Playbook 失败")
		return
	}
	// 准备 inventory 目标：密钥写入临时私钥文件，密码写入 YAML inventory（均只在 0700 临时目录）
	targets := make([]AnsibleTarget, 0, len(plan.hosts))
	for _, h := range plan.hosts {
		key := plan.keys[h.ID]
		port := key.Port
		if port <= 0 {
			port = 22
		}
		plain, decErr := utils.DecryptKey(key.Credentials)
		if decErr != nil {
			failRun(-1, fmt.Sprintf("主机 %s 的登录凭证解密失败", h.Name))
			return
		}
		alias := InventoryAlias(h.ID)
		t := AnsibleTarget{
			InstanceId: h.ID, Alias: alias, Name: h.Name, Ip: h.Ip, Port: port,
			User: key.User, AuthType: "password", Password: plain,
		}
		if key.Type == 2 {
			keyPath := filepath.Join(tmpDir, "key_"+alias)
			if err := os.WriteFile(keyPath, []byte(plain), 0o600); err != nil {
				failRun(-1, "写入临时 SSH 密钥失败")
				return
			}
			t.AuthType = "key"
			t.KeyFile = keyPath
			t.Password = ""
		}
		targets = append(targets, t)
	}
	inventory, err := BuildInventoryYAML(targets)
	if err != nil {
		failRun(-1, "生成 inventory 失败："+err.Error())
		return
	}
	invPath := filepath.Join(tmpDir, "inventory.yml")
	if err := os.WriteFile(invPath, inventory, 0o600); err != nil {
		failRun(-1, "写入 inventory 失败")
		return
	}
	varsBytes, err := json.Marshal(plan.merged.values)
	if err != nil {
		failRun(-1, "序列化 extra_vars 失败")
		return
	}
	varsPath := filepath.Join(tmpDir, "extra_vars.json")
	if err := os.WriteFile(varsPath, varsBytes, 0o600); err != nil {
		failRun(-1, "写入 extra_vars 失败")
		return
	}
	cfg := "[defaults]\nhost_key_checking=False\nretry_files_enabled=False\ninterpreter_python=auto_silent\n"
	if err := os.WriteFile(filepath.Join(tmpDir, "ansible.cfg"), []byte(cfg), 0o600); err != nil {
		failRun(-1, "写入 ansible.cfg 失败")
		return
	}
	args := BuildAnsibleArgs(invPath, varsPath, playbookPath, FlagBool(run.CheckMode))
	env := MinimalAnsibleEnv(tmpDir)

	finish := func(status string, exitCode int, output string, truncated bool, errMsg string) {
		fin := time.Now()
		recap := ParsePlayRecap(output)
		recapJSON := ""
		if len(recap) > 0 {
			if b, err := json.Marshal(recap); err == nil {
				recapJSON = string(b)
			}
		}
		// 仅当记录仍处于 pending/running 时写入终态：RunCancel 可能已把状态置为 cancelled，
		// 此处无条件覆盖会把取消结果冲掉（取消竞态）。
		models.DB.Model(&models.OpsAnsibleRun{}).
			Where("id = ? AND status IN ?", run.ID, []string{AnsibleRunPending, AnsibleRunRunning}).
			Updates(map[string]any{
				"status": status, "exit_code": exitCode, "output": output,
				"output_truncated": BoolFlag(truncated), "host_summary": recapJSON,
				"error": truncateField(errMsg, 1000), "finished_at": fin,
			})
	}
	if ctx.Err() != nil {
		finish(AnsibleRunCancelled, 0, "", false, "执行已取消")
		return
	}
	runRes := RunAnsibleCommand(ctx, execRunner{}, st.BinaryPath, args, env, tmpDir)
	maskedOutput := MaskOutput(runRes.Output, plan.merged.secrets)
	if len(maskedOutput) > AnsibleOutputLimit {
		maskedOutput = truncateBytes(maskedOutput, AnsibleOutputLimit)
		runRes.Truncated = true
	}
	if runRes.Cancelled {
		finish(AnsibleRunCancelled, runRes.ExitCode, maskedOutput, runRes.Truncated, "执行已取消")
		return
	}
	if runRes.TimedOut {
		finish(AnsibleRunTimeout, runRes.ExitCode, maskedOutput, runRes.Truncated,
			fmt.Sprintf("执行超时（%d 秒）", timeout))
		return
	}
	if runRes.Err != nil {
		finish(AnsibleRunFailed, runRes.ExitCode, maskedOutput, runRes.Truncated,
			"执行失败："+runRes.Err.Error())
		return
	}
	if runRes.ExitCode == 0 {
		finish(AnsibleRunSuccess, 0, maskedOutput, runRes.Truncated, "")
		return
	}
	msg := fmt.Sprintf("退出码 %d", runRes.ExitCode)
	if trimmed := strings.TrimSpace(maskedOutput); trimmed != "" {
		lines := strings.Split(trimmed, "\n")
		tail := strings.TrimSpace(strings.Join(lines, "\n"))
		if utf8.RuneCountInString(tail) > 500 {
			r := []rune(tail)
			tail = string(r[len(r)-500:])
		}
		if tail != "" {
			msg += "：" + tail
		}
	}
	finish(AnsibleRunFailed, runRes.ExitCode, maskedOutput, runRes.Truncated, msg)
}

// RunPage 执行记录分页（普通用户仅本人，超管全部）
func (s *AnsibleService) RunPage(actor *Actor, req *api.AnsibleRunPageRequest) (models.PageResult[api.AnsibleRunRow], error) {
	if actor == nil {
		return models.PageResult[api.AnsibleRunRow]{}, forbidden("无法识别当前用户")
	}
	pageNum, pageSize := normalizePage(req.PageNum, req.PageSize)
	kw := strings.ToLower(strings.TrimSpace(req.Keyword))
	result, err := models.Paginate[models.OpsAnsibleRun](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if !actor.IsSuperAdmin {
			db = db.Where("operator_id = ?", actor.UserId)
		}
		if req.Status != "" {
			db = db.Where("status = ?", req.Status)
		}
		if req.PlaybookId > 0 {
			db = db.Where("playbook_id = ?", req.PlaybookId)
		}
		if req.CheckMode != "" {
			db = db.Where("check_mode = ?", req.CheckMode)
		}
		if req.StartAt > 0 {
			db = db.Where("created_at >= ?", time.Unix(req.StartAt, 0))
		}
		if req.EndAt > 0 {
			db = db.Where("created_at < ?", time.Unix(req.EndAt, 0).Add(time.Second))
		}
		if kw != "" {
			var pbIds []int
			if err := models.DB.Model(&models.OpsAnsiblePlaybook{}).
				Where("LOWER(name) LIKE ?", "%"+kw+"%").Pluck("id", &pbIds).Error; err == nil && len(pbIds) > 0 {
				db = db.Where("(LOWER(run_no) LIKE ? OR playbook_id IN ?)", "%"+kw+"%", pbIds)
			} else {
				db = db.Where("LOWER(run_no) LIKE ?", "%"+kw+"%")
			}
		}
		return db.Order("created_at desc, id desc")
	})
	if err != nil {
		logErr("查询 Ansible 执行记录失败", err)
		return models.PageResult[api.AnsibleRunRow]{}, errors.New("查询 Ansible 执行记录失败")
	}
	pbIds := make([]int, 0, len(result.Data))
	for i := range result.Data {
		pbIds = append(pbIds, result.Data[i].PlaybookId)
	}
	pbNames := map[int]string{}
	if len(pbIds) > 0 {
		var pbs []models.OpsAnsiblePlaybook
		if err := models.DB.Select("id, name").Where("id IN ?", ParseIDs(CanonicalIDs(pbIds))).Find(&pbs).Error; err == nil {
			for _, p := range pbs {
				pbNames[p.ID] = p.Name
			}
		}
	}
	out := models.PageResult[api.AnsibleRunRow]{
		Total: result.Total, PageNum: result.PageNum, PageSize: result.PageSize, TotalPage: result.TotalPage,
		Data: make([]api.AnsibleRunRow, 0, len(result.Data)),
	}
	for i := range result.Data {
		r := &result.Data[i]
		out.Data = append(out.Data, api.AnsibleRunRow{
			Id: r.ID, RunNo: r.RunNo, PlaybookId: r.PlaybookId, PlaybookName: pbNames[r.PlaybookId],
			VersionNo: r.VersionNo, CheckMode: r.CheckMode, TargetCount: len(ParseIDs(r.TargetIds)),
			VarSetId: r.VarSetId, Timeout: r.Timeout, Status: r.Status, ExitCode: r.ExitCode,
			OutputTruncated: r.OutputTruncated, TicketId: r.TicketId, OperatorName: r.OperatorName,
			StartedAt: r.StartedAt, FinishedAt: r.FinishedAt, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// RunDetail 执行详情（数据范围同 RunPage）
func (s *AnsibleService) RunDetail(actor *Actor, id int) (*api.AnsibleRunDetail, error) {
	if actor == nil {
		return nil, forbidden("无法识别当前用户")
	}
	var run models.OpsAnsibleRun
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&run).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, forbidden("执行记录不存在或无权查看")
		}
		return nil, errors.New("查询 Ansible 执行记录失败")
	}
	if !actor.IsSuperAdmin && run.OperatorId != actor.UserId {
		return nil, forbidden("执行记录不存在或无权查看")
	}
	pbName := ""
	if pb, err := loadPlaybookById(run.PlaybookId); err == nil && pb != nil {
		pbName = pb.Name
	}
	recap := make([]api.PlayRecapItem, 0)
	if strings.TrimSpace(run.HostSummary) != "" {
		var parsed []PlayRecapHost
		if err := json.Unmarshal([]byte(run.HostSummary), &parsed); err == nil {
			for _, h := range parsed {
				recap = append(recap, api.PlayRecapItem{
					Host: h.Host, Ok: h.Ok, Changed: h.Changed,
					Unreachable: h.Unreachable, Failed: h.Failed, Skipped: h.Skipped,
				})
			}
		}
	}
	targetIds := ParseIDs(run.TargetIds)
	targetSummary := make([]api.BindingTargetItem, 0, len(targetIds))
	if len(targetIds) > 0 {
		if run.TargetType == TargetTypeGroup {
			var groups []models.OpsGroup
			if err := models.DB.Where("id IN ?", targetIds).Find(&groups).Error; err == nil {
				nameByID := map[int]string{}
				for _, g := range groups {
					nameByID[g.ID] = g.Name
				}
				for _, gid := range targetIds {
					name := nameByID[gid]
					if name == "" {
						name = fmt.Sprintf("#%d", gid)
					}
					targetSummary = append(targetSummary, api.BindingTargetItem{Type: TargetTypeGroup, Id: gid, Name: name})
				}
			}
		} else {
			var hosts []models.OpsInstance
			if err := models.DB.Where("id IN ?", targetIds).Find(&hosts).Error; err == nil {
				hostByID := map[int]models.OpsInstance{}
				for _, h := range hosts {
					hostByID[h.ID] = h
				}
				for _, hid := range targetIds {
					h, ok := hostByID[hid]
					name := h.Name
					if !ok || name == "" {
						name = fmt.Sprintf("#%d", hid)
					}
					targetSummary = append(targetSummary, api.BindingTargetItem{
						Type: TargetTypeHost, Id: hid, Name: name, Ip: h.Ip,
					})
				}
			}
		}
	}
	return &api.AnsibleRunDetail{
		Id: run.ID, RunNo: run.RunNo, PlaybookId: run.PlaybookId, PlaybookName: pbName,
		PlaybookVersionId: run.PlaybookVersionId, VersionNo: run.VersionNo, TicketId: run.TicketId,
		CheckMode: run.CheckMode, TargetType: run.TargetType, TargetIds: targetIds, TargetCount: len(targetIds),
		VarSetId: run.VarSetId, ExtraVars: run.ExtraVars, VarsSnapshot: run.VarsSnapshot,
		Timeout: run.Timeout, Status: run.Status, ExitCode: run.ExitCode, Output: run.Output,
		OutputTruncated: run.OutputTruncated, HostSummary: recap, Error: run.Error,
		OperatorName: run.OperatorName, CreatedAt: run.CreatedAt,
		StartedAt: run.StartedAt, FinishedAt: run.FinishedAt, TargetSummary: targetSummary,
	}, nil
}

// RunCancel 取消执行（仅 pending/running；幂等）
func (s *AnsibleService) RunCancel(actor *Actor, id int) error {
	if actor == nil {
		return forbidden("无法识别当前用户")
	}
	var run models.OpsAnsibleRun
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&run).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("执行记录不存在")
		}
		return errors.New("查询 Ansible 执行记录失败")
	}
	if !actor.IsSuperAdmin && run.OperatorId != actor.UserId {
		return forbidden("执行记录不存在或无权操作")
	}
	if run.Status != AnsibleRunPending && run.Status != AnsibleRunRunning {
		return nil
	}
	ansibleCancelMu.Lock()
	cancel := ansibleCancels[id]
	ansibleCancelMu.Unlock()
	if cancel != nil {
		cancel()
		return nil
	}
	now := time.Now()
	models.DB.Model(&models.OpsAnsibleRun{}).
		Where("id = ? AND status IN ? AND del_flag = ?", id, []string{AnsibleRunPending, AnsibleRunRunning}, "0").
		Updates(map[string]any{"status": AnsibleRunCancelled, "error": "执行已取消", "finished_at": now})
	return nil
}

// RecoverInterruptedTasks 启动时把上次进程遗留的 running/pending 任务与执行记录标记为失败。
func RecoverInterruptedTasks() {
	if models.DB == nil {
		return
	}
	now := time.Now()
	models.DB.Model(&models.OpsConfigDeployTask{}).
		Where("status = ? AND del_flag = ?", DeployStatusRunning, "0").
		Updates(map[string]any{
			"status": DeployStatusFailed, "error": "服务重启导致任务中断", "finished_at": now,
		})
	models.DB.Model(&models.OpsAnsibleRun{}).
		Where("status IN ? AND del_flag = ?", []string{AnsibleRunPending, AnsibleRunRunning}, "0").
		Updates(map[string]any{
			"status": AnsibleRunFailed, "error": "服务重启导致任务中断", "finished_at": now,
		})
}
