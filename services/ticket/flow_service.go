package ticket

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	api "github.com/zhany/ops-go/controllers/ticket/api"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// TicketFlowService 审批流程模板管理
type TicketFlowService struct{}

// Page 分页查询审批流程（每行内联节点，按 seq 升序）
func (s *TicketFlowService) Page(pageNum, pageSize int, keyword, enabled string) (models.PageResult[api.TicketFlowRow], error) {
	if enabled != "" && !IsEnabledFlag(enabled) {
		return models.PageResult[api.TicketFlowRow]{}, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	pageNum, pageSize = NormalizePage(pageNum, pageSize)
	kw := strings.ToLower(strings.TrimSpace(keyword))
	result, err := models.Paginate[models.OpsTicketFlow](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if enabled != "" {
			db = db.Where("enabled = ?", enabled)
		}
		if kw != "" {
			db = db.Where("LOWER(name) LIKE ?", "%"+kw+"%")
		}
		return db.Order("id asc")
	})
	if err != nil {
		log.Println("查询审批流程失败：", err)
		return models.PageResult[api.TicketFlowRow]{}, errors.New("查询审批流程失败")
	}

	flowIds := make([]int, 0, len(result.Data))
	for i := range result.Data {
		flowIds = append(flowIds, result.Data[i].ID)
	}
	nodesByFlow := map[int][]models.OpsTicketFlowNode{}
	if len(flowIds) > 0 {
		var nodes []models.OpsTicketFlowNode
		if err := models.DB.Where("flow_id IN ? AND del_flag = ?", flowIds, "0").
			Order("flow_id asc, seq asc, id asc").Find(&nodes).Error; err != nil {
			log.Println("查询审批流程节点失败：", err)
			return models.PageResult[api.TicketFlowRow]{}, errors.New("查询审批流程失败")
		}
		for i := range nodes {
			nodesByFlow[nodes[i].FlowId] = append(nodesByFlow[nodes[i].FlowId], nodes[i])
		}
	}

	sets := make([]approverSet, 0)
	for i := range result.Data {
		for _, n := range nodesByFlow[result.Data[i].ID] {
			sets = append(sets, approverSet{Type: n.ApproverType, Ids: ParseIDs(n.ApproverIds)})
		}
	}
	userNames, roleNames, err := loadApproverNameMaps(sets)
	if err != nil {
		log.Println("解析流程审批人名称失败：", err)
		return models.PageResult[api.TicketFlowRow]{}, errors.New("查询审批流程失败")
	}

	out := models.PageResult[api.TicketFlowRow]{
		PageNum:   result.PageNum,
		PageSize:  result.PageSize,
		Total:     result.Total,
		TotalPage: result.TotalPage,
		Data:      make([]api.TicketFlowRow, 0, len(result.Data)),
	}
	for i := range result.Data {
		f := &result.Data[i]
		row := api.TicketFlowRow{
			Id:          f.ID,
			Name:        f.Name,
			Description: f.Description,
			Enabled:     f.Enabled,
			Nodes:       make([]api.TicketFlowNodeRow, 0),
			CreatedAt:   f.CreatedAt,
			UpdatedAt:   f.UpdatedAt,
		}
		for _, n := range nodesByFlow[f.ID] {
			ids := ParseIDs(n.ApproverIds)
			row.Nodes = append(row.Nodes, api.TicketFlowNodeRow{
				Id:            n.ID,
				Seq:           n.Seq,
				Name:          n.Name,
				ApproverType:  n.ApproverType,
				ApproverIds:   ids,
				ApproverNames: buildApproverNames(n.ApproverType, ids, userNames, roleNames),
				ApproveMode:   n.ApproveMode,
			})
		}
		out.Data = append(out.Data, row)
	}
	return out, nil
}

// Add 新增审批流程（名称唯一，节点顺序即 seq）
func (s *TicketFlowService) Add(req *api.TicketFlowRequest) (int, error) {
	name, desc, enabled, nodes, err := s.validateFlowRequest(req, nil)
	if err != nil {
		return 0, err
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsTicketFlow{}).Where("name = ? AND del_flag = ?", name, "0").Count(&nameCount).Error; err != nil {
		return 0, errors.New("检查流程名称失败")
	}
	if nameCount > 0 {
		return 0, badRequest("审批流程名称已存在")
	}
	var flowId int
	err = models.DB.Transaction(func(tx *gorm.DB) error {
		flow := models.OpsTicketFlow{Name: name, Description: desc, Enabled: enabled}
		flow.DelFlag = "0"
		if err := tx.Create(&flow).Error; err != nil {
			return err
		}
		for i := range nodes {
			nodes[i].FlowId = flow.ID
			nodes[i].DelFlag = "0"
			if err := tx.Create(&nodes[i]).Error; err != nil {
				return err
			}
		}
		flowId = flow.ID
		return nil
	})
	if err != nil {
		log.Println("新增审批流程失败：", err)
		return 0, errors.New("新增审批流程失败")
	}
	return flowId, nil
}

// Edit 编辑审批流程：事务内删旧节点 + 插新节点（模板节点不保留历史 ID）
func (s *TicketFlowService) Edit(req *api.TicketFlowRequest) error {
	if req.Id <= 0 {
		return badRequest("参数不合法：缺少流程ID")
	}
	var existing models.OpsTicketFlow
	if err := models.DB.Where("id = ? AND del_flag = ?", req.Id, "0").First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("审批流程不存在")
		}
		return errors.New("查询审批流程失败")
	}
	name, desc, enabled, nodes, err := s.validateFlowRequest(req, &existing)
	if err != nil {
		return err
	}
	var nameCount int64
	if err := models.DB.Model(&models.OpsTicketFlow{}).
		Where("name = ? AND del_flag = ? AND id <> ?", name, "0", req.Id).Count(&nameCount).Error; err != nil {
		return errors.New("检查流程名称失败")
	}
	if nameCount > 0 {
		return badRequest("审批流程名称已存在")
	}
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		// 流程编辑可能同时改启用状态，停用时必须复用 Toggle 的「被启用类型引用」校验
		if enabled == "0" {
			if err := ensureFlowCanDisable(tx, req.Id); err != nil {
				return err
			}
		}
		if err := tx.Model(&models.OpsTicketFlow{}).Where("id = ? AND del_flag = ?", req.Id, "0").
			Updates(map[string]any{"name": name, "description": desc, "enabled": enabled}).Error; err != nil {
			return err
		}
		// 模板节点不保留历史 ID：硬删旧节点，避免 uk_flow_node_seq 与新节点冲突
		if err := tx.Where("flow_id = ?", req.Id).Delete(&models.OpsTicketFlowNode{}).Error; err != nil {
			return err
		}
		for i := range nodes {
			nodes[i].FlowId = req.Id
			nodes[i].DelFlag = "0"
			if err := tx.Create(&nodes[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		var bizErr *BizError
		if errors.As(txErr, &bizErr) {
			return txErr
		}
		log.Println("编辑审批流程失败：", txErr)
		return errors.New("编辑审批流程失败")
	}
	return nil
}

// Delete 删除审批流程（被任一未删除类型引用时拒绝并指出类型名）
func (s *TicketFlowService) Delete(id int) error {
	if id <= 0 {
		return badRequest("参数不合法：缺少流程ID")
	}
	var existing models.OpsTicketFlow
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("审批流程不存在")
		}
		return errors.New("查询审批流程失败")
	}
	var typeNames []string
	if err := models.DB.Model(&models.OpsTicketType{}).
		Where("flow_id = ? AND del_flag = ?", id, "0").Pluck("name", &typeNames).Error; err != nil {
		return errors.New("检查流程引用失败")
	}
	if len(typeNames) > 0 {
		return badRequest(fmt.Sprintf("该审批流程正被工单类型「%s」引用，不可删除", strings.Join(typeNames, "、")))
	}
	if err := models.DB.Model(&models.OpsTicketFlow{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("del_flag", "1").Error; err != nil {
		log.Println("删除审批流程失败：", err)
		return errors.New("删除审批流程失败")
	}
	return nil
}

// Toggle 启停审批流程（停用时被启用中的类型引用则拒绝）
func (s *TicketFlowService) Toggle(id int, enabled string) error {
	if id <= 0 {
		return badRequest("参数不合法：缺少流程ID")
	}
	if !IsEnabledFlag(enabled) {
		return badRequest("enabled 仅支持 '1' 或 '0'")
	}
	var existing models.OpsTicketFlow
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("审批流程不存在")
		}
		return errors.New("查询审批流程失败")
	}
	if enabled == "0" {
		if err := ensureFlowCanDisable(models.DB, id); err != nil {
			return err
		}
	}
	if err := models.DB.Model(&models.OpsTicketFlow{}).Where("id = ?", id).
		Update("enabled", enabled).Error; err != nil {
		log.Println("启停审批流程失败：", err)
		return errors.New("启停审批流程失败")
	}
	return nil
}

// ensureFlowCanDisable 停用前置校验：流程被启用中的工单类型引用时拒绝（Toggle 与 Edit 共用）。
func ensureFlowCanDisable(db *gorm.DB, flowId int) error {
	var typeNames []string
	if err := db.Model(&models.OpsTicketType{}).
		Where("flow_id = ? AND del_flag = ? AND enabled = ?", flowId, "0", "1").
		Pluck("name", &typeNames).Error; err != nil {
		return errors.New("检查流程引用失败")
	}
	if len(typeNames) > 0 {
		return badRequest(fmt.Sprintf("该审批流程正被启用中的工单类型「%s」引用，不可停用", strings.Join(typeNames, "、")))
	}
	return nil
}

// Options 启用中的审批流程下拉列表
func (s *TicketFlowService) Options() ([]api.TicketFlowOption, error) {
	var flows []models.OpsTicketFlow
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").
		Order("id asc").Find(&flows).Error; err != nil {
		log.Println("查询审批流程下拉失败：", err)
		return nil, errors.New("查询审批流程下拉失败")
	}
	out := make([]api.TicketFlowOption, 0, len(flows))
	for i := range flows {
		out = append(out, api.TicketFlowOption{Id: flows[i].ID, Name: flows[i].Name})
	}
	return out, nil
}

// validateFlowRequest 校验并归一化流程入参，返回节点模板（Seq 已按顺序生成 1..n）
func (s *TicketFlowService) validateFlowRequest(req *api.TicketFlowRequest, existing *models.OpsTicketFlow) (string, string, string, []models.OpsTicketFlowNode, error) {
	name := strings.TrimSpace(req.Name)
	desc := strings.TrimSpace(req.Description)
	enabled := strings.TrimSpace(req.Enabled)
	if name == "" {
		return "", "", "", nil, badRequest("审批流程名称不能为空")
	}
	if utf8.RuneCountInString(name) > 64 {
		return "", "", "", nil, badRequest("审批流程名称不能超过 64 个字符")
	}
	if utf8.RuneCountInString(desc) > 500 {
		return "", "", "", nil, badRequest("审批流程说明不能超过 500 个字符")
	}
	if enabled == "" {
		if existing != nil {
			enabled = existing.Enabled
		} else {
			enabled = "1"
		}
	}
	if !IsEnabledFlag(enabled) {
		return "", "", "", nil, badRequest("enabled 仅支持 '1' 或 '0'")
	}
	if len(req.Nodes) == 0 {
		return "", "", "", nil, badRequest("审批流程至少需要 1 个节点")
	}

	nodes := make([]models.OpsTicketFlowNode, 0, len(req.Nodes))
	approverSets := make([]approverSet, 0, len(req.Nodes))
	for i, in := range req.Nodes {
		nodeName := strings.TrimSpace(in.Name)
		if nodeName == "" {
			return "", "", "", nil, badRequest(fmt.Sprintf("第 %d 个节点名称不能为空", i+1))
		}
		if utf8.RuneCountInString(nodeName) > 64 {
			return "", "", "", nil, badRequest(fmt.Sprintf("第 %d 个节点名称不能超过 64 个字符", i+1))
		}
		approverType := strings.TrimSpace(in.ApproverType)
		if !IsApproverType(approverType) {
			return "", "", "", nil, badRequest(fmt.Sprintf("节点「%s」审批人类型不合法，仅支持 user/role", nodeName))
		}
		canonical := CanonicalIDs(in.ApproverIds)
		if canonical == "" {
			return "", "", "", nil, badRequest(fmt.Sprintf("节点「%s」审批人不能为空", nodeName))
		}
		mode := strings.TrimSpace(in.ApproveMode)
		if mode == "" {
			mode = ApproveModeAny
		}
		if mode == ApproveModeAll {
			return "", "", "", nil, badRequest("暂不支持会签（all）审批模式，请选择或签（any）")
		}
		if mode != ApproveModeAny {
			return "", "", "", nil, badRequest(fmt.Sprintf("节点「%s」审批模式不合法，仅支持 any", nodeName))
		}
		nodes = append(nodes, models.OpsTicketFlowNode{
			Seq:          i + 1,
			Name:         nodeName,
			ApproverType: approverType,
			ApproverIds:  canonical,
			ApproveMode:  mode,
		})
		approverSets = append(approverSets, approverSet{Type: approverType, Ids: ParseIDs(canonical)})
	}

	// 审批人必须存在（用户/角色均可解析），提示性校验
	userIds := make([]int, 0)
	roleIds := make([]int, 0)
	for _, set := range approverSets {
		if set.Type == ApproverTypeUser {
			userIds = append(userIds, set.Ids...)
		} else {
			roleIds = append(roleIds, set.Ids...)
		}
	}
	existingUsers, err := loadExistingIds(&models.SysUser{}, userIds)
	if err != nil {
		return "", "", "", nil, errors.New("校验审批用户失败")
	}
	existingRoles, err := loadExistingIds(&models.SysRole{}, roleIds)
	if err != nil {
		return "", "", "", nil, errors.New("校验审批角色失败")
	}
	for i := range nodes {
		for _, id := range ParseIDs(nodes[i].ApproverIds) {
			if nodes[i].ApproverType == ApproverTypeUser {
				if !existingUsers[id] {
					return "", "", "", nil, badRequest(fmt.Sprintf("节点「%s」包含不存在的用户（ID: %d）", nodes[i].Name, id))
				}
			} else if !existingRoles[id] {
				return "", "", "", nil, badRequest(fmt.Sprintf("节点「%s」包含不存在的角色（ID: %d）", nodes[i].Name, id))
			}
		}
	}
	return name, desc, enabled, nodes, nil
}

// loadExistingIds 查询未删除的用户/角色中存在的 ID 集合
func loadExistingIds(model any, ids []int) (map[int]bool, error) {
	out := map[int]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	unique := make([]int, 0, len(ids))
	seen := map[int]bool{}
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return out, nil
	}
	rows := make([]int, 0, len(unique))
	if err := models.DB.Model(model).Where("id IN ? AND del_flag = ?", unique, "0").Pluck("id", &rows).Error; err != nil {
		return out, err
	}
	for _, id := range rows {
		out[id] = true
	}
	return out, nil
}

// ---- 审批人名称解析（流程模板与工单节点实例共用） ----

type approverSet struct {
	Type string
	Ids  []int
}

func loadApproverNameMaps(sets []approverSet) (map[int]string, map[int]string, error) {
	userIds := make([]int, 0)
	roleIds := make([]int, 0)
	seenUser := map[int]bool{}
	seenRole := map[int]bool{}
	for _, set := range sets {
		for _, id := range set.Ids {
			if id <= 0 {
				continue
			}
			if set.Type == ApproverTypeUser {
				if !seenUser[id] {
					seenUser[id] = true
					userIds = append(userIds, id)
				}
			} else if set.Type == ApproverTypeRole {
				if !seenRole[id] {
					seenRole[id] = true
					roleIds = append(roleIds, id)
				}
			}
		}
	}
	userNames := map[int]string{}
	if len(userIds) > 0 {
		var users []models.SysUser
		if err := models.DB.Select("id, user_name").Where("id IN ?", userIds).Find(&users).Error; err != nil {
			return nil, nil, err
		}
		for i := range users {
			userNames[users[i].ID] = users[i].UserName
		}
	}
	roleNames := map[int]string{}
	if len(roleIds) > 0 {
		var roles []models.SysRole
		if err := models.DB.Select("id, name").Where("id IN ?", roleIds).Find(&roles).Error; err != nil {
			return nil, nil, err
		}
		for i := range roles {
			roleNames[roles[i].ID] = roles[i].Name
		}
	}
	return userNames, roleNames, nil
}

func buildApproverNames(approverType string, ids []int, userNames, roleNames map[int]string) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if approverType == ApproverTypeUser {
			names = append(names, userNames[id])
		} else {
			names = append(names, roleNames[id])
		}
	}
	return names
}
