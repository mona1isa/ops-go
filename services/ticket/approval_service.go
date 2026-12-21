package ticket

import (
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// ApprovalService 工单状态机流转：同意/驳回/撤回/取消/开始执行/完成/关闭。
// 所有状态转移在单个事务内按「CAS 工单 → CAS 节点 → 写流转记录」顺序完成。
type ApprovalService struct{}

// Approve 同意当前激活节点；有下一节点则流转到下一节点（approving），否则 approved
func (s *ApprovalService) Approve(actor *Actor, id int, comment string) error {
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > 1000 {
		return badRequest("审批意见不能超过 1000 个字符")
	}
	ticket, err := s.loadTicketForAction(id)
	if err != nil {
		return err
	}
	if ticket.Status != TicketStatusPending && ticket.Status != TicketStatusApproving {
		return badRequest("当前工单状态不可审批")
	}
	node, err := s.loadActiveNode(ticket)
	if err != nil {
		return err
	}
	if err := checkNodeApprover(actor, ticket, node); err != nil {
		return err
	}

	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		var next models.OpsTicketApprovalNode
		nextErr := tx.Where("ticket_id = ? AND round = ? AND seq > ? AND del_flag = ?",
			ticket.ID, ticket.Round, node.Seq, "0").
			Order("seq asc, id asc").First(&next).Error
		hasNext := nextErr == nil
		if nextErr != nil && !errors.Is(nextErr, gorm.ErrRecordNotFound) {
			return nextErr
		}

		toStatus := TicketStatusApproved
		updates := map[string]any{
			"status":           TicketStatusApproved,
			"current_node_id":  0,
			"current_node_seq": 0,
			"approved_at":      now,
			"update_by":        actor.UserName,
		}
		if hasNext {
			toStatus = TicketStatusApproving
			updates = map[string]any{
				"status":           TicketStatusApproving,
				"current_node_id":  next.ID,
				"current_node_seq": next.Seq,
				"update_by":        actor.UserName,
			}
		}
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status IN ? AND round = ? AND current_node_id = ? AND del_flag = ?",
				ticket.ID, []string{TicketStatusPending, TicketStatusApproving},
				ticket.Round, ticket.CurrentNodeId, "0").
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}

		nodeRes := tx.Model(&models.OpsTicketApprovalNode{}).
			Where("id = ? AND status = ? AND del_flag = ?", node.ID, NodeStatusActive, "0").
			Updates(map[string]any{
				"status":        NodeStatusApproved,
				"approver_id":   actor.UserId,
				"approver_name": actor.UserName,
				"comment":       comment,
				"acted_at":      now,
			})
		if nodeRes.Error != nil {
			return nodeRes.Error
		}
		if nodeRes.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		if hasNext {
			nextRes := tx.Model(&models.OpsTicketApprovalNode{}).
				Where("id = ? AND status = ? AND del_flag = ?", next.ID, NodeStatusWaiting, "0").
				Updates(map[string]any{"status": NodeStatusActive})
			if nextRes.Error != nil {
				return nextRes.Error
			}
			if nextRes.RowsAffected == 0 {
				return ErrTicketStateChanged
			}
		}
		return writeRecord(tx, models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        ticket.Round,
			NodeId:       node.ID,
			NodeName:     node.Name,
			Action:       ActionApprove,
			FromStatus:   ticket.Status,
			ToStatus:     toStatus,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			Comment:      comment,
			DedupKey:     DedupKeyNode(ticket.ID, ticket.Round, node.ID, ActionApprove),
		})
	})
	if txErr != nil {
		return s.wrapTxError("审批同意", txErr)
	}
	return nil
}

// Reject 驳回：comment 必填；当前节点 rejected，其余 waiting 节点 cancelled
func (s *ApprovalService) Reject(actor *Actor, id int, comment string) error {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return badRequest("驳回时必须填写审批意见")
	}
	if utf8.RuneCountInString(comment) > 1000 {
		return badRequest("审批意见不能超过 1000 个字符")
	}
	ticket, err := s.loadTicketForAction(id)
	if err != nil {
		return err
	}
	if ticket.Status != TicketStatusPending && ticket.Status != TicketStatusApproving {
		return badRequest("当前工单状态不可审批")
	}
	node, err := s.loadActiveNode(ticket)
	if err != nil {
		return err
	}
	if err := checkNodeApprover(actor, ticket, node); err != nil {
		return err
	}

	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status IN ? AND round = ? AND current_node_id = ? AND del_flag = ?",
				ticket.ID, []string{TicketStatusPending, TicketStatusApproving},
				ticket.Round, ticket.CurrentNodeId, "0").
			Updates(map[string]any{
				"status":           TicketStatusRejected,
				"current_node_id":  0,
				"current_node_seq": 0,
				"update_by":        actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		nodeRes := tx.Model(&models.OpsTicketApprovalNode{}).
			Where("id = ? AND status = ? AND del_flag = ?", node.ID, NodeStatusActive, "0").
			Updates(map[string]any{
				"status":        NodeStatusRejected,
				"approver_id":   actor.UserId,
				"approver_name": actor.UserName,
				"comment":       comment,
				"acted_at":      now,
			})
		if nodeRes.Error != nil {
			return nodeRes.Error
		}
		if nodeRes.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		if err := tx.Model(&models.OpsTicketApprovalNode{}).
			Where("ticket_id = ? AND round = ? AND status = ? AND del_flag = ?",
				ticket.ID, ticket.Round, NodeStatusWaiting, "0").
			Update("status", NodeStatusCancelled).Error; err != nil {
			return err
		}
		return writeRecord(tx, models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        ticket.Round,
			NodeId:       node.ID,
			NodeName:     node.Name,
			Action:       ActionReject,
			FromStatus:   ticket.Status,
			ToStatus:     TicketStatusRejected,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			Comment:      comment,
			DedupKey:     DedupKeyNode(ticket.ID, ticket.Round, node.ID, ActionReject),
		})
	})
	if txErr != nil {
		return s.wrapTxError("审批驳回", txErr)
	}
	return nil
}

// Withdraw 申请人撤回：pending/approving → draft；未完成节点作废，round 不变
func (s *ApprovalService) Withdraw(actor *Actor, id int, comment string) error {
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > 1000 {
		return badRequest("撤回原因不能超过 1000 个字符")
	}
	ticket, err := s.loadTicketForAction(id)
	if err != nil {
		return err
	}
	if actor.UserId != ticket.ApplicantId {
		return forbidden("仅申请人可撤回工单")
	}
	if ticket.Status != TicketStatusPending && ticket.Status != TicketStatusApproving {
		return badRequest("仅待审批或审批中的工单可撤回")
	}

	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status IN ? AND round = ? AND current_node_id = ? AND del_flag = ?",
				ticket.ID, []string{TicketStatusPending, TicketStatusApproving},
				ticket.Round, ticket.CurrentNodeId, "0").
			Updates(map[string]any{
				"status":           TicketStatusDraft,
				"current_node_id":  0,
				"current_node_seq": 0,
				"update_by":        actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		if err := tx.Model(&models.OpsTicketApprovalNode{}).
			Where("ticket_id = ? AND round = ? AND status IN ? AND del_flag = ?",
				ticket.ID, ticket.Round, []string{NodeStatusWaiting, NodeStatusActive}, "0").
			Update("status", NodeStatusCancelled).Error; err != nil {
			return err
		}
		return writeRecord(tx, models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        ticket.Round,
			NodeId:       0,
			Action:       ActionWithdraw,
			FromStatus:   ticket.Status,
			ToStatus:     TicketStatusDraft,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			Comment:      comment,
			DedupKey:     DedupKeyTicket(ticket.ID, ticket.Round, ActionWithdraw),
		})
	})
	if txErr != nil {
		return s.wrapTxError("撤回工单", txErr)
	}
	return nil
}

// Cancel 取消：pending/approving/approved 由申请人或管理员；executing 仅管理员；comment 必填
func (s *ApprovalService) Cancel(actor *Actor, id int, comment string) error {
	ticket, err := s.loadTicketForAction(id)
	if err != nil {
		return err
	}
	if !(actor.IsTicketAdmin || actor.UserId == ticket.ApplicantId) {
		return forbidden("仅申请人或工单管理员可取消工单")
	}
	switch ticket.Status {
	case TicketStatusPending, TicketStatusApproving, TicketStatusApproved:
		// 申请人或管理员均可
	case TicketStatusExecuting:
		if !actor.IsTicketAdmin {
			return forbidden("仅工单管理员可取消执行中的工单")
		}
	default:
		return badRequest("当前工单状态不可取消")
	}
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return badRequest("取消工单必须填写原因")
	}
	if utf8.RuneCountInString(comment) > 1000 {
		return badRequest("取消原因不能超过 1000 个字符")
	}
	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status = ? AND round = ? AND current_node_id = ? AND del_flag = ?",
				ticket.ID, ticket.Status, ticket.Round, ticket.CurrentNodeId, "0").
			Updates(map[string]any{
				"status":           TicketStatusCancelled,
				"cancelled_at":     now,
				"current_node_id":  0,
				"current_node_seq": 0,
				"update_by":        actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		if err := tx.Model(&models.OpsTicketApprovalNode{}).
			Where("ticket_id = ? AND round = ? AND status IN ? AND del_flag = ?",
				ticket.ID, ticket.Round, []string{NodeStatusWaiting, NodeStatusActive}, "0").
			Update("status", NodeStatusCancelled).Error; err != nil {
			return err
		}
		return writeRecord(tx, models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        ticket.Round,
			NodeId:       0,
			Action:       ActionCancel,
			FromStatus:   ticket.Status,
			ToStatus:     TicketStatusCancelled,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			Comment:      comment,
			DedupKey:     DedupKeyTicket(ticket.ID, ticket.Round, ActionCancel),
		})
	})
	if txErr != nil {
		return s.wrapTxError("取消工单", txErr)
	}
	return nil
}

// StartExecute 开始执行：approved → executing，要求快照 need_execute='1'
func (s *ApprovalService) StartExecute(actor *Actor, id int) error {
	ticket, err := s.loadTicketForAction(id)
	if err != nil {
		return err
	}
	if !(actor.IsTicketAdmin || actor.UserId == ticket.ApplicantId) {
		return forbidden("仅申请人或工单管理员可开始执行工单")
	}
	if ticket.Status != TicketStatusApproved {
		return badRequest("仅已通过的工单可开始执行")
	}
	if ticket.NeedExecute != "1" {
		return badRequest("该工单无需执行环节，可直接完成或关闭")
	}
	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status = ? AND round = ? AND current_node_id = ? AND del_flag = ?",
				ticket.ID, TicketStatusApproved, ticket.Round, ticket.CurrentNodeId, "0").
			Updates(map[string]any{
				"status":          TicketStatusExecuting,
				"exec_started_at": now,
				"update_by":       actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		return writeRecord(tx, models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        ticket.Round,
			NodeId:       0,
			Action:       ActionStartExecute,
			FromStatus:   TicketStatusApproved,
			ToStatus:     TicketStatusExecuting,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			DedupKey:     DedupKeyTicket(ticket.ID, ticket.Round, ActionStartExecute),
		})
	})
	if txErr != nil {
		return s.wrapTxError("开始执行", txErr)
	}
	return nil
}

// Complete 完成：executing（need_execute='1'）或 approved（need_execute='0'）→ completed
func (s *ApprovalService) Complete(actor *Actor, id int, result string) error {
	result = strings.TrimSpace(result)
	if utf8.RuneCountInString(result) > 1000 {
		return badRequest("执行结果不能超过 1000 个字符")
	}
	ticket, err := s.loadTicketForAction(id)
	if err != nil {
		return err
	}
	if !(actor.IsTicketAdmin || actor.UserId == ticket.ApplicantId) {
		return forbidden("仅申请人或工单管理员可完成工单")
	}
	var fromStatus string
	switch {
	case ticket.Status == TicketStatusExecuting && ticket.NeedExecute == "1":
		fromStatus = TicketStatusExecuting
	case ticket.Status == TicketStatusApproved && ticket.NeedExecute == "0":
		fromStatus = TicketStatusApproved
	default:
		return badRequest("当前工单状态不可完成")
	}
	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status = ? AND round = ? AND current_node_id = ? AND del_flag = ?",
				ticket.ID, fromStatus, ticket.Round, ticket.CurrentNodeId, "0").
			Updates(map[string]any{
				"status":       TicketStatusCompleted,
				"completed_at": now,
				"result":       result,
				"update_by":    actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		return writeRecord(tx, models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        ticket.Round,
			NodeId:       0,
			Action:       ActionComplete,
			FromStatus:   fromStatus,
			ToStatus:     TicketStatusCompleted,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			Comment:      result,
			DedupKey:     DedupKeyTicket(ticket.ID, ticket.Round, ActionComplete),
		})
	})
	if txErr != nil {
		return s.wrapTxError("完成工单", txErr)
	}
	return nil
}

// Close 关闭：approved/completed/rejected → closed；approved 且需执行时仅管理员
func (s *ApprovalService) Close(actor *Actor, id int, comment string) error {
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > 1000 {
		return badRequest("关闭原因不能超过 1000 个字符")
	}
	ticket, err := s.loadTicketForAction(id)
	if err != nil {
		return err
	}
	if !(actor.IsTicketAdmin || actor.UserId == ticket.ApplicantId) {
		return forbidden("仅申请人或工单管理员可关闭工单")
	}
	if ticket.Status != TicketStatusApproved && ticket.Status != TicketStatusCompleted && ticket.Status != TicketStatusRejected {
		return badRequest("当前工单状态不可关闭")
	}
	if ticket.Status == TicketStatusApproved && ticket.NeedExecute == "1" && !actor.IsTicketAdmin {
		return forbidden("需执行的工单在审批通过后仅工单管理员可关闭")
	}
	now := time.Now()
	txErr := models.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.OpsTicket{}).
			Where("id = ? AND status = ? AND round = ? AND current_node_id = ? AND del_flag = ?",
				ticket.ID, ticket.Status, ticket.Round, ticket.CurrentNodeId, "0").
			Updates(map[string]any{
				"status":    TicketStatusClosed,
				"closed_at": now,
				"update_by": actor.UserName,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTicketStateChanged
		}
		return writeRecord(tx, models.OpsTicketRecord{
			TicketId:     ticket.ID,
			Round:        ticket.Round,
			NodeId:       0,
			Action:       ActionClose,
			FromStatus:   ticket.Status,
			ToStatus:     TicketStatusClosed,
			OperatorId:   actor.UserId,
			OperatorName: actor.UserName,
			Comment:      comment,
			DedupKey:     DedupKeyTicket(ticket.ID, ticket.Round, ActionClose),
		})
	})
	if txErr != nil {
		return s.wrapTxError("关闭工单", txErr)
	}
	return nil
}

// ---- 内部辅助 ----

func (s *ApprovalService) loadTicketForAction(id int) (*models.OpsTicket, error) {
	if id <= 0 {
		return nil, badRequest("参数不合法：缺少工单ID")
	}
	var ticket models.OpsTicket
	err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&ticket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, badRequest("工单不存在")
	}
	if err != nil {
		log.Println("查询工单失败：", err)
		return nil, errors.New("查询工单失败")
	}
	return &ticket, nil
}

// loadActiveNode 读取工单当前激活节点；节点缺失或非激活视为状态已变化（409）
func (s *ApprovalService) loadActiveNode(ticket *models.OpsTicket) (*models.OpsTicketApprovalNode, error) {
	if ticket.CurrentNodeId <= 0 {
		return nil, ErrTicketStateChanged
	}
	var node models.OpsTicketApprovalNode
	err := models.DB.Where("id = ? AND ticket_id = ? AND del_flag = ?",
		ticket.CurrentNodeId, ticket.ID, "0").First(&node).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTicketStateChanged
	}
	if err != nil {
		log.Println("查询当前审批节点失败：", err)
		return nil, errors.New("查询当前审批节点失败")
	}
	if node.Status != NodeStatusActive {
		return nil, ErrTicketStateChanged
	}
	return &node, nil
}

// checkNodeApprover 当前激活节点审批人匹配 + 自审限制
func checkNodeApprover(actor *Actor, ticket *models.OpsTicket, node *models.OpsTicketApprovalNode) error {
	if !ActorMatchesApprover(actor, node.ApproverType, node.ApproverIds) {
		return badRequest("你不是当前审批人")
	}
	if actor.UserId == ticket.ApplicantId && ticket.AllowSelfApprove != "1" && !actor.IsTicketAdmin {
		return badRequest("不能审批自己提交的工单")
	}
	return nil
}

func writeRecord(tx *gorm.DB, rec models.OpsTicketRecord) error {
	rec.DelFlag = "0"
	if err := tx.Create(&rec).Error; err != nil {
		if isDuplicateKey(err) {
			return ErrDuplicateAction
		}
		return err
	}
	return nil
}

// wrapTxError 保留业务冲突错误（409），其余包装为可读中文错误
func (s *ApprovalService) wrapTxError(action string, err error) error {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		return err
	}
	if isDuplicateKey(err) {
		return ErrDuplicateAction
	}
	log.Printf("%s失败：%v\n", action, err)
	return errors.New(action + "失败")
}
