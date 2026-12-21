package ticket

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	api "github.com/zhany/ops-go/controllers/ticket/api"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// TicketService 工单 CRUD、列表/详情/数据范围、提交
type TicketService struct{}

// MinePage 我的工单：强制 applicant_id = 当前用户（忽略任何请求体身份字段）
func (s *TicketService) MinePage(actor *Actor, req *api.TicketMinePageRequest) (models.PageResult[api.TicketRow], error) {
	pageNum, pageSize := NormalizePage(req.PageNum, req.PageSize)
	now := time.Now()
	result, err := models.Paginate[models.OpsTicket](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ? AND applicant_id = ?", "0", actor.UserId)
		if req.Status != "" {
			db = db.Where("status = ?", req.Status)
		}
		if req.TypeId > 0 {
			db = db.Where("type_id = ?", req.TypeId)
		}
		if req.Priority != "" {
			db = db.Where("priority = ?", req.Priority)
		}
		db = applyTicketKeyword(db, req.Keyword)
		db = applyOverdueFilter(db, req.Overdue, now)
		return db.Order("created_at desc, id desc")
	})
	if err != nil {
		log.Println("查询我的工单失败：", err)
		return models.PageResult[api.TicketRow]{}, errors.New("查询我的工单失败")
	}
	return s.toRowPage(result)
}

// TodoPage 待我审批：当前激活节点匹配我（用户或启用角色，实时匹配）且非自审
func (s *TicketService) TodoPage(actor *Actor, req *api.TicketTodoPageRequest) (models.PageResult[api.TicketRow], error) {
	pageNum, pageSize := NormalizePage(req.PageNum, req.PageSize)
	result, err := models.Paginate[models.OpsTicket](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ? AND status IN ?", "0",
			[]string{TicketStatusPending, TicketStatusApproving})

		likeUser := "%," + strconv.Itoa(actor.UserId) + ",%"
		inner := "(n.approver_type = ? AND n.approver_ids LIKE ?)"
		args := []any{"0", NodeStatusActive, ApproverTypeUser, likeUser}
		for _, roleId := range actor.RoleIds {
			if roleId <= 0 {
				continue
			}
			inner += " OR (n.approver_type = ? AND n.approver_ids LIKE ?)"
			args = append(args, ApproverTypeRole, "%,"+strconv.Itoa(roleId)+",%")
		}
		existsSQL := "EXISTS (SELECT 1 FROM ops_ticket_approval_node n WHERE n.id = ops_ticket.current_node_id " +
			"AND n.ticket_id = ops_ticket.id AND n.del_flag = ? AND n.status = ? AND (" + inner + "))"
		db = db.Where(existsSQL, args...)
		if !actor.IsTicketAdmin {
			db = db.Where("(allow_self_approve = ? OR applicant_id <> ?)", "1", actor.UserId)
		}
		if req.TypeId > 0 {
			db = db.Where("type_id = ?", req.TypeId)
		}
		if req.Priority != "" {
			db = db.Where("priority = ?", req.Priority)
		}
		db = applyTicketKeyword(db, req.Keyword)
		return db.Order("updated_at desc, id desc")
	})
	if err != nil {
		log.Println("查询待我审批失败：", err)
		return models.PageResult[api.TicketRow]{}, errors.New("查询待我审批失败")
	}
	return s.toRowPage(result)
}

// HandledPage 经手工单：我 approve/reject 过的工单（任一状态）
func (s *TicketService) HandledPage(actor *Actor, req *api.TicketHandledPageRequest) (models.PageResult[api.TicketRow], error) {
	pageNum, pageSize := NormalizePage(req.PageNum, req.PageSize)
	result, err := models.Paginate[models.OpsTicket](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		db = db.Where("EXISTS (SELECT 1 FROM ops_ticket_record r WHERE r.ticket_id = ops_ticket.id "+
			"AND r.operator_id = ? AND r.action IN (?, ?) AND r.del_flag = ?)",
			actor.UserId, ActionApprove, ActionReject, "0")
		if req.TypeId > 0 {
			db = db.Where("type_id = ?", req.TypeId)
		}
		if req.Status != "" {
			db = db.Where("status = ?", req.Status)
		}
		db = applyTicketKeyword(db, req.Keyword)
		return db.Order("updated_at desc, id desc")
	})
	if err != nil {
		log.Println("查询经手工单失败：", err)
		return models.PageResult[api.TicketRow]{}, errors.New("查询经手工单失败")
	}
	return s.toRowPage(result)
}

// AllPage 全部工单：仅工单管理员
func (s *TicketService) AllPage(actor *Actor, req *api.TicketAllPageRequest) (models.PageResult[api.TicketRow], error) {
	if !actor.IsTicketAdmin {
		return models.PageResult[api.TicketRow]{}, forbidden("仅工单管理员可查看全部工单")
	}
	pageNum, pageSize := NormalizePage(req.PageNum, req.PageSize)
	now := time.Now()
	result, err := models.Paginate[models.OpsTicket](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if req.Status != "" {
			db = db.Where("status = ?", req.Status)
		}
		if req.TypeId > 0 {
			db = db.Where("type_id = ?", req.TypeId)
		}
		if req.Priority != "" {
			db = db.Where("priority = ?", req.Priority)
		}
		if applicant := strings.ToLower(strings.TrimSpace(req.Applicant)); applicant != "" {
			db = db.Where("LOWER(applicant_name) LIKE ?", "%"+applicant+"%")
		}
		if req.StartAt > 0 {
			db = db.Where("created_at >= ?", time.Unix(req.StartAt, 0))
		}
		if req.EndAt > 0 {
			db = db.Where("created_at < ?", time.Unix(req.EndAt, 0).Add(time.Second))
		}
		db = applyTicketKeyword(db, req.Keyword)
		db = applyOverdueFilter(db, req.Overdue, now)
		return db.Order("created_at desc, id desc")
	})
	if err != nil {
		log.Println("查询全部工单失败：", err)
		return models.PageResult[api.TicketRow]{}, errors.New("查询全部工单失败")
	}
	return s.toRowPage(result)
}

// Add 新建工单草稿；事务内插入后回填工单号 TK<YYYYMMDD>-<id 六位补零>
func (s *TicketService) Add(actor *Actor, req *api.TicketAddRequest) (int, string, error) {
	if req.TypeId <= 0 {
		return 0, "", badRequest("参数不合法：请选择工单类型")
	}
	var ticketType models.OpsTicketType
	if err := models.DB.Where("id = ? AND del_flag = ?", req.TypeId, "0").First(&ticketType).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, "", badRequest("工单类型不存在或已停用")
		}
		return 0, "", errors.New("查询工单类型失败")
	}
	if ticketType.Enabled != "1" {
		return 0, "", badRequest("工单类型不存在或已停用")
	}
	title := strings.TrimSpace(req.Title)
	content := req.Content
	priority := strings.TrimSpace(req.Priority)
	extra := strings.TrimSpace(req.Extra)
	remark := strings.TrimSpace(req.Remark)
	if title == "" {
		return 0, "", badRequest("工单标题不能为空")
	}
	if utf8.RuneCountInString(title) > 128 {
		return 0, "", badRequest("工单标题不能超过 128 个字符")
	}
	if utf8.RuneCountInString(content) > 20000 {
		return 0, "", badRequest("工单正文不能超过 20000 个字符")
	}
	if utf8.RuneCountInString(remark) > 500 {
		return 0, "", badRequest("备注不能超过 500 个字符")
	}
	if priority == "" {
		priority = TicketPriorityNormal
	}
	if !IsPriority(priority) {
		return 0, "", badRequest("优先级不合法，可选值：low/normal/high/urgent")
	}
	if extra == "" {
		extra = "{}"
	} else if !isJSONObject(extra) {
		return 0, "", badRequest("扩展信息必须是合法的 JSON 对象")
	}

	placeholder, err := tempTicketNo()
	if err != nil {
		return 0, "", errors.New("生成工单号失败")
	}
	var ticketId int
	var ticketNo string
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		t := models.OpsTicket{
			TicketNo:         placeholder,
			TypeId:           ticketType.ID,
			TypeName:         ticketType.Name,
			Title:            title,
			Content:          content,
			Extra:            extra,
			Priority:         priority,
			Status:           TicketStatusDraft,
			ApplicantId:      actor.UserId,
			ApplicantName:    actor.UserName,
			Round:            0,
			SlaHours:         ticketType.SlaHours,
			NeedExecute:      ticketType.NeedExecute,
			AllowSelfApprove: ticketType.AllowSelfApprove,
		}
		t.Remark = remark
		t.CreateBy = actor.UserName
		t.DelFlag = "0"
		if err := tx.Create(&t).Error; err != nil {
			return err
		}
		no := fmt.Sprintf("TK%s-%06d", time.Now().Format("20060102"), t.ID)
		if err := tx.Model(&models.OpsTicket{}).Where("id = ?", t.ID).Update("ticket_no", no).Error; err != nil {
			return err
		}
		ticketId = t.ID
		ticketNo = no
		return nil
	})
	if txErr != nil {
		log.Println("新建工单失败：", txErr)
		return 0, "", errors.New("新建工单失败")
	}
	return ticketId, ticketNo, nil
}

// Edit 编辑草稿：仅申请人本人；不能修改申请人/状态/轮次
func (s *TicketService) Edit(actor *Actor, req *api.TicketEditRequest) error {
	if req.Id <= 0 {
		return badRequest("参数不合法：缺少工单ID")
	}
	ticket, err := s.loadTicket(req.Id)
	if err != nil {
		return errors.New("查询工单失败")
	}
	if ticket == nil {
		return badRequest("工单不存在")
	}
	if actor.UserId != ticket.ApplicantId {
		return forbidden("仅申请人可编辑工单")
	}
	if ticket.Status != TicketStatusDraft {
		return badRequest("仅草稿状态的工单可编辑")
	}
	if req.TypeId <= 0 {
		return badRequest("参数不合法：请选择工单类型")
	}
	var ticketType models.OpsTicketType
	if err := models.DB.Where("id = ? AND del_flag = ?", req.TypeId, "0").First(&ticketType).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("工单类型不存在或已停用")
		}
		return errors.New("查询工单类型失败")
	}
	if ticketType.Enabled != "1" {
		return badRequest("工单类型不存在或已停用")
	}
	title := strings.TrimSpace(req.Title)
	content := req.Content
	priority := strings.TrimSpace(req.Priority)
	extra := strings.TrimSpace(req.Extra)
	if title == "" {
		return badRequest("工单标题不能为空")
	}
	if utf8.RuneCountInString(title) > 128 {
		return badRequest("工单标题不能超过 128 个字符")
	}
	if utf8.RuneCountInString(content) > 20000 {
		return badRequest("工单正文不能超过 20000 个字符")
	}
	if priority == "" {
		priority = TicketPriorityNormal
	}
	if !IsPriority(priority) {
		return badRequest("优先级不合法，可选值：low/normal/high/urgent")
	}
	if extra == "" {
		extra = "{}"
	} else if !isJSONObject(extra) {
		return badRequest("扩展信息必须是合法的 JSON 对象")
	}
	res := models.DB.Model(&models.OpsTicket{}).
		Where("id = ? AND status = ? AND del_flag = ?", ticket.ID, TicketStatusDraft, "0").
		Updates(map[string]any{
			"type_id":            ticketType.ID,
			"type_name":          ticketType.Name,
			"title":              title,
			"content":            content,
			"priority":           priority,
			"extra":              extra,
			"sla_hours":          ticketType.SlaHours,
			"need_execute":       ticketType.NeedExecute,
			"allow_self_approve": ticketType.AllowSelfApprove,
			"update_by":          actor.UserName,
		})
	if res.Error != nil {
		log.Println("编辑工单失败：", res.Error)
		return errors.New("编辑工单失败")
	}
	if res.RowsAffected == 0 {
		return ErrTicketStateChanged
	}
	return nil
}

// Delete 删除草稿：仅草稿；申请人本人或管理员；软删
func (s *TicketService) Delete(actor *Actor, id int) error {
	if id <= 0 {
		return badRequest("参数不合法：缺少工单ID")
	}
	ticket, err := s.loadTicket(id)
	if err != nil {
		return errors.New("查询工单失败")
	}
	if ticket == nil {
		return badRequest("工单不存在")
	}
	if ticket.Status != TicketStatusDraft {
		return badRequest("仅草稿状态的工单可删除")
	}
	if !(actor.IsTicketAdmin || actor.UserId == ticket.ApplicantId) {
		return forbidden("仅申请人或工单管理员可删除工单")
	}
	res := models.DB.Model(&models.OpsTicket{}).
		Where("id = ? AND status = ? AND del_flag = ?", ticket.ID, TicketStatusDraft, "0").
		Updates(map[string]any{"del_flag": "1", "update_by": actor.UserName})
	if res.Error != nil {
		log.Println("删除工单失败：", res.Error)
		return errors.New("删除工单失败")
	}
	if res.RowsAffected == 0 {
		return ErrTicketStateChanged
	}
	return nil
}

// Submit 提交审批：快照流程节点、CAS 更新工单、写 submit 记录
func (s *TicketService) Submit(actor *Actor, id int) error {
	if id <= 0 {
		return badRequest("参数不合法：缺少工单ID")
	}
	ticket, err := s.loadTicket(id)
	if err != nil {
		return errors.New("查询工单失败")
	}
	if ticket == nil {
		return badRequest("工单不存在")
	}
	if actor.UserId != ticket.ApplicantId {
		return forbidden("仅申请人可提交工单")
	}
	if ticket.Status != TicketStatusDraft {
		return badRequest("仅草稿状态的工单可提交审批")
	}
	var ticketType models.OpsTicketType
	if err := models.DB.Where("id = ? AND del_flag = ?", ticket.TypeId, "0").First(&ticketType).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("工单类型不存在或已停用")
		}
		return errors.New("查询工单类型失败")
	}
	if ticketType.Enabled != "1" {
		return badRequest("工单类型已停用，无法提交")
	}
	if ticketType.SlaHours > MaxSlaHours {
		return badRequest(fmt.Sprintf("工单类型 SLA 配置超过上限（%d 小时），请联系管理员修正", MaxSlaHours))
	}
	if ticketType.FlowId <= 0 {
		return badRequest("工单类型未绑定审批流程，无法提交")
	}
	var flow models.OpsTicketFlow
	if err := models.DB.Where("id = ? AND del_flag = ?", ticketType.FlowId, "0").First(&flow).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("审批流程不存在，无法提交")
		}
		return errors.New("查询审批流程失败")
	}
	if flow.Enabled != "1" {
		return badRequest("审批流程已停用，请先启用或更换流程")
	}
	var flowNodes []models.OpsTicketFlowNode
	if err := models.DB.Where("flow_id = ? AND del_flag = ?", flow.ID, "0").
		Order("seq asc, id asc").Find(&flowNodes).Error; err != nil {
		return errors.New("查询审批流程节点失败")
	}
	if len(flowNodes) == 0 {
		return badRequest("审批流程未配置节点，无法提交")
	}
	// 审批人可用性校验：角色取启用角色 + 启用未删除用户；不允许自审时排除申请人
	allowSelf := ticketType.AllowSelfApprove == "1" || actor.IsTicketAdmin
	for i := range flowNodes {
		n := &flowNodes[i]
		if !IsApproverType(n.ApproverType) {
			return badRequest(fmt.Sprintf("审批节点『%s』审批人配置不合法", n.Name))
		}
		ok, err := nodeHasAvailableApprover(n.ApproverType, n.ApproverIds, actor.UserId, allowSelf)
		if err != nil {
			log.Println("校验审批人可用性失败：", err)
			return errors.New("校验审批人可用性失败")
		}
		if !ok {
			return badRequest(fmt.Sprintf("审批节点『%s』没有可用审批人（仅匹配到申请人本人），请调整流程或允许自审", n.Name))
		}
	}

	now := time.Now()
	newRound := ticket.Round + 1
	var dueAt *time.Time
	if ticketType.SlaHours > 0 {
		d := now.Add(time.Duration(ticketType.SlaHours) * time.Hour)
		dueAt = &d
	}
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		firstNodeId := 0
		firstNodeSeq := 0
		for i := range flowNodes {
			fn := &flowNodes[i]
			node := models.OpsTicketApprovalNode{
				TicketId:     ticket.ID,
				Round:        newRound,
				Seq:          fn.Seq,
				Name:         fn.Name,
				ApproveMode:  fn.ApproveMode,
				ApproverType: fn.ApproverType,
				ApproverIds:  fn.ApproverIds,
				Status:       NodeStatusWaiting,
			}
			if i == 0 {
				node.Status = NodeStatusActive
			}
			node.DelFlag = "0"
			if err := tx.Create(&node).Error; err != nil {
				return err
			}
			if i == 0 {
				firstNodeId = node.ID
				firstNodeSeq = node.Seq
			}
		}
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status = ? AND round = ? AND del_flag = ?",
				ticket.ID, TicketStatusDraft, ticket.Round, "0").
			Updates(map[string]any{
				"status":             TicketStatusPending,
				"round":              newRound,
				"current_node_id":    firstNodeId,
				"current_node_seq":   firstNodeSeq,
				"submitted_at":       now,
				"due_at":             dueAt,
				"approved_at":        nil,
				"sla_hours":          ticketType.SlaHours,
				"need_execute":       ticketType.NeedExecute,
				"allow_self_approve": ticketType.AllowSelfApprove,
				"flow_id":            flow.ID,
				"flow_name":          flow.Name,
				"type_name":          ticketType.Name,
				"update_by":          actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		rec := models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        newRound,
			NodeId:       0,
			Action:       ActionSubmit,
			FromStatus:   TicketStatusDraft,
			ToStatus:     TicketStatusPending,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			DedupKey:     DedupKeyTicket(ticket.ID, newRound, ActionSubmit),
		}
		rec.DelFlag = "0"
		if err := tx.Create(&rec).Error; err != nil {
			if isDuplicateKey(err) {
				return ErrDuplicateAction
			}
			return err
		}
		return nil
	})
	if txErr != nil {
		var bizErr *BizError
		if errors.As(txErr, &bizErr) {
			return txErr
		}
		// 并发重复提交时，节点 (ticket_id, round, seq) 或 submit 幂等键唯一约束先命中
		if isDuplicateKey(txErr) {
			return ErrDuplicateAction
		}
		log.Println("提交工单失败：", txErr)
		return errors.New("提交工单失败")
	}
	return nil
}

// Detail 工单详情：canView 校验 + 节点进度 + 时间线 + 可执行动作
func (s *TicketService) Detail(actor *Actor, id int) (*api.TicketDetailResponse, error) {
	if id <= 0 {
		return nil, badRequest("参数不合法：缺少工单ID")
	}
	ticket, err := s.loadTicket(id)
	if err != nil {
		log.Println("查询工单详情失败：", err)
		return nil, errors.New("查询工单失败")
	}
	if ticket == nil {
		return nil, forbidden("工单不存在或无权查看")
	}
	nodes, err := s.loadTicketNodes(ticket.ID)
	if err != nil {
		log.Println("查询工单审批节点失败：", err)
		return nil, errors.New("查询工单详情失败")
	}
	handled, err := s.loadHandledFlag(actor.UserId, ticket.ID)
	if err != nil {
		log.Println("查询经手记录失败：", err)
		return nil, errors.New("查询工单详情失败")
	}
	if !CanViewTicket(actor, ticket, nodes, handled) {
		return nil, forbidden("工单不存在或无权查看")
	}

	sets := make([]approverSet, 0, len(nodes))
	for i := range nodes {
		sets = append(sets, approverSet{Type: nodes[i].ApproverType, Ids: ParseIDs(nodes[i].ApproverIds)})
	}
	userNames, roleNames, err := loadApproverNameMaps(sets)
	if err != nil {
		log.Println("解析审批人名称失败：", err)
		return nil, errors.New("查询工单详情失败")
	}
	nodeInfos := make([]api.TicketNodeInfo, 0, len(nodes))
	var currentNodeInfo *api.TicketNodeInfo
	var currentNodeModel *models.OpsTicketApprovalNode
	for i := range nodes {
		n := &nodes[i]
		ids := ParseIDs(n.ApproverIds)
		info := api.TicketNodeInfo{
			Id:            n.ID,
			Round:         n.Round,
			Seq:           n.Seq,
			Name:          n.Name,
			Status:        n.Status,
			ApproveMode:   n.ApproveMode,
			ApproverType:  n.ApproverType,
			ApproverIds:   ids,
			ApproverNames: buildApproverNames(n.ApproverType, ids, userNames, roleNames),
			ApproverId:    n.ApproverId,
			ApproverName:  n.ApproverName,
			Comment:       n.Comment,
			ActedAt:       n.ActedAt,
		}
		nodeInfos = append(nodeInfos, info)
		if n.ID == ticket.CurrentNodeId && n.Status == NodeStatusActive {
			copyInfo := info
			currentNodeInfo = &copyInfo
			currentNodeModel = n
		}
	}

	var records []models.OpsTicketRecord
	if err := models.DB.Where("ticket_id = ? AND del_flag = ?", ticket.ID, "0").
		Order("created_at asc, id asc").Find(&records).Error; err != nil {
		log.Println("查询工单流转记录失败：", err)
		return nil, errors.New("查询工单详情失败")
	}
	var comments []models.OpsTicketComment
	if err := models.DB.Where("ticket_id = ? AND del_flag = ?", ticket.ID, "0").
		Order("created_at asc, id asc").Find(&comments).Error; err != nil {
		log.Println("查询工单评论失败：", err)
		return nil, errors.New("查询工单详情失败")
	}
	timeline, truncated := MergeTimeline(records, comments, TimelineLimit)

	rows, err := s.buildTicketRows([]models.OpsTicket{*ticket})
	if err != nil {
		log.Println("组装工单行失败：", err)
		return nil, errors.New("查询工单详情失败")
	}
	detail := &api.TicketDetailResponse{
		TicketRow:         rows[0],
		Content:           ticket.Content,
		Extra:             ticket.Extra,
		Remark:            ticket.Remark,
		Result:            ticket.Result,
		BizType:           ticket.BizType,
		BizId:             ticket.BizId,
		ClosedAt:          ticket.ClosedAt,
		CancelledAt:       ticket.CancelledAt,
		CurrentNode:       currentNodeInfo,
		Nodes:             nodeInfos,
		Timeline:          timeline,
		TimelineTruncated: truncated,
		Actions:           ComputeActions(actor, ticket, currentNodeModel, true),
	}
	return detail, nil
}

// ---- 内部辅助 ----

func (s *TicketService) loadTicket(id int) (*models.OpsTicket, error) {
	var ticket models.OpsTicket
	err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&ticket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (s *TicketService) loadTicketNodes(ticketId int) ([]models.OpsTicketApprovalNode, error) {
	var nodes []models.OpsTicketApprovalNode
	err := models.DB.Where("ticket_id = ? AND del_flag = ?", ticketId, "0").
		Order("round asc, seq asc, id asc").Find(&nodes).Error
	return nodes, err
}

func (s *TicketService) loadHandledFlag(operatorId, ticketId int) (bool, error) {
	var count int64
	err := models.DB.Model(&models.OpsTicketRecord{}).
		Where("ticket_id = ? AND operator_id = ? AND action IN (?, ?) AND del_flag = ?",
			ticketId, operatorId, ActionApprove, ActionReject, "0").
		Count(&count).Error
	return count > 0, err
}

func (s *TicketService) toRowPage(result models.PageResult[models.OpsTicket]) (models.PageResult[api.TicketRow], error) {
	rows, err := s.buildTicketRows(result.Data)
	if err != nil {
		return models.PageResult[api.TicketRow]{}, errors.New("组装工单列表失败")
	}
	return models.PageResult[api.TicketRow]{
		Total:     result.Total,
		PageNum:   result.PageNum,
		PageSize:  result.PageSize,
		TotalPage: result.TotalPage,
		Data:      rows,
	}, nil
}

func (s *TicketService) buildTicketRows(tickets []models.OpsTicket) ([]api.TicketRow, error) {
	now := time.Now()
	nodeIds := make([]int, 0)
	for i := range tickets {
		if tickets[i].CurrentNodeId > 0 {
			nodeIds = append(nodeIds, tickets[i].CurrentNodeId)
		}
	}
	nodeNames := map[int]string{}
	if len(nodeIds) > 0 {
		var nodes []models.OpsTicketApprovalNode
		if err := models.DB.Select("id, name").Where("id IN ? AND del_flag = ?", nodeIds, "0").
			Find(&nodes).Error; err != nil {
			return nil, err
		}
		for i := range nodes {
			nodeNames[nodes[i].ID] = nodes[i].Name
		}
	}
	rows := make([]api.TicketRow, 0, len(tickets))
	for i := range tickets {
		t := &tickets[i]
		rows = append(rows, api.TicketRow{
			Id:               t.ID,
			TicketNo:         t.TicketNo,
			TypeId:           t.TypeId,
			TypeName:         t.TypeName,
			Title:            t.Title,
			Priority:         t.Priority,
			Status:           t.Status,
			ApplicantId:      t.ApplicantId,
			ApplicantName:    t.ApplicantName,
			CurrentNodeId:    t.CurrentNodeId,
			CurrentNodeSeq:   t.CurrentNodeSeq,
			CurrentNodeName:  nodeNames[t.CurrentNodeId],
			Round:            t.Round,
			FlowName:         t.FlowName,
			NeedExecute:      t.NeedExecute,
			AllowSelfApprove: t.AllowSelfApprove,
			SlaHours:         t.SlaHours,
			SubmittedAt:      t.SubmittedAt,
			ApprovedAt:       t.ApprovedAt,
			ExecStartedAt:    t.ExecStartedAt,
			CompletedAt:      t.CompletedAt,
			DueAt:            t.DueAt,
			Overdue:          IsOverdueOpen(t.Status, t.DueAt, now),
			OverdueCompleted: IsOverdueCompleted(t.CompletedAt, t.DueAt),
			CreatedAt:        t.CreatedAt,
			UpdatedAt:        t.UpdatedAt,
		})
	}
	return rows, nil
}

func applyTicketKeyword(db *gorm.DB, keyword string) *gorm.DB {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" {
		return db
	}
	return db.Where("(LOWER(ticket_no) LIKE ? OR LOWER(title) LIKE ?)", "%"+kw+"%", "%"+kw+"%")
}

func applyOverdueFilter(db *gorm.DB, overdue string, now time.Time) *gorm.DB {
	if overdue != "true" && overdue != "1" {
		return db
	}
	return db.Where("due_at IS NOT NULL AND due_at < ? AND status IN ?", now, OpenStatuses())
}

func tempTicketNo() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "TMP-" + hex.EncodeToString(buf), nil
}

// nodeHasAvailableApprover 节点是否至少存在一名可用审批人（user 取启用用户；role 取启用角色下启用用户）
func nodeHasAvailableApprover(approverType, approverIds string, applicantId int, allowSelf bool) (bool, error) {
	ids := ParseIDs(approverIds)
	if len(ids) == 0 {
		return false, nil
	}
	var available []int
	if approverType == ApproverTypeUser {
		if err := models.DB.Model(&models.SysUser{}).
			Where("id IN ? AND status = ? AND del_flag = ?", ids, "1", "0").
			Pluck("id", &available).Error; err != nil {
			return false, err
		}
	} else if approverType == ApproverTypeRole {
		if err := models.DB.Table("sys_user AS u").
			Joins("JOIN sys_user_role AS ur ON ur.user_id = u.id").
			Joins("JOIN sys_role AS r ON r.id = ur.role_id").
			Where("r.id IN ? AND r.status = ? AND r.del_flag = ? AND u.status = ? AND u.del_flag = ?",
				ids, "1", "0", "1", "0").
			Pluck("u.id", &available).Error; err != nil {
			return false, err
		}
	} else {
		return false, nil
	}
	for _, id := range available {
		if allowSelf || id != applicantId {
			return true, nil
		}
	}
	return false, nil
}
