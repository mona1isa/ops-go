package ticket

import (
	"sort"
	"strconv"
	"strings"
	"time"

	api "github.com/zhany/ops-go/controllers/ticket/api"
	"github.com/zhany/ops-go/models"
)

// 工单状态
const (
	TicketStatusDraft     = "draft"     // 草稿
	TicketStatusPending   = "pending"   // 待审批（尚未有任何审批节点通过）
	TicketStatusApproving = "approving" // 审批中（已有节点通过，等待后续节点）
	TicketStatusApproved  = "approved"  // 已通过（全部节点通过）
	TicketStatusRejected  = "rejected"  // 已驳回
	TicketStatusExecuting = "executing" // 执行中
	TicketStatusCompleted = "completed" // 已完成
	TicketStatusClosed    = "closed"    // 已关闭（归档终态）
	TicketStatusCancelled = "cancelled" // 已取消（终态）
)

// 审批节点实例状态
const (
	NodeStatusWaiting   = "waiting"
	NodeStatusActive    = "active"
	NodeStatusApproved  = "approved"
	NodeStatusRejected  = "rejected"
	NodeStatusCancelled = "cancelled"
)

// 流转动作
const (
	ActionSubmit       = "submit"
	ActionApprove      = "approve"
	ActionReject       = "reject"
	ActionWithdraw     = "withdraw"
	ActionCancel       = "cancel"
	ActionStartExecute = "start_execute"
	ActionComplete     = "complete"
	ActionClose        = "close"
)

// 优先级
const (
	TicketPriorityLow    = "low"
	TicketPriorityNormal = "normal"
	TicketPriorityHigh   = "high"
	TicketPriorityUrgent = "urgent"
)

// 审批人类型 / 审批模式
const (
	ApproverTypeUser = "user"
	ApproverTypeRole = "role"
	ApproveModeAny   = "any"
	ApproveModeAll   = "all"
)

// 执行器（扩展预留）
const (
	ExecutorNone         = "none"
	ExecutorInstanceAuth = "instance_auth"
	ExecutorTask         = "task"
	ExecutorSQL          = "sql"
	ExecutorCertDeploy   = "cert_deploy"
)

// PermTicketAllList 工单管理员数据范围权限点（双职责：页面权限 + 服务层管理员判定）
const PermTicketAllList = "ticket:all:list"

// PermTicketExecute 开始执行按钮权限点（开始执行动作只认该权限点）
const PermTicketExecute = "ticket:execute"

// PermTicketComplete 完成按钮权限点（完成动作只认该权限点）
const PermTicketComplete = "ticket:complete"

// MaxSlaHours 工单类型 SLA 上限（8760 小时 = 1 年，与前端输入上限一致）
const MaxSlaHours = 8760

// TimelineLimit 详情时间线最多返回条数（取最新 N 条）
const TimelineLimit = 500

// AllTicketStatuses 固定 9 个状态，统计按状态补零时保持图例顺序稳定
var AllTicketStatuses = []string{
	TicketStatusDraft, TicketStatusPending, TicketStatusApproving, TicketStatusApproved,
	TicketStatusRejected, TicketStatusExecuting, TicketStatusCompleted,
	TicketStatusClosed, TicketStatusCancelled,
}

// ticketOpenStatuses 开放中的状态（可超时统计、可走审批/执行动作）
var ticketOpenStatuses = []string{
	TicketStatusPending, TicketStatusApproving, TicketStatusApproved, TicketStatusExecuting,
}

// OpenStatuses 返回开放状态列表副本
func OpenStatuses() []string {
	out := make([]string, len(ticketOpenStatuses))
	copy(out, ticketOpenStatuses)
	return out
}

// ValidTicketStatus 是否合法工单状态
func ValidTicketStatus(status string) bool {
	for _, s := range AllTicketStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// IsOpenStatus 是否开放中状态
func IsOpenStatus(status string) bool {
	for _, s := range ticketOpenStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// IsPriority 是否合法优先级
func IsPriority(priority string) bool {
	switch priority {
	case TicketPriorityLow, TicketPriorityNormal, TicketPriorityHigh, TicketPriorityUrgent:
		return true
	}
	return false
}

// IsExecutor 是否合法执行器
func IsExecutor(executor string) bool {
	switch executor {
	case ExecutorNone, ExecutorInstanceAuth, ExecutorTask, ExecutorSQL, ExecutorCertDeploy:
		return true
	}
	return false
}

// IsApproverType 是否合法审批人类型
func IsApproverType(t string) bool {
	return t == ApproverTypeUser || t == ApproverTypeRole
}

// IsEnabledFlag 是否合法 '0'/'1' 标志
func IsEnabledFlag(v string) bool {
	return v == "0" || v == "1"
}

// NormalizePage 与 controllers/database 的 normalizePage 保持一致
func NormalizePage(pageNum, pageSize int) (int, int) {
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

// ---- 审批人 ID 串 ----

// CanonicalIDs 把 ID 数组规范化为 ",1,5,9,"（过滤非正数、去重、升序）；空输入返回 "".
func CanonicalIDs(ids []int) string {
	seen := make(map[int]struct{}, len(ids))
	clean := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		clean = append(clean, id)
	}
	if len(clean) == 0 {
		return ""
	}
	sort.Ints(clean)
	parts := make([]string, 0, len(clean))
	for _, id := range clean {
		parts = append(parts, strconv.Itoa(id))
	}
	return "," + strings.Join(parts, ",") + ","
}

// ParseIDs 解析规范化 ID 串为数组（去重、保持出现顺序、忽略非法片段）
func ParseIDs(canonical string) []int {
	if canonical == "" {
		return []int{}
	}
	seen := make(map[int]struct{})
	out := make([]int, 0)
	for _, part := range strings.Split(canonical, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// ContainsID 判断规范化 ID 串是否包含指定 ID（边界安全：5 不匹配 15/51）
func ContainsID(canonical string, id int) bool {
	if id <= 0 || canonical == "" {
		return false
	}
	return strings.Contains(canonical, ","+strconv.Itoa(id)+",")
}

// ActorMatchesApprover 身份匹配（不含自审限制）：user 匹配用户 ID，role 匹配启用角色交集。
func ActorMatchesApprover(actor *Actor, approverType, approverIds string) bool {
	if actor == nil || approverIds == "" {
		return false
	}
	switch approverType {
	case ApproverTypeUser:
		return ContainsID(approverIds, actor.UserId)
	case ApproverTypeRole:
		for _, roleId := range actor.RoleIds {
			if ContainsID(approverIds, roleId) {
				return true
			}
		}
		return false
	}
	return false
}

// ActorMatchesNode 节点匹配（含自审限制）：申请人且不允许自审且非工单管理员时不匹配。
func ActorMatchesNode(actor *Actor, approverType, approverIds string, applicantId int, allowSelfApprove string) bool {
	if !ActorMatchesApprover(actor, approverType, approverIds) {
		return false
	}
	if actor.UserId == applicantId && allowSelfApprove != "1" && !actor.IsTicketAdmin {
		return false
	}
	return true
}

// ---- 幂等键 ----

// DedupKeyNode 节点级动作幂等键（approve / reject）
func DedupKeyNode(ticketId, round, nodeId int, action string) string {
	return "t:" + strconv.Itoa(ticketId) + ":r:" + strconv.Itoa(round) + ":n:" + strconv.Itoa(nodeId) + ":" + action
}

// DedupKeyTicket 工单级动作幂等键（submit / withdraw / cancel / start_execute / complete / close）
func DedupKeyTicket(ticketId, round int, action string) string {
	return "t:" + strconv.Itoa(ticketId) + ":r:" + strconv.Itoa(round) + ":" + action
}

// ---- SLA / 超时 ----

// IsOverdueOpen 当前状态为开放状态且已超过 due_at
func IsOverdueOpen(status string, dueAt *time.Time, now time.Time) bool {
	return IsOpenStatus(status) && dueAt != nil && now.After(*dueAt)
}

// IsOverdueCompleted 已完成且完成时间晚于 due_at
func IsOverdueCompleted(completedAt, dueAt *time.Time) bool {
	return completedAt != nil && dueAt != nil && completedAt.After(*dueAt)
}

// IsOverdue 超时（开放中已超时 或 超时完成）
func IsOverdue(ticket *models.OpsTicket, now time.Time) bool {
	return IsOverdueOpen(ticket.Status, ticket.DueAt, now) ||
		IsOverdueCompleted(ticket.CompletedAt, ticket.DueAt)
}

// ---- 状态机纯函数 ----

func isApplicant(actor *Actor, ticket *models.OpsTicket) bool {
	return actor != nil && ticket != nil && actor.UserId == ticket.ApplicantId
}

func isApplicantOrAdmin(actor *Actor, ticket *models.OpsTicket) bool {
	return actor != nil && ticket != nil && (actor.IsTicketAdmin || actor.UserId == ticket.ApplicantId)
}

// CanEdit 仅申请人可编辑草稿（管理员也不可改内容）
func CanEdit(actor *Actor, ticket *models.OpsTicket) bool {
	return ticket != nil && ticket.Status == TicketStatusDraft && isApplicant(actor, ticket)
}

// CanDelete 草稿可由申请人或管理员删除
func CanDelete(actor *Actor, ticket *models.OpsTicket) bool {
	return ticket != nil && ticket.Status == TicketStatusDraft && isApplicantOrAdmin(actor, ticket)
}

// CanSubmit 仅申请人可提交草稿
func CanSubmit(actor *Actor, ticket *models.OpsTicket) bool {
	return ticket != nil && ticket.Status == TicketStatusDraft && isApplicant(actor, ticket)
}

// CanWithdraw 仅申请人可在待审批/审批中撤回
func CanWithdraw(actor *Actor, ticket *models.OpsTicket) bool {
	if ticket == nil || !isApplicant(actor, ticket) {
		return false
	}
	return ticket.Status == TicketStatusPending || ticket.Status == TicketStatusApproving
}

// CanCancel 申请人或管理员可取消（执行中仅管理员）
func CanCancel(actor *Actor, ticket *models.OpsTicket) bool {
	if ticket == nil || actor == nil {
		return false
	}
	if ticket.Status == TicketStatusExecuting {
		return actor.IsTicketAdmin
	}
	if ticket.Status != TicketStatusPending && ticket.Status != TicketStatusApproving && ticket.Status != TicketStatusApproved {
		return false
	}
	return isApplicantOrAdmin(actor, ticket)
}

// CanStartExecute 已通过且快照需执行，申请人或管理员且具备 ticket:execute 权限
func CanStartExecute(actor *Actor, ticket *models.OpsTicket) bool {
	if ticket == nil || actor == nil {
		return false
	}
	return ticket.Status == TicketStatusApproved && ticket.NeedExecute == "1" &&
		isApplicantOrAdmin(actor, ticket) && actor.HasPerm(PermTicketExecute)
}

// CanComplete 执行中（需执行）或已通过（无需执行），申请人或管理员且具备 ticket:complete 权限
func CanComplete(actor *Actor, ticket *models.OpsTicket) bool {
	if ticket == nil || actor == nil {
		return false
	}
	if !isApplicantOrAdmin(actor, ticket) || !actor.HasPerm(PermTicketComplete) {
		return false
	}
	if ticket.Status == TicketStatusExecuting && ticket.NeedExecute == "1" {
		return true
	}
	return ticket.Status == TicketStatusApproved && ticket.NeedExecute == "0"
}

// CanClose 已通过/已完成/已驳回可关闭；已通过且需执行时仅管理员
func CanClose(actor *Actor, ticket *models.OpsTicket) bool {
	if ticket == nil || actor == nil {
		return false
	}
	if ticket.Status != TicketStatusApproved && ticket.Status != TicketStatusCompleted && ticket.Status != TicketStatusRejected {
		return false
	}
	if !isApplicantOrAdmin(actor, ticket) {
		return false
	}
	if ticket.Status == TicketStatusApproved && ticket.NeedExecute == "1" && !actor.IsTicketAdmin {
		return false
	}
	return true
}

// CanApprove 当前激活节点匹配审批人且满足自审规则
func CanApprove(actor *Actor, ticket *models.OpsTicket, currentNode *models.OpsTicketApprovalNode) bool {
	if ticket == nil || currentNode == nil || actor == nil {
		return false
	}
	if ticket.Status != TicketStatusPending && ticket.Status != TicketStatusApproving {
		return false
	}
	if currentNode.Status != NodeStatusActive || currentNode.ID != ticket.CurrentNodeId {
		return false
	}
	return ActorMatchesNode(actor, currentNode.ApproverType, currentNode.ApproverIds, ticket.ApplicantId, ticket.AllowSelfApprove)
}

// CanReject 与同意权限一致
func CanReject(actor *Actor, ticket *models.OpsTicket, currentNode *models.OpsTicketApprovalNode) bool {
	return CanApprove(actor, ticket, currentNode)
}

// CanViewTicket 数据范围：管理员；申请人；任一节点（历史+当前）的匹配审批人；经手人（approve/reject）
func CanViewTicket(actor *Actor, ticket *models.OpsTicket, nodes []models.OpsTicketApprovalNode, handled bool) bool {
	if actor == nil || ticket == nil {
		return false
	}
	if actor.IsTicketAdmin || actor.UserId == ticket.ApplicantId {
		return true
	}
	if handled {
		return true
	}
	for i := range nodes {
		node := &nodes[i]
		if node.DelFlag != "" && node.DelFlag != "0" {
			continue
		}
		if ActorMatchesNode(actor, node.ApproverType, node.ApproverIds, ticket.ApplicantId, ticket.AllowSelfApprove) {
			return true
		}
	}
	return false
}

// ComputeActions 汇总当前 Actor 对工单的可执行动作（详情 actions 字段）
func ComputeActions(actor *Actor, ticket *models.OpsTicket, currentNode *models.OpsTicketApprovalNode, canView bool) api.TicketActions {
	return api.TicketActions{
		CanEdit:          CanEdit(actor, ticket),
		CanDelete:        CanDelete(actor, ticket),
		CanSubmit:        CanSubmit(actor, ticket),
		CanWithdraw:      CanWithdraw(actor, ticket),
		CanCancel:        CanCancel(actor, ticket),
		CanApprove:       CanApprove(actor, ticket, currentNode),
		CanReject:        CanReject(actor, ticket, currentNode),
		CanStartExecute:  CanStartExecute(actor, ticket),
		CanComplete:      CanComplete(actor, ticket),
		CanClose:         CanClose(actor, ticket),
		CanComment:       canView,
		CanDeleteComment: actor != nil && actor.IsTicketAdmin,
	}
}

// MergeTimeline 合并流转记录与评论，按时间升序；超过 limit 时保留最新 limit 条并返回 truncated=true。
func MergeTimeline(records []models.OpsTicketRecord, comments []models.OpsTicketComment, limit int) ([]api.TimelineItem, bool) {
	items := make([]api.TimelineItem, 0, len(records)+len(comments))
	for i := range records {
		r := &records[i]
		items = append(items, api.TimelineItem{
			Kind:         "record",
			Action:       r.Action,
			FromStatus:   r.FromStatus,
			ToStatus:     r.ToStatus,
			NodeName:     r.NodeName,
			OperatorId:   r.OperatorId,
			OperatorName: r.OperatorName,
			Comment:      r.Comment,
			CreatedAt:    r.CreatedAt,
		})
	}
	for i := range comments {
		c := &comments[i]
		items = append(items, api.TimelineItem{
			Kind:      "comment",
			Id:        c.ID,
			UserId:    c.UserId,
			UserName:  c.UserName,
			Content:   c.Content,
			CreatedAt: c.CreatedAt,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			// 同一时刻记录排在评论之前，保持稳定语义
			return timelineKindOrder(items[i].Kind) < timelineKindOrder(items[j].Kind)
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	if limit <= 0 {
		limit = TimelineLimit
	}
	truncated := false
	if len(items) > limit {
		items = items[len(items)-limit:]
		truncated = true
	}
	return items, truncated
}

func timelineKindOrder(kind string) int {
	if kind == "record" {
		return 0
	}
	return 1
}
