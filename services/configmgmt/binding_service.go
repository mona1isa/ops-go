package configmgmt

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// BindingService 配置项 CRUD/启停
type BindingService struct{}

func loadTemplateNames(ids []int) (map[int]string, error) {
	out := map[int]string{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []models.OpsConfigTemplate
	if err := models.DB.Select("id, name").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return out, err
	}
	for i := range rows {
		out[rows[i].ID] = rows[i].Name
	}
	return out, nil
}

func loadVarSetNames(ids []int) (map[int]string, error) {
	out := map[int]string{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []models.OpsConfigVarSet
	if err := models.DB.Select("id, name").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return out, err
	}
	for i := range rows {
		out[rows[i].ID] = rows[i].Name
	}
	return out, nil
}

// templatePublishInfo 模板发布信息：已发布版本号（未发布为 0）与启用状态。
// 分别查模板与版本表，避免 JSON_*/子查询在 PG/MySQL 间的兼容差异。
type templatePublishInfo struct {
	VersionNo int
	Enabled   string
}

func loadTemplatePublishInfo(ids []int) (map[int]templatePublishInfo, error) {
	out := map[int]templatePublishInfo{}
	if len(ids) == 0 {
		return out, nil
	}
	var tpls []models.OpsConfigTemplate
	if err := models.DB.Select("id, published_version_id, enabled").Where("id IN ?", ids).Find(&tpls).Error; err != nil {
		return out, err
	}
	versionIds := make([]int, 0, len(tpls))
	for i := range tpls {
		info := templatePublishInfo{Enabled: tpls[i].Enabled}
		out[tpls[i].ID] = info
		if tpls[i].PublishedVersionId > 0 {
			versionIds = append(versionIds, tpls[i].PublishedVersionId)
		}
	}
	if len(versionIds) == 0 {
		return out, nil
	}
	var versions []models.OpsConfigTemplateVersion
	if err := models.DB.Select("id, version_no").Where("id IN ?", versionIds).Find(&versions).Error; err != nil {
		return out, err
	}
	noByID := map[int]int{}
	for i := range versions {
		noByID[versions[i].ID] = versions[i].VersionNo
	}
	for i := range tpls {
		info := out[tpls[i].ID]
		info.VersionNo = noByID[tpls[i].PublishedVersionId]
		out[tpls[i].ID] = info
	}
	return out, nil
}

func targetCountOf(targetType, targetIds string) int {
	hosts, err := expandTargetHosts(targetType, ParseIDs(targetIds))
	if err != nil {
		return 0
	}
	return len(hosts)
}

// Page 配置项分页
func (s *BindingService) Page(pageNum, pageSize int, keyword string, templateId int, enabled string) (models.PageResult[api.BindingRow], error) {
	if enabled != "" && !ValidFlag(enabled) {
		return models.PageResult[api.BindingRow]{}, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	pageNum, pageSize = normalizePage(pageNum, pageSize)
	kw := strings.ToLower(strings.TrimSpace(keyword))
	result, err := models.Paginate[models.OpsConfigBinding](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if enabled != "" {
			db = db.Where("enabled = ?", enabled)
		}
		if templateId > 0 {
			db = db.Where("template_id = ?", templateId)
		}
		if kw != "" {
			db = db.Where("LOWER(name) LIKE ?", "%"+kw+"%")
		}
		return db.Order("updated_at desc, id desc")
	})
	if err != nil {
		logErr("查询配置项失败", err)
		return models.PageResult[api.BindingRow]{}, errors.New("查询配置项失败")
	}
	tplIds := make([]int, 0, len(result.Data))
	vsIds := make([]int, 0, len(result.Data))
	for i := range result.Data {
		if result.Data[i].TemplateId > 0 {
			tplIds = append(tplIds, result.Data[i].TemplateId)
		}
		if result.Data[i].VarSetId > 0 {
			vsIds = append(vsIds, result.Data[i].VarSetId)
		}
	}
	tplNames, err := loadTemplateNames(tplIds)
	if err != nil {
		return models.PageResult[api.BindingRow]{}, errors.New("查询配置项失败")
	}
	tplPub, err := loadTemplatePublishInfo(tplIds)
	if err != nil {
		return models.PageResult[api.BindingRow]{}, errors.New("查询配置项失败")
	}
	vsNames, err := loadVarSetNames(vsIds)
	if err != nil {
		return models.PageResult[api.BindingRow]{}, errors.New("查询配置项失败")
	}
	out := models.PageResult[api.BindingRow]{
		Total: result.Total, PageNum: result.PageNum, PageSize: result.PageSize, TotalPage: result.TotalPage,
		Data: make([]api.BindingRow, 0, len(result.Data)),
	}
	for i := range result.Data {
		b := &result.Data[i]
		pub := tplPub[b.TemplateId]
		out.Data = append(out.Data, api.BindingRow{
			Id: b.ID, Name: b.Name, TemplateId: b.TemplateId, TemplateName: tplNames[b.TemplateId],
			TemplateVersionNo: pub.VersionNo, TemplateEnabled: pub.Enabled,
			VarSetId: b.VarSetId, VarSetName: vsNames[b.VarSetId], TargetType: b.TargetType,
			TargetCount: targetCountOf(b.TargetType, b.TargetIds), RemotePath: b.RemotePath,
			ValidateCmd: b.ValidateCmd, ReloadCmd: b.ReloadCmd, UseSudo: b.UseSudo,
			Enabled: b.Enabled, UpdatedAt: b.UpdatedAt,
		})
	}
	return out, nil
}

// Detail 配置项详情（全字段 + templateName/varSetName/targets/targetHosts）
func (s *BindingService) Detail(id int) (*api.BindingDetail, error) {
	var b models.OpsConfigBinding
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&b).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, badRequest("配置项不存在")
		}
		return nil, errors.New("查询配置项失败")
	}
	tplNames, _ := loadTemplateNames([]int{b.TemplateId})
	vsNames, _ := loadVarSetNames([]int{b.VarSetId})
	ids := ParseIDs(b.TargetIds)
	targets := make([]api.BindingTargetItem, 0, len(ids))
	switch b.TargetType {
	case TargetTypeHost:
		var hosts []models.OpsInstance
		if len(ids) > 0 {
			if err := models.DB.Where("id IN ?", ids).Find(&hosts).Error; err != nil {
				return nil, errors.New("查询目标主机失败")
			}
		}
		hostById := map[int]models.OpsInstance{}
		for _, h := range hosts {
			hostById[h.ID] = h
		}
		for _, id := range ids {
			h := hostById[id]
			targets = append(targets, api.BindingTargetItem{Type: TargetTypeHost, Id: id, Name: h.Name, Ip: h.Ip})
		}
	case TargetTypeGroup:
		var groups []models.OpsGroup
		if len(ids) > 0 {
			if err := models.DB.Where("id IN ?", ids).Find(&groups).Error; err != nil {
				return nil, errors.New("查询目标分组失败")
			}
		}
		groupById := map[int]models.OpsGroup{}
		for _, g := range groups {
			groupById[g.ID] = g
		}
		for _, id := range ids {
			targets = append(targets, api.BindingTargetItem{Type: TargetTypeGroup, Id: id, Name: groupById[id].Name})
		}
	}
	hostList, _ := expandTargetHosts(b.TargetType, ids)
	targetHosts := make([]api.HostBrief, 0, len(hostList))
	for _, h := range hostList {
		targetHosts = append(targetHosts, api.HostBrief{Id: h.ID, Name: h.Name, Ip: h.Ip})
	}
	return &api.BindingDetail{
		Id: b.ID, Name: b.Name,
		TemplateId: b.TemplateId, TemplateName: tplNames[b.TemplateId],
		VarSetId: b.VarSetId, VarSetName: vsNames[b.VarSetId],
		TargetType: b.TargetType, TargetIds: ids,
		RemotePath: b.RemotePath, FileMode: b.FileMode, FileOwner: b.FileOwner, FileGroup: b.FileGroup,
		UseSudo: b.UseSudo, BackupEnabled: b.BackupEnabled, BackupKeep: b.BackupKeep,
		ValidateCmd: b.ValidateCmd, ReloadCmd: b.ReloadCmd, Timeout: b.Timeout,
		Description: b.Description, Enabled: b.Enabled,
		CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
		Targets: targets, TargetHosts: targetHosts,
	}, nil
}

func normalizeBindingRequest(req *api.BindingSaveRequest) (*models.OpsConfigBinding, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, badRequest("配置项名称不能为空")
	}
	if utf8.RuneCountInString(name) > 64 {
		return nil, badRequest("配置项名称不能超过 64 个字符")
	}
	if req.TemplateId <= 0 {
		return nil, badRequest("请选择配置模板")
	}
	var tplCount int64
	if err := models.DB.Model(&models.OpsConfigTemplate{}).
		Where("id = ? AND del_flag = ?", req.TemplateId, "0").Count(&tplCount).Error; err != nil {
		return nil, errors.New("检查配置模板失败")
	}
	if tplCount == 0 {
		return nil, badRequest("配置模板不存在")
	}
	if req.VarSetId > 0 {
		var vsCount int64
		if err := models.DB.Model(&models.OpsConfigVarSet{}).
			Where("id = ? AND del_flag = ?", req.VarSetId, "0").Count(&vsCount).Error; err != nil {
			return nil, errors.New("检查变量集失败")
		}
		if vsCount == 0 {
			return nil, badRequest("变量集不存在")
		}
	}
	targetType := strings.TrimSpace(req.TargetType)
	if targetType == "" {
		targetType = TargetTypeHost
	}
	if targetType != TargetTypeHost && targetType != TargetTypeGroup {
		return nil, badRequest("目标类型不合法，仅支持 host/group")
	}
	targetIds := CanonicalIDs(req.TargetIds)
	if targetIds == "" {
		return nil, badRequest("目标不能为空")
	}
	if err := validateTargetIdsExist(targetType, ParseIDs(targetIds)); err != nil {
		return nil, badRequest(err.Error())
	}
	useSudo := strings.TrimSpace(req.UseSudo)
	if useSudo == "" {
		useSudo = "0"
	}
	if !ValidFlag(useSudo) {
		return nil, badRequest("useSudo 仅支持 '1' 或 '0'")
	}
	backupEnabled := strings.TrimSpace(req.BackupEnabled)
	if backupEnabled == "" {
		backupEnabled = "1"
	}
	if !ValidFlag(backupEnabled) {
		return nil, badRequest("backupEnabled 仅支持 '1' 或 '0'")
	}
	enabled := strings.TrimSpace(req.Enabled)
	if enabled == "" {
		enabled = "1"
	}
	if !ValidFlag(enabled) {
		return nil, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	desc := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(desc) > 500 {
		return nil, badRequest("配置项说明不能超过 500 个字符")
	}
	spec, err := NormalizeHostSpec(HostSpec{
		RemotePath:    strings.TrimSpace(req.RemotePath),
		FileMode:      strings.TrimSpace(req.FileMode),
		FileOwner:     strings.TrimSpace(req.FileOwner),
		FileGroup:     strings.TrimSpace(req.FileGroup),
		UseSudo:       FlagBool(useSudo),
		BackupEnabled: FlagBool(backupEnabled),
		BackupKeep:    req.BackupKeep,
		ValidateCmd:   strings.TrimSpace(req.ValidateCmd),
		ReloadCmd:     strings.TrimSpace(req.ReloadCmd),
		Timeout:       req.Timeout,
	})
	if err != nil {
		return nil, badRequest(err.Error())
	}
	row := &models.OpsConfigBinding{
		Name: name, TemplateId: req.TemplateId, VarSetId: req.VarSetId,
		TargetType: targetType, TargetIds: targetIds,
		RemotePath: spec.RemotePath, FileMode: spec.FileMode,
		FileOwner: spec.FileOwner, FileGroup: spec.FileGroup,
		UseSudo: BoolFlag(spec.UseSudo), BackupEnabled: BoolFlag(spec.BackupEnabled),
		BackupKeep: spec.BackupKeep, ValidateCmd: spec.ValidateCmd, ReloadCmd: spec.ReloadCmd,
		Timeout: spec.Timeout, Description: desc, Enabled: enabled,
	}
	return row, nil
}

// Add 新增配置项（保存时只校验目标存在性，授权校验在预览/确认时强制）
func (s *BindingService) Add(req *api.BindingSaveRequest, actor *Actor) (int, error) {
	row, err := normalizeBindingRequest(req)
	if err != nil {
		return 0, err
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsConfigBinding{}).
		Where("name = ? AND del_flag = ?", row.Name, "0").Count(&nameCount).Error; err != nil {
		return 0, errors.New("检查配置项名称失败")
	}
	if nameCount > 0 {
		return 0, badRequest("配置项名称已存在")
	}
	row.DelFlag = "0"
	row.CreateBy = actor.UserName
	if err := models.DB.Create(row).Error; err != nil {
		logErr("新增配置项失败", err)
		return 0, errors.New("新增配置项失败")
	}
	return row.ID, nil
}

// Edit 编辑配置项
func (s *BindingService) Edit(req *api.BindingSaveRequest, actor *Actor) error {
	if req.Id <= 0 {
		return badRequest("参数不合法：缺少配置项ID")
	}
	var existing models.OpsConfigBinding
	if err := models.DB.Where("id = ? AND del_flag = ?", req.Id, "0").First(&existing).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("配置项不存在")
		}
		return errors.New("查询配置项失败")
	}
	row, err := normalizeBindingRequest(req)
	if err != nil {
		return err
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsConfigBinding{}).
		Where("name = ? AND del_flag = ? AND id <> ?", row.Name, "0", req.Id).Count(&nameCount).Error; err != nil {
		return errors.New("检查配置项名称失败")
	}
	if nameCount > 0 {
		return badRequest("配置项名称已存在")
	}
	if err := models.DB.Model(&models.OpsConfigBinding{}).Where("id = ? AND del_flag = ?", req.Id, "0").
		Updates(map[string]any{
			"name": row.Name, "template_id": row.TemplateId, "var_set_id": row.VarSetId,
			"target_type": row.TargetType, "target_ids": row.TargetIds,
			"remote_path": row.RemotePath, "file_mode": row.FileMode,
			"file_owner": row.FileOwner, "file_group": row.FileGroup,
			"use_sudo": row.UseSudo, "backup_enabled": row.BackupEnabled, "backup_keep": row.BackupKeep,
			"validate_cmd": row.ValidateCmd, "reload_cmd": row.ReloadCmd, "timeout": row.Timeout,
			"description": row.Description, "enabled": row.Enabled, "update_by": actor.UserName,
		}).Error; err != nil {
		logErr("编辑配置项失败", err)
		return errors.New("编辑配置项失败")
	}
	return nil
}

// Delete 删除配置项（软删，不影响历史任务）
func (s *BindingService) Delete(id int) error {
	var existing models.OpsConfigBinding
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("配置项不存在")
		}
		return errors.New("查询配置项失败")
	}
	if err := models.DB.Model(&models.OpsConfigBinding{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		logErr("删除配置项失败", err)
		return errors.New("删除配置项失败")
	}
	return nil
}

// Toggle 启停配置项
func (s *BindingService) Toggle(id int, enabled string) error {
	if !ValidFlag(enabled) {
		return badRequest("enabled 仅支持 '1' 或 '0'")
	}
	var existing models.OpsConfigBinding
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("配置项不存在")
		}
		return errors.New("查询配置项失败")
	}
	if err := models.DB.Model(&models.OpsConfigBinding{}).Where("id = ?", id).
		Update("enabled", enabled).Error; err != nil {
		logErr("启停配置项失败", err)
		return errors.New("启停配置项失败")
	}
	return nil
}

func bindingDisplayName(id int) string {
	return fmt.Sprintf("#%d", id)
}
