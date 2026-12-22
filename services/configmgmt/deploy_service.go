package configmgmt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	"github.com/zhany/ops-go/models"
	instanceService "github.com/zhany/ops-go/services/instance"
	"gorm.io/gorm"
)

// DeploySpec 下发/回滚任务配置快照（spec_snapshot JSON）。
type DeploySpec struct {
	BindingId         int               `json:"bindingId"`
	TemplateId        int               `json:"templateId"`
	TemplateVersionId int               `json:"templateVersionId"`
	TemplateVersionNo int               `json:"templateVersionNo"`
	TemplateName      string            `json:"templateName"`
	VarSetId          int               `json:"varSetId"`
	TargetType        string            `json:"targetType"`
	TargetIds         []int             `json:"targetIds"`
	RemotePath        string            `json:"remotePath"`
	FileMode          string            `json:"fileMode"`
	FileOwner         string            `json:"fileOwner"`
	FileGroup         string            `json:"fileGroup"`
	UseSudo           bool              `json:"useSudo"`
	BackupEnabled     bool              `json:"backupEnabled"`
	BackupKeep        int               `json:"backupKeep"`
	ValidateCmd       string            `json:"validateCmd"`
	ReloadCmd         string            `json:"reloadCmd"`
	Timeout           int               `json:"timeout"`
	Overrides         map[string]string `json:"overrides,omitempty"`
	TicketId          int               `json:"ticketId,omitempty"`
	SourceTaskId      int               `json:"sourceTaskId,omitempty"`
}

func (d DeploySpec) hostSpec() HostSpec {
	return HostSpec{
		RemotePath: d.RemotePath, FileMode: d.FileMode, FileOwner: d.FileOwner, FileGroup: d.FileGroup,
		UseSudo: d.UseSudo, BackupEnabled: d.BackupEnabled, BackupKeep: d.BackupKeep,
		ValidateCmd: d.ValidateCmd, ReloadCmd: d.ReloadCmd, Timeout: d.Timeout,
	}
}

// DeployService 配置下发/回滚
type DeployService struct{}

func buildDeploySpec(req *api.DeployPreviewRequest) (*DeploySpec, error) {
	if req.BindingId > 0 {
		var b models.OpsConfigBinding
		if err := models.DB.Where("id = ? AND del_flag = ?", req.BindingId, "0").First(&b).Error; err != nil {
			if isRecordNotFound(err) {
				return nil, badRequest("配置项不存在")
			}
			return nil, errors.New("查询配置项失败")
		}
		if b.Enabled != "1" {
			return nil, badRequest("配置项已停用，无法下发")
		}
		spec := &DeploySpec{
			BindingId: b.ID, TemplateId: b.TemplateId, VarSetId: b.VarSetId,
			TargetType: b.TargetType, TargetIds: ParseIDs(b.TargetIds),
			RemotePath: b.RemotePath, FileMode: b.FileMode, FileOwner: b.FileOwner, FileGroup: b.FileGroup,
			UseSudo: FlagBool(b.UseSudo), BackupEnabled: FlagBool(b.BackupEnabled), BackupKeep: b.BackupKeep,
			ValidateCmd: b.ValidateCmd, ReloadCmd: b.ReloadCmd, Timeout: b.Timeout,
			Overrides: req.Overrides, TicketId: req.TicketId,
		}
		if _, err := NormalizeHostSpec(spec.hostSpec()); err != nil {
			return nil, badRequest(err.Error())
		}
		return spec, nil
	}
	if req.TemplateId <= 0 {
		return nil, badRequest("请选择配置模板")
	}
	targetType := strings.TrimSpace(req.TargetType)
	if targetType == "" {
		targetType = TargetTypeHost
	}
	if targetType != TargetTypeHost && targetType != TargetTypeGroup {
		return nil, badRequest("目标类型不合法，仅支持 host/group")
	}
	targetIds := ParseIDs(CanonicalIDs(req.TargetIds))
	if len(targetIds) == 0 {
		return nil, badRequest("目标不能为空")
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
	return &DeploySpec{
		TemplateId: req.TemplateId, VarSetId: req.VarSetId,
		TargetType: targetType, TargetIds: targetIds,
		RemotePath: spec.RemotePath, FileMode: spec.FileMode, FileOwner: spec.FileOwner, FileGroup: spec.FileGroup,
		UseSudo: spec.UseSudo, BackupEnabled: spec.BackupEnabled, BackupKeep: spec.BackupKeep,
		ValidateCmd: spec.ValidateCmd, ReloadCmd: spec.ReloadCmd, Timeout: spec.Timeout,
		Overrides: req.Overrides, TicketId: req.TicketId,
	}, nil
}

// Preview 下发预览：逐主机渲染、授权/凭证校验、命令步骤生成、哈希计算并落库（不产生远端变更）
func (s *DeployService) Preview(req *api.DeployPreviewRequest, actor *Actor) (*api.DeployPreviewResponse, error) {
	if actor == nil {
		return nil, forbidden("无法识别当前用户")
	}
	spec, err := buildDeploySpec(req)
	if err != nil {
		return nil, err
	}
	if len(spec.Overrides) > 0 {
		if err := ValidateOverridesMap(spec.Overrides); err != nil {
			return nil, badRequest(err.Error())
		}
	}
	tpl, err := loadTemplateById(spec.TemplateId)
	if err != nil {
		return nil, errors.New("查询配置模板失败")
	}
	if tpl == nil {
		return nil, badRequest("配置模板不存在")
	}
	if tpl.Enabled != "1" {
		return nil, badRequest("模板已停用，无法预览下发")
	}
	if tpl.PublishedVersionId <= 0 {
		return nil, badRequest("模板尚未发布版本，请先发布")
	}
	ver, err := loadTemplateVersionById(tpl.PublishedVersionId)
	if err != nil {
		return nil, errors.New("查询模板版本失败")
	}
	if ver == nil || ver.TemplateId != tpl.ID {
		return nil, badRequest("模板发布版本不存在，请重新发布")
	}
	spec.TemplateVersionId = ver.ID
	spec.TemplateVersionNo = ver.VersionNo
	spec.TemplateName = tpl.Name

	defs, parsed, err := ValidateTemplateContentAndDefs(ver.Content, ver.VariableDefs)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	usedSet := map[string]bool{}
	usedNames := make([]string, 0)
	for _, ref := range parsed.Vars() {
		if !usedSet[ref.Name] {
			usedSet[ref.Name] = true
			usedNames = append(usedNames, ref.Name)
		}
	}
	var varSetVals map[string]string
	var varSetSens map[string]bool
	if spec.VarSetId > 0 {
		vals, sens, err := loadVarSetPlain(spec.VarSetId)
		if err != nil {
			return nil, err
		}
		varSetVals, varSetSens = vals, sens
	}
	hosts, keys, err := resolveTargetsWithAuth(actor, spec.TargetType, spec.TargetIds)
	if err != nil {
		return nil, err
	}
	steps, err := BuildSteps(spec.hostSpec())
	if err != nil {
		return nil, badRequest(err.Error())
	}

	type renderedHost struct {
		host   models.OpsInstance
		key    models.OpsKey
		masked string
		hash   string
		vars   []VarSourceResult
	}
	rendered := make([]renderedHost, 0, len(hosts))
	var taskVars []VarSourceResult
	for i := range hosts {
		h := hosts[i]
		hostVars := map[string]string{
			"host.id": strconv.Itoa(h.ID), "host.name": h.Name, "host.ip": h.Ip, "host.os": h.Os,
		}
		results, values, secrets, err := ResolveVariables(ResolveInput{
			Defs: defs, Used: usedNames, VarSet: varSetVals, VarSetSensitive: varSetSens,
			Overrides: spec.Overrides, Host: hostVars,
		})
		if err != nil {
			return nil, badRequest(err.Error())
		}
		realRendered, _, err := parsed.Render(values)
		if err != nil {
			return nil, badRequest(err.Error())
		}
		sum := sha256.Sum256([]byte(realRendered))
		rendered = append(rendered, renderedHost{
			host: h, key: keys[h.ID], masked: MaskSensitive(realRendered, secrets),
			hash: hex.EncodeToString(sum[:]), vars: results,
		})
		if i == 0 {
			taskVars = results
		}
	}

	specJSON, err := json.Marshal(spec)
	if err != nil {
		return nil, errors.New("序列化任务配置失败")
	}
	varsJSON, err := json.Marshal(taskVars)
	if err != nil {
		return nil, errors.New("序列化变量快照失败")
	}
	taskId := 0
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		tmpNo, err := tempTaskNo("CD")
		if err != nil {
			return err
		}
		t := models.OpsConfigDeployTask{
			TaskNo: tmpNo, Action: DeployActionDeploy, SourceTaskId: 0,
			BindingId: spec.BindingId, TemplateId: spec.TemplateId,
			TemplateVersionId: spec.TemplateVersionId, TemplateVersionNo: spec.TemplateVersionNo,
			TicketId: spec.TicketId, SpecSnapshot: string(specJSON), VarsSnapshot: string(varsJSON),
			Status: DeployStatusPreview, TotalHosts: len(rendered), RollbackStarted: "0",
			OperatorId: actor.UserId, OperatorName: actor.UserName,
		}
		t.DelFlag = "0"
		t.CreateBy = actor.UserName
		if err := tx.Create(&t).Error; err != nil {
			return err
		}
		no := taskNo("CD", t.ID, time.Now())
		if err := tx.Model(&models.OpsConfigDeployTask{}).Where("id = ?", t.ID).Update("task_no", no).Error; err != nil {
			return err
		}
		for _, rh := range rendered {
			cmdJSON, _ := json.Marshal(steps)
			hostVarsJSON, _ := json.Marshal(rh.vars)
			port := rh.key.Port
			if port <= 0 {
				port = 22
			}
			hr := models.OpsConfigDeployHost{
				TaskId: t.ID, InstanceId: rh.host.ID,
				InstanceName: truncateField(rh.host.Name, 64), InstanceIp: truncateField(rh.host.Ip, 64),
				Port: port, KeyId: rh.key.ID, KeyName: truncateField(rh.key.Name, 64), KeyUser: truncateField(rh.key.User, 64),
				Status: HostDeployPending, RenderedPreview: rh.masked, RenderHash: rh.hash,
				VarsSnapshot: string(hostVarsJSON), CommandsPreview: string(cmdJSON),
				HadOriginal: "0", RolledBack: "0",
			}
			hr.DelFlag = "0"
			if err := tx.Create(&hr).Error; err != nil {
				return err
			}
		}
		taskId = t.ID
		return nil
	})
	if txErr != nil {
		if isDuplicateKey(txErr) {
			return nil, conflict("创建下发预览任务冲突，请重试")
		}
		logErr("创建下发预览任务失败", txErr)
		return nil, errors.New("创建下发预览任务失败")
	}
	respHosts := make([]api.DeployPreviewHost, 0, len(rendered))
	for _, rh := range rendered {
		respHosts = append(respHosts, api.DeployPreviewHost{
			InstanceId: rh.host.ID, InstanceName: rh.host.Name, InstanceIp: rh.host.Ip,
			KeyId: rh.key.ID, KeyName: rh.key.Name, RenderedPreview: rh.masked,
			VarsSnapshot:    toVariableSourceItems(rh.vars),
			CommandsPreview: toCommandPreviewItems(steps),
		})
	}
	return &api.DeployPreviewResponse{TaskId: taskId, Hosts: respHosts, Vars: toVariableSourceItems(taskVars)}, nil
}

// Confirm 确认下发：权限/凭证复核 + CAS preview→running + 异步执行
func (s *DeployService) Confirm(taskId int, actor *Actor) error {
	if actor == nil {
		return forbidden("无法识别当前用户")
	}
	var task models.OpsConfigDeployTask
	if err := models.DB.Where("id = ? AND del_flag = ?", taskId, "0").First(&task).Error; err != nil {
		if isRecordNotFound(err) {
			return badRequest("下发任务不存在")
		}
		return errors.New("查询下发任务失败")
	}
	if !actor.IsSuperAdmin && task.OperatorId != actor.UserId {
		return forbidden("无权操作该下发任务")
	}
	if task.Status != DeployStatusPreview {
		return conflict("任务已确认或状态已变化")
	}
	if task.Action != DeployActionDeploy {
		return badRequest("回滚任务无需确认")
	}
	var hostRows []models.OpsConfigDeployHost
	if err := models.DB.Where("task_id = ? AND del_flag = ?", task.ID, "0").
		Order("instance_id asc").Find(&hostRows).Error; err != nil {
		return errors.New("查询任务主机失败")
	}
	if len(hostRows) == 0 {
		return badRequest("任务没有目标主机")
	}
	if err := (&DeployService{}).recheckTaskPrereqs(&task, hostRows, actor); err != nil {
		// 复核不通过：任务置 failed 并记录原因，不执行任何远端命令
		now := time.Now()
		models.DB.Model(&models.OpsConfigDeployTask{}).
			Where("id = ? AND status = ? AND del_flag = ?", task.ID, DeployStatusPreview, "0").
			Updates(map[string]any{
				"status": DeployStatusFailed, "error": truncateField(err.Error(), 1000),
				"finished_at": now, "update_by": actor.UserName,
			})
		return err
	}
	now := time.Now()
	res := models.DB.Model(&models.OpsConfigDeployTask{}).
		Where("id = ? AND status = ? AND del_flag = ?", task.ID, DeployStatusPreview, "0").
		Updates(map[string]any{
			"status": DeployStatusRunning, "started_at": now, "error": "", "update_by": actor.UserName,
		})
	if res.Error != nil {
		logErr("确认下发失败", res.Error)
		return errors.New("确认下发失败")
	}
	if res.RowsAffected == 0 {
		return conflict("任务已确认或状态已变化")
	}
	go (&DeployService{}).ExecuteDeployTask(task.ID)
	return nil
}

func (s *DeployService) recheckTaskPrereqs(task *models.OpsConfigDeployTask, hostRows []models.OpsConfigDeployHost, actor *Actor) error {
	ids := make([]int, 0, len(hostRows))
	for _, hr := range hostRows {
		ids = append(ids, hr.InstanceId)
	}
	var hosts []models.OpsInstance
	if err := models.DB.Where("id IN ? AND del_flag = ?", ids, "0").Find(&hosts).Error; err != nil {
		return errors.New("复核目标主机失败")
	}
	hostById := map[int]models.OpsInstance{}
	for _, h := range hosts {
		hostById[h.ID] = h
	}
	targetHosts := make([]models.OpsInstance, 0, len(hostRows))
	missing := make([]string, 0)
	for _, hr := range hostRows {
		h, ok := hostById[hr.InstanceId]
		if !ok || h.Status != "1" {
			missing = append(missing, hr.InstanceName)
			continue
		}
		targetHosts = append(targetHosts, h)
	}
	if len(missing) > 0 {
		return badRequest("目标主机不存在或已停用：" + strings.Join(missing, "、"))
	}
	if err := checkHostAuthorization(actor, targetHosts); err != nil {
		return err
	}
	for _, hr := range hostRows {
		keys, err := instanceService.GetUserAvailableKeys(actor.UserId, hr.InstanceId, actor.IsSuperAdmin)
		if err != nil {
			return errors.New("复核登录凭证失败")
		}
		ok := false
		for _, k := range keys {
			if k.ID == hr.KeyId && k.Status == "1" && k.DelFlag == "0" {
				ok = true
				break
			}
		}
		if !ok {
			return badRequest(fmt.Sprintf("主机 %s 的登录凭证已不可用", hr.InstanceName))
		}
	}
	return nil
}

// ExecuteDeployTask 异步执行下发任务（重新渲染比对哈希 → 逐主机状态机 → 汇总）
func (s *DeployService) ExecuteDeployTask(taskId int) {
	var task models.OpsConfigDeployTask
	if err := models.DB.Where("id = ?", taskId).First(&task).Error; err != nil {
		return
	}
	if task.Status != DeployStatusRunning {
		return
	}
	var hostRows []models.OpsConfigDeployHost
	if err := models.DB.Where("task_id = ? AND del_flag = ?", taskId, "0").
		Order("instance_id asc").Find(&hostRows).Error; err != nil {
		logErr("执行下发任务时查询主机失败", err)
		s.finishTask(taskId, DeployStatusFailed, 0, len(hostRows), "查询任务主机失败")
		return
	}
	var spec DeploySpec
	if err := json.Unmarshal([]byte(task.SpecSnapshot), &spec); err != nil {
		logErr("解析下发任务快照失败", err)
		s.failAllHosts(hostRows, StageRender, "任务配置快照损坏")
		s.finishTask(taskId, DeployStatusFailed, 0, len(hostRows), "任务配置快照损坏")
		return
	}
	ver, err := loadTemplateVersionById(task.TemplateVersionId)
	if err != nil || ver == nil {
		s.failAllHosts(hostRows, StageRender, "模板版本不存在")
		s.finishTask(taskId, DeployStatusFailed, 0, len(hostRows), "模板版本不存在")
		return
	}
	defs, parsed, err := ValidateTemplateContentAndDefs(ver.Content, ver.VariableDefs)
	if err != nil {
		s.failAllHosts(hostRows, StageRender, err.Error())
		s.finishTask(taskId, DeployStatusFailed, 0, len(hostRows), err.Error())
		return
	}
	usedSet := map[string]bool{}
	usedNames := make([]string, 0)
	for _, ref := range parsed.Vars() {
		if !usedSet[ref.Name] {
			usedSet[ref.Name] = true
			usedNames = append(usedNames, ref.Name)
		}
	}
	var varSetVals map[string]string
	var varSetSens map[string]bool
	if spec.VarSetId > 0 {
		vals, sens, err := loadVarSetPlain(spec.VarSetId)
		if err != nil {
			s.failAllHosts(hostRows, StageRender, err.Error())
			s.finishTask(taskId, DeployStatusFailed, 0, len(hostRows), err.Error())
			return
		}
		varSetVals, varSetSens = vals, sens
	}

	type outcome struct {
		status string
		errMsg string
	}
	outcomes := make([]outcome, len(hostRows))
	sem := make(chan struct{}, DeployMaxConcurrent)
	var wg sync.WaitGroup
	for i := range hostRows {
		hr := hostRows[i]
		wg.Add(1)
		go func(idx int, hr models.OpsConfigDeployHost) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			res := s.executeOneHost(&spec, hr, defs, parsed, usedNames, varSetVals, varSetSens)
			s.saveHostResult(hr.ID, res)
			outcomes[idx] = outcome{status: res.Status, errMsg: res.Error}
		}(i, hr)
	}
	wg.Wait()
	success, fail := 0, 0
	firstErr := ""
	for _, o := range outcomes {
		if o.status == HostDeploySuccess {
			success++
		} else {
			fail++
			if firstErr == "" {
				firstErr = o.errMsg
			}
		}
	}
	status := DeployStatusSuccess
	if fail > 0 {
		if success == 0 {
			status = DeployStatusFailed
		} else {
			status = DeployStatusPartialFail
		}
	}
	s.finishTask(taskId, status, success, fail, firstErr)
}

// resolveTaskSecrets 按任务快照重新解析变量，取出敏感值列表（仅内存，不落库）。
// 敏感值只来自变量集（host.* 不敏感、覆盖变量不允许敏感），因此与具体主机无关。
// 解析失败时返回 nil（回滚仍继续，只是无法掩码，不阻断执行）。
func resolveTaskSecrets(templateVersionId int, spec DeploySpec) []string {
	if templateVersionId <= 0 {
		return nil
	}
	ver, err := loadTemplateVersionById(templateVersionId)
	if err != nil || ver == nil {
		return nil
	}
	defs, parsed, err := ValidateTemplateContentAndDefs(ver.Content, ver.VariableDefs)
	if err != nil {
		return nil
	}
	usedSet := map[string]bool{}
	usedNames := make([]string, 0)
	for _, ref := range parsed.Vars() {
		if !usedSet[ref.Name] {
			usedSet[ref.Name] = true
			usedNames = append(usedNames, ref.Name)
		}
	}
	var varSetVals map[string]string
	var varSetSens map[string]bool
	if spec.VarSetId > 0 {
		vals, sens, err := loadVarSetPlain(spec.VarSetId)
		if err != nil {
			return nil
		}
		varSetVals, varSetSens = vals, sens
	}
	_, _, secrets, err := ResolveVariables(ResolveInput{
		Defs: defs, Used: usedNames, VarSet: varSetVals, VarSetSensitive: varSetSens,
		Overrides: spec.Overrides,
	})
	if err != nil {
		return nil
	}
	return secrets
}

func renderForHost(defs []VariableDef, parsed *ParsedTemplate, usedNames []string, varSetVals map[string]string, varSetSens map[string]bool, overrides map[string]string, host models.OpsInstance) (content string, hash string, secrets []string, err error) {
	hostVars := map[string]string{
		"host.id": strconv.Itoa(host.ID), "host.name": host.Name, "host.ip": host.Ip, "host.os": host.Os,
	}
	_, values, secrets, err := ResolveVariables(ResolveInput{
		Defs: defs, Used: usedNames, VarSet: varSetVals, VarSetSensitive: varSetSens,
		Overrides: overrides, Host: hostVars,
	})
	if err != nil {
		return "", "", nil, err
	}
	realRendered, _, err := parsed.Render(values)
	if err != nil {
		return "", "", nil, err
	}
	sum := sha256.Sum256([]byte(realRendered))
	return realRendered, hex.EncodeToString(sum[:]), secrets, nil
}

func (s *DeployService) executeOneHost(spec *DeploySpec, hr models.OpsConfigDeployHost, defs []VariableDef, parsed *ParsedTemplate, usedNames []string, varSetVals map[string]string, varSetSens map[string]bool) HostResult {
	started := time.Now()
	fail := func(stage, msg string) HostResult {
		finished := time.Now()
		return HostResult{
			Status: HostDeployFailed, Stage: stage, Error: truncateField(msg, 1000),
			StartedAt: started, FinishedAt: finished, DurationMs: finished.Sub(started).Milliseconds(),
			HadOriginal: FlagBool(hr.HadOriginal),
		}
	}
	var host models.OpsInstance
	if err := models.DB.Where("id = ?", hr.InstanceId).First(&host).Error; err != nil {
		return fail(StageRender, "目标主机不存在")
	}
	content, hash, secrets, err := renderForHost(defs, parsed, usedNames, varSetVals, varSetSens, spec.Overrides, host)
	if err != nil {
		return fail(StageRender, err.Error())
	}
	if hr.RenderHash == "" || hash != hr.RenderHash {
		return fail(StageRender, "预览后模板/变量已变化，请重新预览")
	}
	var key models.OpsKey
	if err := models.DB.Where("id = ? AND del_flag = ?", hr.KeyId, "0").First(&key).Error; err != nil {
		return fail(StageConnect, "登录凭证不存在或已删除")
	}
	if key.Status != "1" {
		return fail(StageConnect, "登录凭证已停用")
	}
	user := hr.KeyUser
	if user == "" {
		user = key.User
	}
	port := hr.Port
	if port <= 0 {
		port = key.Port
	}
	if port <= 0 {
		port = 22
	}
	remote, err := NewSSHRemote(hr.InstanceIp, port, user, key.Credentials, key.Type)
	if err != nil {
		return fail(StageConnect, "连接主机失败："+err.Error())
	}
	defer remote.Close()
	res := DeployToHost(context.Background(), remote, spec.hostSpec(), []byte(content), hr.RenderHash)
	res.StartedAt = started
	// 远端输出/错误可能回显含敏感值的配置内容，落库与详情返回前统一掩码。
	maskHostResult(&res, secrets)
	return res
}

func (s *DeployService) saveHostResult(hostRowId int, res HostResult) {
	finish := res.FinishedAt
	start := res.StartedAt
	// 目标主机行未记录渲染问题时也保留原 had_original 快照值（res.HadOriginal 在远端探测后才有意义；
	// 当远端实际探测结果为“无原文件”时需要更新）
	updates := map[string]any{
		"status":         res.Status,
		"stage":          res.Stage,
		"backup_path":    truncateField(res.BackupPath, 512),
		"rolled_back":    BoolFlag(res.RolledBack),
		"rollback_error": truncateField(res.RollbackError, 1000),
		"error":          truncateField(res.Error, 1000),
		"output":         truncateBytes(res.Output, HostOutputLimit),
		"duration_ms":    res.DurationMs,
	}
	if res.Stage != StageRender && res.Stage != StagePrepare {
		updates["had_original"] = BoolFlag(res.HadOriginal)
	}
	if !start.IsZero() {
		updates["started_at"] = start
	}
	if !finish.IsZero() {
		updates["finished_at"] = finish
	}
	if err := models.DB.Model(&models.OpsConfigDeployHost{}).Where("id = ?", hostRowId).Updates(updates).Error; err != nil {
		logErr("保存主机下发结果失败", err)
	}
}

func (s *DeployService) failAllHosts(hostRows []models.OpsConfigDeployHost, stage, msg string) {
	for i := range hostRows {
		now := time.Now()
		res := HostResult{Status: HostDeployFailed, Stage: stage, Error: truncateField(msg, 1000), StartedAt: now, FinishedAt: now}
		s.saveHostResult(hostRows[i].ID, res)
	}
}

func (s *DeployService) finishTask(taskId int, status string, success, fail int, firstErr string) {
	updates := map[string]any{
		"status": status, "success_hosts": success, "fail_hosts": fail, "finished_at": time.Now(),
	}
	if status == DeployStatusFailed && firstErr != "" {
		updates["error"] = truncateField(firstErr, 1000)
	}
	if err := models.DB.Model(&models.OpsConfigDeployTask{}).Where("id = ?", taskId).Updates(updates).Error; err != nil {
		logErr("汇总下发任务状态失败", err)
	}
}

// Page 下发记录分页（普通用户仅本人，超管全部）
func (s *DeployService) Page(actor *Actor, req *api.DeployPageRequest) (models.PageResult[api.DeployTaskRow], error) {
	pageNum, pageSize := normalizePage(req.PageNum, req.PageSize)
	kw := strings.ToLower(strings.TrimSpace(req.Keyword))
	result, err := models.Paginate[models.OpsConfigDeployTask](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if !actor.IsSuperAdmin {
			db = db.Where("operator_id = ?", actor.UserId)
		}
		if req.Status != "" {
			db = db.Where("status = ?", req.Status)
		}
		if req.Action != "" {
			db = db.Where("action = ?", req.Action)
		}
		if req.TemplateId > 0 {
			db = db.Where("template_id = ?", req.TemplateId)
		}
		if req.BindingId > 0 {
			db = db.Where("binding_id = ?", req.BindingId)
		}
		if req.StartAt > 0 {
			db = db.Where("created_at >= ?", time.Unix(req.StartAt, 0))
		}
		if req.EndAt > 0 {
			db = db.Where("created_at < ?", time.Unix(req.EndAt, 0).Add(time.Second))
		}
		if kw != "" {
			var tplIds []int
			if err := models.DB.Model(&models.OpsConfigTemplate{}).
				Where("LOWER(name) LIKE ?", "%"+kw+"%").Pluck("id", &tplIds).Error; err == nil && len(tplIds) > 0 {
				db = db.Where("(LOWER(task_no) LIKE ? OR template_id IN ?)", "%"+kw+"%", tplIds)
			} else {
				db = db.Where("LOWER(task_no) LIKE ?", "%"+kw+"%")
			}
		}
		return db.Order("created_at desc, id desc")
	})
	if err != nil {
		logErr("查询下发记录失败", err)
		return models.PageResult[api.DeployTaskRow]{}, errors.New("查询下发记录失败")
	}
	tplIds := make([]int, 0, len(result.Data))
	for i := range result.Data {
		tplIds = append(tplIds, result.Data[i].TemplateId)
	}
	tplNames, err := loadTemplateNames(tplIds)
	if err != nil {
		return models.PageResult[api.DeployTaskRow]{}, errors.New("查询下发记录失败")
	}
	out := models.PageResult[api.DeployTaskRow]{
		Total: result.Total, PageNum: result.PageNum, PageSize: result.PageSize, TotalPage: result.TotalPage,
		Data: make([]api.DeployTaskRow, 0, len(result.Data)),
	}
	for i := range result.Data {
		t := &result.Data[i]
		out.Data = append(out.Data, api.DeployTaskRow{
			Id: t.ID, TaskNo: t.TaskNo, Action: t.Action, SourceTaskId: t.SourceTaskId,
			BindingId: t.BindingId, TemplateId: t.TemplateId, TemplateName: tplNames[t.TemplateId],
			TemplateVersionNo: t.TemplateVersionNo, Status: t.Status,
			TotalHosts: t.TotalHosts, SuccessHosts: t.SuccessHosts, FailHosts: t.FailHosts,
			RollbackStarted: t.RollbackStarted, TicketId: t.TicketId, OperatorName: t.OperatorName,
			CreatedAt: t.CreatedAt, StartedAt: t.StartedAt, FinishedAt: t.FinishedAt,
		})
	}
	return out, nil
}

// Detail 任务详情（数据范围同 page：本人或超管）
func (s *DeployService) Detail(actor *Actor, id int) (*api.DeployTaskDetail, error) {
	var task models.OpsConfigDeployTask
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&task).Error; err != nil {
		if isRecordNotFound(err) {
			return nil, forbidden("任务不存在或无权查看")
		}
		return nil, errors.New("查询下发任务失败")
	}
	if !actor.IsSuperAdmin && task.OperatorId != actor.UserId {
		return nil, forbidden("任务不存在或无权查看")
	}
	tplNames, _ := loadTemplateNames([]int{task.TemplateId})
	var hosts []models.OpsConfigDeployHost
	if err := models.DB.Where("task_id = ? AND del_flag = ?", task.ID, "0").
		Order("instance_id asc").Find(&hosts).Error; err != nil {
		return nil, errors.New("查询任务主机失败")
	}
	hostItems := make([]api.DeployHostItem, 0, len(hosts))
	for i := range hosts {
		h := &hosts[i]
		hostItems = append(hostItems, api.DeployHostItem{
			InstanceId: h.InstanceId, InstanceName: h.InstanceName, InstanceIp: h.InstanceIp,
			Port: h.Port, KeyName: h.KeyName, Status: h.Status, Stage: h.Stage,
			RenderedPreview: h.RenderedPreview, CommandsPreview: h.CommandsPreview,
			VarsSnapshot: h.VarsSnapshot, BackupPath: h.BackupPath,
			HadOriginal: h.HadOriginal, RolledBack: h.RolledBack,
			RollbackError: h.RollbackError, Error: h.Error, Output: h.Output,
			DurationMs: h.DurationMs, StartedAt: h.StartedAt, FinishedAt: h.FinishedAt,
		})
	}
	return &api.DeployTaskDetail{
		Id: task.ID, TaskNo: task.TaskNo, Action: task.Action, SourceTaskId: task.SourceTaskId,
		BindingId: task.BindingId, TemplateId: task.TemplateId, TemplateName: tplNames[task.TemplateId],
		TemplateVersionId: task.TemplateVersionId, TemplateVersionNo: task.TemplateVersionNo,
		TicketId: task.TicketId, Status: task.Status,
		TotalHosts: task.TotalHosts, SuccessHosts: task.SuccessHosts, FailHosts: task.FailHosts,
		RollbackStarted: task.RollbackStarted, OperatorName: task.OperatorName, Error: task.Error,
		SpecSnapshot: task.SpecSnapshot, VarsSnapshot: task.VarsSnapshot,
		CreatedAt: task.CreatedAt, StartedAt: task.StartedAt, FinishedAt: task.FinishedAt,
		Hosts: hostItems,
	}, nil
}

// Rollback 手工回滚：仅 deploy 且 success/partial_fail 且未发起过回滚；CAS 后创建回滚任务并异步执行
func (s *DeployService) Rollback(taskId int, actor *Actor, comment string) (int, error) {
	if actor == nil {
		return 0, forbidden("无法识别当前用户")
	}
	comment = strings.TrimSpace(comment)
	if len([]rune(comment)) > MaxRemarkRunes {
		return 0, badRequest("回滚备注不能超过 500 个字符")
	}
	var orig models.OpsConfigDeployTask
	if err := models.DB.Where("id = ? AND del_flag = ?", taskId, "0").First(&orig).Error; err != nil {
		if isRecordNotFound(err) {
			return 0, badRequest("下发任务不存在")
		}
		return 0, errors.New("查询下发任务失败")
	}
	if !actor.IsSuperAdmin && orig.OperatorId != actor.UserId {
		return 0, forbidden("无权操作该下发任务")
	}
	if orig.Action != DeployActionDeploy {
		return 0, badRequest("仅下发任务可回滚")
	}
	if orig.Status != DeployStatusSuccess && orig.Status != DeployStatusPartialFail {
		return 0, badRequest("该任务不可回滚或已发起过回滚")
	}
	if orig.RollbackStarted == "1" {
		return 0, conflict("该任务不可回滚或已发起过回滚")
	}
	var origHosts []models.OpsConfigDeployHost
	if err := models.DB.Where("task_id = ? AND status = ? AND del_flag = ?", orig.ID, HostDeploySuccess, "0").
		Order("instance_id asc").Find(&origHosts).Error; err != nil {
		return 0, errors.New("查询原任务主机失败")
	}
	if len(origHosts) == 0 {
		return 0, badRequest("原任务没有可回滚的成功主机")
	}
	// 手工回滚前按当前操作人复核目标主机授权与凭证可用性，复用下发确认的口径。
	// 不通过则拒绝发起回滚，避免操作人越权操作原任务里自己无权访问的主机。
	if err := (&DeployService{}).recheckTaskPrereqs(&orig, origHosts, actor); err != nil {
		return 0, err
	}
	rollbackTaskId := 0
	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsConfigDeployTask{}).
			Where("id = ? AND action = ? AND status IN ? AND rollback_started = ? AND del_flag = ?",
				orig.ID, DeployActionDeploy, []string{DeployStatusSuccess, DeployStatusPartialFail}, "0", "0").
			Update("rollback_started", "1")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return conflict("该任务不可回滚或已发起过回滚")
		}
		tmpNo, err := tempTaskNo("CD")
		if err != nil {
			return err
		}
		rt := models.OpsConfigDeployTask{
			TaskNo: tmpNo, Action: DeployActionRollback, SourceTaskId: orig.ID,
			BindingId: orig.BindingId, TemplateId: orig.TemplateId,
			TemplateVersionId: orig.TemplateVersionId, TemplateVersionNo: orig.TemplateVersionNo,
			TicketId: orig.TicketId, SpecSnapshot: orig.SpecSnapshot, VarsSnapshot: orig.VarsSnapshot,
			Status: DeployStatusRunning, TotalHosts: len(origHosts), RollbackStarted: "0",
			OperatorId: actor.UserId, OperatorName: actor.UserName, StartedAt: &now,
		}
		rt.DelFlag = "0"
		rt.CreateBy = actor.UserName
		if err := tx.Create(&rt).Error; err != nil {
			return err
		}
		no := taskNo("CD", rt.ID, time.Now())
		if err := tx.Model(&models.OpsConfigDeployTask{}).Where("id = ?", rt.ID).Update("task_no", no).Error; err != nil {
			return err
		}
		for _, oh := range origHosts {
			rh := models.OpsConfigDeployHost{
				TaskId: rt.ID, InstanceId: oh.InstanceId, InstanceName: oh.InstanceName, InstanceIp: oh.InstanceIp,
				Port: oh.Port, KeyId: oh.KeyId, KeyName: oh.KeyName, KeyUser: oh.KeyUser,
				Status: HostDeployPending, Stage: StageRollback,
				VarsSnapshot: oh.VarsSnapshot, BackupPath: oh.BackupPath, HadOriginal: oh.HadOriginal,
				RolledBack: "0",
			}
			rh.DelFlag = "0"
			if err := tx.Create(&rh).Error; err != nil {
				return err
			}
		}
		rollbackTaskId = rt.ID
		return nil
	})
	if txErr != nil {
		var bizErr *BizError
		if errors.As(txErr, &bizErr) {
			return 0, txErr
		}
		logErr("创建回滚任务失败", txErr)
		return 0, errors.New("创建回滚任务失败")
	}
	go (&DeployService{}).ExecuteRollbackTask(rollbackTaskId)
	return rollbackTaskId, nil
}

// ExecuteRollbackTask 异步执行回滚任务：按回滚主机行恢复备份（或删除新文件）并 reload
func (s *DeployService) ExecuteRollbackTask(rollbackTaskId int) {
	var task models.OpsConfigDeployTask
	if err := models.DB.Where("id = ?", rollbackTaskId).First(&task).Error; err != nil {
		return
	}
	var spec DeploySpec
	if err := json.Unmarshal([]byte(task.SpecSnapshot), &spec); err != nil {
		s.finishTask(task.ID, DeployStatusFailed, 0, task.TotalHosts, "任务配置快照损坏")
		return
	}
	// 回滚同样需要敏感值列表：远端 reload/恢复输出可能回显含敏感值的配置内容。
	// 敏感值只来自变量集（host.* 不敏感），按任务快照重新解析一次即可，且不落库。
	secrets := resolveTaskSecrets(task.TemplateVersionId, spec)
	var hostRows []models.OpsConfigDeployHost
	if err := models.DB.Where("task_id = ? AND del_flag = ?", task.ID, "0").
		Order("instance_id asc").Find(&hostRows).Error; err != nil {
		s.finishTask(task.ID, DeployStatusFailed, 0, task.TotalHosts, "查询回滚主机失败")
		return
	}
	type outcome struct {
		status string
		errMsg string
	}
	outcomes := make([]outcome, len(hostRows))
	sem := make(chan struct{}, DeployMaxConcurrent)
	var wg sync.WaitGroup
	for i := range hostRows {
		hr := hostRows[i]
		wg.Add(1)
		go func(idx int, hr models.OpsConfigDeployHost) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			started := time.Now()
			fail := func(stage, msg string) HostResult {
				fin := time.Now()
				return HostResult{Status: HostDeployFailed, Stage: stage, Error: truncateField(msg, 1000),
					RollbackError: truncateField(msg, 1000), HadOriginal: FlagBool(hr.HadOriginal), BackupPath: hr.BackupPath,
					StartedAt: started, FinishedAt: fin, DurationMs: fin.Sub(started).Milliseconds()}
			}
			var res HostResult
			var key models.OpsKey
			if err := models.DB.Where("id = ? AND del_flag = ?", hr.KeyId, "0").First(&key).Error; err != nil {
				res = fail(StageConnect, "登录凭证不存在或已删除")
			} else if key.Status != "1" {
				res = fail(StageConnect, "登录凭证已停用")
			} else {
				user := hr.KeyUser
				if user == "" {
					user = key.User
				}
				port := hr.Port
				if port <= 0 {
					port = key.Port
				}
				if port <= 0 {
					port = 22
				}
				if remote, err := NewSSHRemote(hr.InstanceIp, port, user, key.Credentials, key.Type); err != nil {
					res = fail(StageConnect, "连接主机失败："+err.Error())
				} else {
					res = RollbackHost(context.Background(), remote, spec.hostSpec(), hr.BackupPath, FlagBool(hr.HadOriginal))
					res.StartedAt = started
					_ = remote.Close()
				}
			}
			fin := time.Now()
			// 远端输出/错误回显内容统一掩码后再落库与返回。
			maskHostResult(&res, secrets)
			updates := map[string]any{
				"status": res.Status, "stage": res.Stage,
				"rolled_back":    BoolFlag(res.Status == HostDeploySuccess),
				"rollback_error": truncateField(res.RollbackError, 1000),
				"error":          truncateField(res.Error, 1000),
				"output":         truncateBytes(res.Output, HostOutputLimit),
				"duration_ms":    res.DurationMs, "started_at": started, "finished_at": fin,
			}
			if err := models.DB.Model(&models.OpsConfigDeployHost{}).Where("id = ?", hr.ID).Updates(updates).Error; err != nil {
				logErr("保存回滚主机结果失败", err)
			}
			if res.Status == HostDeploySuccess {
				if err := models.DB.Model(&models.OpsConfigDeployHost{}).
					Where("task_id = ? AND instance_id = ?", task.SourceTaskId, hr.InstanceId).
					Update("rolled_back", "1").Error; err != nil {
					logErr("回写原任务主机回滚标记失败", err)
				}
			}
			errMsg := res.Error
			if errMsg == "" {
				errMsg = res.RollbackError
			}
			outcomes[idx] = outcome{status: res.Status, errMsg: errMsg}
		}(i, hr)
	}
	wg.Wait()
	success, failCount := 0, 0
	firstErr := ""
	for _, o := range outcomes {
		if o.status == HostDeploySuccess {
			success++
		} else {
			failCount++
			if firstErr == "" {
				firstErr = o.errMsg
			}
		}
	}
	status := DeployStatusSuccess
	if failCount > 0 {
		if success == 0 {
			status = DeployStatusFailed
		} else {
			status = DeployStatusPartialFail
		}
	}
	s.finishTask(task.ID, status, success, failCount, firstErr)
}

// ---- 工单联动导出方法（不 import ticket，避免循环依赖） ----

// PreviewFromBinding 以配置项模式创建下发预览任务，返回任务 ID。
func (s *DeployService) PreviewFromBinding(bindingId int, overrides map[string]string, actor Actor, ticketId int) (int, error) {
	resp, err := (&DeployService{}).Preview(&api.DeployPreviewRequest{
		BindingId: bindingId, Overrides: overrides, TicketId: ticketId,
	}, &actor)
	if err != nil {
		return 0, err
	}
	return resp.TaskId, nil
}

// ConfirmByActor 值类型 Actor 包装（供工单执行器等外部调用）。
func (s *DeployService) ConfirmByActor(taskId int, actor Actor) error {
	return (&DeployService{}).Confirm(taskId, &actor)
}

// RollbackByActor 值类型 Actor 包装。
func (s *DeployService) RollbackByActor(taskId int, actor Actor, comment string) (int, error) {
	return (&DeployService{}).Rollback(taskId, &actor, comment)
}
