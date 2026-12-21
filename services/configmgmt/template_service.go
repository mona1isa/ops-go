package configmgmt

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// TemplateService 配置模板/版本/发布/回滚/变更记录
type TemplateService struct{}

func loadTemplateById(id int) (*models.OpsConfigTemplate, error) {
	if id <= 0 {
		return nil, nil
	}
	var t models.OpsConfigTemplate
	err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&t).Error
	if isRecordNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func loadTemplateVersionById(id int) (*models.OpsConfigTemplateVersion, error) {
	if id <= 0 {
		return nil, nil
	}
	var v models.OpsConfigTemplateVersion
	err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&v).Error
	if isRecordNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func templateVersionStats(templateIds []int) (count map[int]int, maxNo map[int]int, noByID map[int]int, err error) {
	count = map[int]int{}
	maxNo = map[int]int{}
	noByID = map[int]int{}
	if len(templateIds) == 0 {
		return
	}
	var rows []models.OpsConfigTemplateVersion
	if err = models.DB.Select("id, template_id, version_no").
		Where("template_id IN ? AND del_flag = ?", templateIds, "0").Find(&rows).Error; err != nil {
		return
	}
	for _, v := range rows {
		count[v.TemplateId]++
		if v.VersionNo > maxNo[v.TemplateId] {
			maxNo[v.TemplateId] = v.VersionNo
		}
		noByID[v.ID] = v.VersionNo
	}
	return
}

func toTemplateRow(t *models.OpsConfigTemplate, count, maxNo map[int]int, noByID map[int]int) api.TemplateRow {
	return api.TemplateRow{
		Id:                 t.ID,
		Name:               t.Name,
		Category:           t.Category,
		Description:        t.Description,
		Enabled:            t.Enabled,
		PublishedVersionId: t.PublishedVersionId,
		PublishedVersionNo: noByID[t.PublishedVersionId],
		PublishedAt:        t.PublishedAt,
		PublishedBy:        t.PublishedBy,
		VersionCount:       count[t.ID],
		UpdatedAt:          t.UpdatedAt,
	}
}

func validateTemplateMeta(name, category, description, enabled string, existing *models.OpsConfigTemplate) (string, string, string, string, error) {
	nameV := strings.TrimSpace(name)
	if nameV == "" {
		return "", "", "", "", badRequest("模板名称不能为空")
	}
	if utf8.RuneCountInString(nameV) > 64 {
		return "", "", "", "", badRequest("模板名称不能超过 64 个字符")
	}
	catV := strings.TrimSpace(category)
	if utf8.RuneCountInString(catV) > 32 {
		return "", "", "", "", badRequest("模板分类不能超过 32 个字符")
	}
	descV := strings.TrimSpace(description)
	if utf8.RuneCountInString(descV) > 500 {
		return "", "", "", "", badRequest("模板说明不能超过 500 个字符")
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
		return "", "", "", "", badRequest("enabled 仅支持 '1' 或 '0'")
	}
	return nameV, catV, descV, enabledV, nil
}

func validateRemark(remark string) (string, error) {
	remark = strings.TrimSpace(remark)
	if remark == "" {
		return "", badRequest("变更说明不能为空")
	}
	if utf8.RuneCountInString(remark) > MaxRemarkRunes {
		return "", badRequest("变更说明不能超过 500 个字符")
	}
	return remark, nil
}

// Page 分页查询配置模板
func (s *TemplateService) Page(pageNum, pageSize int, keyword, category, enabled string) (models.PageResult[api.TemplateRow], error) {
	if enabled != "" && !ValidFlag(enabled) {
		return models.PageResult[api.TemplateRow]{}, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	pageNum, pageSize = normalizePage(pageNum, pageSize)
	kw := strings.ToLower(strings.TrimSpace(keyword))
	cat := strings.TrimSpace(category)
	result, err := models.Paginate[models.OpsConfigTemplate](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if enabled != "" {
			db = db.Where("enabled = ?", enabled)
		}
		if cat != "" {
			db = db.Where("category = ?", cat)
		}
		if kw != "" {
			db = db.Where("(LOWER(name) LIKE ? OR LOWER(description) LIKE ?)", "%"+kw+"%", "%"+kw+"%")
		}
		return db.Order("updated_at desc, id desc")
	})
	if err != nil {
		logErr("查询配置模板失败", err)
		return models.PageResult[api.TemplateRow]{}, errors.New("查询配置模板失败")
	}
	ids := make([]int, 0, len(result.Data))
	for i := range result.Data {
		ids = append(ids, result.Data[i].ID)
	}
	count, maxNo, noByID, err := templateVersionStats(ids)
	if err != nil {
		logErr("查询配置模板版本统计失败", err)
		return models.PageResult[api.TemplateRow]{}, errors.New("查询配置模板失败")
	}
	out := models.PageResult[api.TemplateRow]{
		Total: result.Total, PageNum: result.PageNum, PageSize: result.PageSize, TotalPage: result.TotalPage,
		Data: make([]api.TemplateRow, 0, len(result.Data)),
	}
	for i := range result.Data {
		out.Data = append(out.Data, toTemplateRow(&result.Data[i], count, maxNo, noByID))
	}
	return out, nil
}

// Detail 模板详情（versionId 缺省取发布版本，无发布版本取最新版本）
func (s *TemplateService) Detail(id, versionId int) (*api.TemplateDetailResponse, error) {
	tpl, err := loadTemplateById(id)
	if err != nil {
		return nil, errors.New("查询配置模板失败")
	}
	if tpl == nil {
		return nil, badRequest("配置模板不存在")
	}
	count, maxNo, noByID, err := templateVersionStats([]int{tpl.ID})
	if err != nil {
		return nil, errors.New("查询配置模板失败")
	}
	row := toTemplateRow(tpl, count, maxNo, noByID)
	var version *models.OpsConfigTemplateVersion
	switch {
	case versionId > 0:
		v, err := loadTemplateVersionById(versionId)
		if err != nil {
			return nil, errors.New("查询模板版本失败")
		}
		if v == nil || v.TemplateId != tpl.ID {
			return nil, badRequest("模板版本不存在")
		}
		version = v
	case tpl.PublishedVersionId > 0:
		v, err := loadTemplateVersionById(tpl.PublishedVersionId)
		if err != nil {
			return nil, errors.New("查询模板版本失败")
		}
		if v != nil && v.TemplateId == tpl.ID {
			version = v
		}
	}
	if version == nil {
		var v models.OpsConfigTemplateVersion
		err := models.DB.Where("template_id = ? AND del_flag = ?", tpl.ID, "0").
			Order("version_no desc").First(&v).Error
		if err == nil {
			version = &v
		} else if !isRecordNotFound(err) {
			return nil, errors.New("查询模板版本失败")
		}
	}
	resp := &api.TemplateDetailResponse{
		Template:           row,
		LatestVersionNo:    maxNo[tpl.ID],
		PublishedVersionId: tpl.PublishedVersionId,
	}
	if version != nil {
		resp.Version = &api.TemplateVersionDetail{
			Id: version.ID, VersionNo: version.VersionNo, Content: version.Content,
			VariableDefs: version.VariableDefs, Remark: version.Remark,
			CreatedBy: version.CreateBy, CreatedAt: version.CreatedAt,
		}
	}
	return resp, nil
}

// Add 创建模板 + 版本 1（未发布）
func (s *TemplateService) Add(req *api.TemplateAddRequest, actor *Actor) (*api.TemplateAddResponse, error) {
	name, cat, desc, enabled, err := validateTemplateMeta(req.Name, req.Category, req.Description, req.Enabled, nil)
	if err != nil {
		return nil, err
	}
	remark, err := validateRemark(req.Remark)
	if err != nil {
		return nil, err
	}
	defs, _, err := ValidateTemplateContentAndDefs(req.Content, req.VariableDefs)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsConfigTemplate{}).
		Where("name = ? AND del_flag = ?", name, "0").Count(&nameCount).Error; err != nil {
		return nil, errors.New("检查模板名称失败")
	}
	if nameCount > 0 {
		return nil, badRequest("配置模板名称已存在")
	}
	defsJSON := variableDefsToJSON(defs)
	resp := &api.TemplateAddResponse{}
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		t := models.OpsConfigTemplate{Name: name, Category: cat, Description: desc, Enabled: enabled}
		t.DelFlag = "0"
		t.CreateBy = actor.UserName
		if err := tx.Create(&t).Error; err != nil {
			return err
		}
		v := models.OpsConfigTemplateVersion{TemplateId: t.ID, VersionNo: 1, Content: req.Content, VariableDefs: defsJSON}
		v.Remark = remark
		v.DelFlag = "0"
		v.CreateBy = actor.UserName
		if err := tx.Create(&v).Error; err != nil {
			return err
		}
		resp.Id, resp.VersionId, resp.VersionNo = t.ID, v.ID, v.VersionNo
		return nil
	})
	if txErr != nil {
		if isDuplicateKey(txErr) {
			return nil, conflict("模板或版本冲突，请刷新后重试")
		}
		logErr("新增配置模板失败", txErr)
		return nil, errors.New("新增配置模板失败")
	}
	return resp, nil
}

// Edit 编辑模板元数据（不产生新版本）
func (s *TemplateService) Edit(req *api.TemplateEditRequest, actor *Actor) error {
	tpl, err := loadTemplateById(req.Id)
	if err != nil {
		return errors.New("查询配置模板失败")
	}
	if tpl == nil {
		return badRequest("配置模板不存在")
	}
	name, cat, desc, enabled, err := validateTemplateMeta(req.Name, req.Category, req.Description, req.Enabled, tpl)
	if err != nil {
		return err
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsConfigTemplate{}).
		Where("name = ? AND del_flag = ? AND id <> ?", name, "0", req.Id).Count(&nameCount).Error; err != nil {
		return errors.New("检查模板名称失败")
	}
	if nameCount > 0 {
		return badRequest("配置模板名称已存在")
	}
	if err := models.DB.Model(&models.OpsConfigTemplate{}).Where("id = ? AND del_flag = ?", req.Id, "0").
		Updates(map[string]any{
			"name": name, "category": cat, "description": desc, "enabled": enabled, "update_by": actor.UserName,
		}).Error; err != nil {
		logErr("编辑配置模板失败", err)
		return errors.New("编辑配置模板失败")
	}
	return nil
}

// Delete 删除模板（被未删除配置项引用时拒绝）
func (s *TemplateService) Delete(id int) error {
	tpl, err := loadTemplateById(id)
	if err != nil {
		return errors.New("查询配置模板失败")
	}
	if tpl == nil {
		return badRequest("配置模板不存在")
	}
	var bindingNames []string
	if err := models.DB.Model(&models.OpsConfigBinding{}).
		Where("template_id = ? AND del_flag = ?", id, "0").Pluck("name", &bindingNames).Error; err != nil {
		return errors.New("检查配置项引用失败")
	}
	if len(bindingNames) > 0 {
		return badRequest(fmt.Sprintf("该配置模板正被配置项「%s」引用，不可删除", strings.Join(bindingNames, "、")))
	}
	if err := models.DB.Model(&models.OpsConfigTemplate{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		logErr("删除配置模板失败", err)
		return errors.New("删除配置模板失败")
	}
	return nil
}

// SaveVersion 保存不可变新版本（version_no = 当前最大 +1）
func (s *TemplateService) SaveVersion(req *api.TemplateVersionSaveRequest, actor *Actor) (*api.VersionSaveResponse, error) {
	tpl, err := loadTemplateById(req.TemplateId)
	if err != nil {
		return nil, errors.New("查询配置模板失败")
	}
	if tpl == nil {
		return nil, badRequest("配置模板不存在")
	}
	remark, err := validateRemark(req.Remark)
	if err != nil {
		return nil, err
	}
	defs, _, err := ValidateTemplateContentAndDefs(req.Content, req.VariableDefs)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	defsJSON := variableDefsToJSON(defs)
	resp := &api.VersionSaveResponse{}
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		var maxNo int
		if err := tx.Model(&models.OpsConfigTemplateVersion{}).
			Where("template_id = ? AND del_flag = ?", tpl.ID, "0").
			Select("COALESCE(MAX(version_no), 0)").Scan(&maxNo).Error; err != nil {
			return err
		}
		v := models.OpsConfigTemplateVersion{
			TemplateId: tpl.ID, VersionNo: maxNo + 1, Content: req.Content, VariableDefs: defsJSON,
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
		logErr("保存模板版本失败", txErr)
		return nil, errors.New("保存模板版本失败")
	}
	return resp, nil
}

// VersionList 版本列表（按 versionNo 倒序）
func (s *TemplateService) VersionList(templateId int) ([]api.VersionListItem, error) {
	tpl, err := loadTemplateById(templateId)
	if err != nil {
		return nil, errors.New("查询配置模板失败")
	}
	if tpl == nil {
		return nil, badRequest("配置模板不存在")
	}
	var versions []models.OpsConfigTemplateVersion
	if err := models.DB.Where("template_id = ? AND del_flag = ?", templateId, "0").
		Order("version_no desc").Find(&versions).Error; err != nil {
		return nil, errors.New("查询模板版本失败")
	}
	out := make([]api.VersionListItem, 0, len(versions))
	for i := range versions {
		v := &versions[i]
		out = append(out, api.VersionListItem{
			Id: v.ID, VersionNo: v.VersionNo, Remark: v.Remark,
			CreatedBy: v.CreateBy, CreatedAt: v.CreatedAt, Published: v.ID == tpl.PublishedVersionId,
		})
	}
	return out, nil
}

// VersionDetail 版本详情（版本必须属于该模板）
func (s *TemplateService) VersionDetail(templateId, versionId int) (*api.TemplateVersionDetail, error) {
	var v models.OpsConfigTemplateVersion
	err := models.DB.Where("id = ? AND template_id = ? AND del_flag = ?", versionId, templateId, "0").
		First(&v).Error
	if isRecordNotFound(err) {
		return nil, badRequest("模板版本不存在")
	}
	if err != nil {
		return nil, errors.New("查询模板版本失败")
	}
	return &api.TemplateVersionDetail{
		Id: v.ID, VersionNo: v.VersionNo, Content: v.Content, VariableDefs: v.VariableDefs,
		Remark: v.Remark, CreatedBy: v.CreateBy, CreatedAt: v.CreatedAt,
	}, nil
}

// VersionDiff 内容行级 diff + 变量定义 diff
func (s *TemplateService) VersionDiff(templateId, fromVersionId, toVersionId int) (*api.VersionDiffResponse, error) {
	var fromV, toV models.OpsConfigTemplateVersion
	if err := models.DB.Where("id = ? AND template_id = ? AND del_flag = ?", fromVersionId, templateId, "0").
		First(&fromV).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("原版本不存在")
		}
		return nil, errors.New("查询模板版本失败")
	}
	if err := models.DB.Where("id = ? AND template_id = ? AND del_flag = ?", toVersionId, templateId, "0").
		First(&toV).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("目标版本不存在")
		}
		return nil, errors.New("查询模板版本失败")
	}
	diffRes, err := UnifiedDiff(fmt.Sprintf("v%d", fromV.VersionNo), fmt.Sprintf("v%d", toV.VersionNo), fromV.Content, toV.Content)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	fromDefs, err := ParseVariableDefs(fromV.VariableDefs)
	if err != nil {
		return nil, badRequest("原版本变量定义解析失败：" + err.Error())
	}
	toDefs, err := ParseVariableDefs(toV.VariableDefs)
	if err != nil {
		return nil, badRequest("目标版本变量定义解析失败：" + err.Error())
	}
	varDiffs := DiffVariableDefs(fromDefs, toDefs)
	vars := make([]api.KeyDiffItem, 0, len(varDiffs))
	for _, d := range varDiffs {
		vars = append(vars, api.KeyDiffItem{Name: d.Name, Change: d.Change, From: d.From, To: d.To})
	}
	return &api.VersionDiffResponse{
		From:      api.VersionRef{VersionId: fromV.ID, VersionNo: fromV.VersionNo},
		To:        api.VersionRef{VersionId: toV.ID, VersionNo: toV.VersionNo},
		Content:   api.ContentDiff{Unified: diffRes.Unified, Added: diffRes.Added, Removed: diffRes.Removed, Changed: diffRes.Changed},
		Variables: vars,
	}, nil
}

// Publish 发布/回滚：目标版本号小于当前发布版本号判定为 rollback；CAS 防并发发布
func (s *TemplateService) Publish(req *api.TemplatePublishRequest, actor *Actor) (*api.PublishResponse, error) {
	tpl, err := loadTemplateById(req.TemplateId)
	if err != nil {
		return nil, errors.New("查询配置模板失败")
	}
	if tpl == nil {
		return nil, badRequest("配置模板不存在")
	}
	var target models.OpsConfigTemplateVersion
	if err := models.DB.Where("id = ? AND template_id = ? AND del_flag = ?", req.VersionId, tpl.ID, "0").
		First(&target).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("目标版本不存在或不属于该模板")
		}
		return nil, errors.New("查询模板版本失败")
	}
	currentNo := 0
	if tpl.PublishedVersionId > 0 {
		current, err := loadTemplateVersionById(tpl.PublishedVersionId)
		if err != nil {
			return nil, errors.New("查询当前发布版本失败")
		}
		if current != nil {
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
	oldPublishedId := tpl.PublishedVersionId
	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsConfigTemplate{}).
			Where("id = ? AND published_version_id = ? AND del_flag = ?", tpl.ID, oldPublishedId, "0").
			Updates(map[string]any{
				"published_version_id": target.ID,
				"published_at":         now,
				"published_by":         actor.UserName,
				"update_by":            actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return conflict("发布状态已变化，请刷新后重试")
		}
		chg := models.OpsConfigTemplateChange{
			TemplateId:    tpl.ID,
			Action:        action,
			FromVersionId: oldPublishedId,
			FromVersionNo: currentNo,
			ToVersionId:   target.ID,
			ToVersionNo:   target.VersionNo,
			OperatorId:    actor.UserId,
			OperatorName:  actor.UserName,
		}
		chg.Remark = remark
		chg.DelFlag = "0"
		chg.CreateBy = actor.UserName
		return tx.Create(&chg).Error
	})
	if txErr != nil {
		var bizErr *BizError
		if errors.As(txErr, &bizErr) {
			return nil, txErr
		}
		logErr("发布配置模板失败", txErr)
		return nil, errors.New("发布配置模板失败")
	}
	return &api.PublishResponse{Action: action}, nil
}

// RenderPreview 模板渲染预览（未保存草稿或已保存版本）
func (s *TemplateService) RenderPreview(req *api.TemplateRenderPreviewRequest, actor *Actor) (*api.RenderPreviewResponse, error) {
	resp := &api.RenderPreviewResponse{
		Variables: []api.VariableSourceItem{}, Errors: []string{}, Warnings: []string{},
	}
	content := req.Content
	defsRaw := req.VariableDefs
	if strings.TrimSpace(content) == "" {
		var ver *models.OpsConfigTemplateVersion
		switch {
		case req.VersionId > 0:
			v, err := loadTemplateVersionById(req.VersionId)
			if err != nil {
				return nil, errors.New("查询模板版本失败")
			}
			if v == nil || (req.TemplateId > 0 && v.TemplateId != req.TemplateId) {
				return nil, badRequest("模板版本不存在")
			}
			ver = v
		case req.TemplateId > 0:
			tpl, err := loadTemplateById(req.TemplateId)
			if err != nil {
				return nil, errors.New("查询配置模板失败")
			}
			if tpl == nil {
				return nil, badRequest("配置模板不存在")
			}
			if tpl.PublishedVersionId > 0 {
				v, err := loadTemplateVersionById(tpl.PublishedVersionId)
				if err != nil {
					return nil, errors.New("查询模板版本失败")
				}
				if v != nil && v.TemplateId == tpl.ID {
					ver = v
				}
			}
			if ver == nil {
				var v models.OpsConfigTemplateVersion
				err := models.DB.Where("template_id = ? AND del_flag = ?", tpl.ID, "0").
					Order("version_no desc").First(&v).Error
				if err == nil {
					ver = &v
				} else if !isRecordNotFound(err) {
					return nil, errors.New("查询模板版本失败")
				}
			}
			if ver == nil {
				return nil, badRequest("模板尚未保存版本，无法预览")
			}
		default:
			return nil, badRequest("请提供模板内容或版本ID")
		}
		content = ver.Content
		if strings.TrimSpace(defsRaw) == "" {
			defsRaw = ver.VariableDefs
		}
	}

	parsed, err := ParseTemplate(content)
	if err != nil {
		resp.Errors = append(resp.Errors, err.Error())
		return resp, nil
	}
	defs, err := ParseVariableDefs(defsRaw)
	if err != nil {
		resp.Errors = append(resp.Errors, err.Error())
		return resp, nil
	}
	normDefs, err := NormalizeVariableDefs(defs)
	if err != nil {
		resp.Errors = append(resp.Errors, err.Error())
		return resp, nil
	}
	if err := ValidateTemplateVariableRefs(parsed.Vars(), normDefs); err != nil {
		resp.Errors = append(resp.Errors, strings.Split(err.Error(), "；")...)
		return resp, nil
	}
	usedNames := make([]string, 0, len(parsed.Vars()))
	usedSet := map[string]bool{}
	for _, ref := range parsed.Vars() {
		if !usedSet[ref.Name] {
			usedSet[ref.Name] = true
			usedNames = append(usedNames, ref.Name)
		}
	}
	for _, d := range normDefs {
		if !usedSet[d.Name] {
			resp.Warnings = append(resp.Warnings, fmt.Sprintf("变量 %s 未在模板中使用", d.Name))
		}
	}

	var varSetValues map[string]string
	var varSetSensitive map[string]bool
	if req.VarSetId > 0 {
		vals, sens, err := loadVarSetPlain(req.VarSetId)
		if err != nil {
			resp.Errors = append(resp.Errors, err.Error())
			return resp, nil
		}
		varSetValues, varSetSensitive = vals, sens
	}
	if len(req.Overrides) > 0 {
		if err := ValidateOverridesMap(req.Overrides); err != nil {
			resp.Errors = append(resp.Errors, err.Error())
			return resp, nil
		}
	}
	var hostVars map[string]string
	if req.HostId > 0 {
		var host models.OpsInstance
		err := models.DB.Where("id = ? AND del_flag = ?", req.HostId, "0").First(&host).Error
		if isRecordNotFound(err) {
			resp.Errors = append(resp.Errors, "示例主机不存在")
			return resp, nil
		}
		if err != nil {
			return nil, errors.New("查询示例主机失败")
		}
		if host.Status != "1" {
			resp.Errors = append(resp.Errors, "示例主机已停用")
			return resp, nil
		}
		if !actor.IsSuperAdmin {
			allowed, err := authorizedInstanceIDs(actor)
			if err != nil {
				return nil, errors.New("查询主机授权失败")
			}
			if !allowed[host.ID] {
				return nil, forbidden("无权使用该示例主机")
			}
		}
		hostVars = map[string]string{
			"host.id":   strconv.Itoa(host.ID),
			"host.name": host.Name,
			"host.ip":   host.Ip,
			"host.os":   host.Os,
		}
	}

	results, values, secrets, err := ResolveVariables(ResolveInput{
		Defs:            normDefs,
		Used:            usedNames,
		VarSet:          varSetValues,
		VarSetSensitive: varSetSensitive,
		Overrides:       req.Overrides,
		Host:            hostVars,
	})
	if err != nil {
		resp.Errors = append(resp.Errors, err.Error())
		return resp, nil
	}
	rendered, _, err := parsed.Render(values)
	if err != nil {
		resp.Errors = append(resp.Errors, err.Error())
		return resp, nil
	}
	masked := len(secrets) > 0
	resp.Rendered = MaskSensitive(rendered, secrets)
	resp.Masked = masked
	resp.Variables = toVariableSourceItems(results)
	return resp, nil
}

// Options 模板下拉（启用模板；未发布的也返回，publishedVersionId=0）
func (s *TemplateService) Options() ([]api.TemplateOption, error) {
	var templates []models.OpsConfigTemplate
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").
		Order("id asc").Find(&templates).Error; err != nil {
		return nil, errors.New("查询配置模板下拉失败")
	}
	ids := make([]int, 0, len(templates))
	for i := range templates {
		ids = append(ids, templates[i].ID)
	}
	_, maxNo, noByID, err := templateVersionStats(ids)
	if err != nil {
		return nil, errors.New("查询配置模板下拉失败")
	}
	out := make([]api.TemplateOption, 0, len(templates))
	for i := range templates {
		t := &templates[i]
		_ = maxNo
		out = append(out, api.TemplateOption{
			Id: t.ID, Name: t.Name, PublishedVersionId: t.PublishedVersionId,
			PublishedVersionNo: noByID[t.PublishedVersionId], Enabled: t.Enabled,
		})
	}
	return out, nil
}

func normalizePage(pageNum, pageSize int) (int, int) {
	if pageNum <= 0 {
		pageNum = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return pageNum, pageSize
}
