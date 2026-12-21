package api

import "time"

// TicketTypeRow 工单类型列表行
type TicketTypeRow struct {
	Id               int       `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	Icon             string    `json:"icon"`
	NeedExecute      string    `json:"needExecute"`
	AllowSelfApprove string    `json:"allowSelfApprove"`
	Executor         string    `json:"executor"`
	ExecConfig       string    `json:"execConfig"`
	SlaHours         int       `json:"slaHours"`
	FlowId           int       `json:"flowId"`
	FlowName         string    `json:"flowName"`
	Sort             int       `json:"sort"`
	Enabled          string    `json:"enabled"`
	Builtin          string    `json:"builtin"`
	Remark           string    `json:"remark"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

// TicketTypeOption 启用中的工单类型下拉项
type TicketTypeOption struct {
	Id               int    `json:"id"`
	Code             string `json:"code"`
	Name             string `json:"name"`
	NeedExecute      string `json:"needExecute"`
	AllowSelfApprove string `json:"allowSelfApprove"`
	SlaHours         int    `json:"slaHours"`
	FlowId           int    `json:"flowId"`
	FlowName         string `json:"flowName"`
}

// TicketFlowNodeRow 流程模板节点行
type TicketFlowNodeRow struct {
	Id            int      `json:"id"`
	Seq           int      `json:"seq"`
	Name          string   `json:"name"`
	ApproverType  string   `json:"approverType"`
	ApproverIds   []int    `json:"approverIds"`
	ApproverNames []string `json:"approverNames"`
	ApproveMode   string   `json:"approveMode"`
}

// TicketFlowRow 审批流程列表行（内联节点）
type TicketFlowRow struct {
	Id          int                 `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Enabled     string              `json:"enabled"`
	Nodes       []TicketFlowNodeRow `json:"nodes"`
	CreatedAt   time.Time           `json:"createdAt"`
	UpdatedAt   time.Time           `json:"updatedAt"`
}

// TicketFlowOption 启用中的流程下拉项
type TicketFlowOption struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

// TicketRow 工单列表行（mine/todo/handled/all 统一）
type TicketRow struct {
	Id               int        `json:"id"`
	TicketNo         string     `json:"ticketNo"`
	TypeId           int        `json:"typeId"`
	TypeName         string     `json:"typeName"`
	Title            string     `json:"title"`
	Priority         string     `json:"priority"`
	Status           string     `json:"status"`
	ApplicantId      int        `json:"applicantId"`
	ApplicantName    string     `json:"applicantName"`
	CurrentNodeId    int        `json:"currentNodeId"`
	CurrentNodeSeq   int        `json:"currentNodeSeq"`
	CurrentNodeName  string     `json:"currentNodeName"`
	Round            int        `json:"round"`
	FlowName         string     `json:"flowName"`
	NeedExecute      string     `json:"needExecute"`
	AllowSelfApprove string     `json:"allowSelfApprove"`
	SlaHours         int        `json:"slaHours"`
	SubmittedAt      *time.Time `json:"submittedAt"`
	ApprovedAt       *time.Time `json:"approvedAt"`
	ExecStartedAt    *time.Time `json:"execStartedAt"`
	CompletedAt      *time.Time `json:"completedAt"`
	DueAt            *time.Time `json:"dueAt"`
	Overdue          bool       `json:"overdue"`
	OverdueCompleted bool       `json:"overdueCompleted"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

// TicketNodeInfo 审批节点实例信息（详情 currentNode 与 nodes 共用）
type TicketNodeInfo struct {
	Id            int        `json:"id"`
	Round         int        `json:"round"`
	Seq           int        `json:"seq"`
	Name          string     `json:"name"`
	Status        string     `json:"status"`
	ApproveMode   string     `json:"approveMode"`
	ApproverType  string     `json:"approverType"`
	ApproverIds   []int      `json:"approverIds"`
	ApproverNames []string   `json:"approverNames"`
	ApproverId    int        `json:"approverId"`
	ApproverName  string     `json:"approverName"`
	Comment       string     `json:"comment"`
	ActedAt       *time.Time `json:"actedAt"`
}

// TimelineItem 时间线条目：record（流转记录）或 comment（评论）由 Kind 区分
type TimelineItem struct {
	Kind         string    `json:"kind"`
	Id           int       `json:"id,omitempty"`
	Action       string    `json:"action,omitempty"`
	FromStatus   string    `json:"fromStatus,omitempty"`
	ToStatus     string    `json:"toStatus,omitempty"`
	NodeName     string    `json:"nodeName,omitempty"`
	OperatorId   int       `json:"operatorId,omitempty"`
	OperatorName string    `json:"operatorName,omitempty"`
	Comment      string    `json:"comment"`
	UserId       int       `json:"userId,omitempty"`
	UserName     string    `json:"userName,omitempty"`
	Content      string    `json:"content,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
}

// TicketActions 当前用户对工单可执行的动作（服务端计算，前端按钮显示唯一依据）
type TicketActions struct {
	CanEdit          bool `json:"canEdit"`
	CanDelete        bool `json:"canDelete"`
	CanSubmit        bool `json:"canSubmit"`
	CanWithdraw      bool `json:"canWithdraw"`
	CanCancel        bool `json:"canCancel"`
	CanApprove       bool `json:"canApprove"`
	CanReject        bool `json:"canReject"`
	CanStartExecute  bool `json:"canStartExecute"`
	CanComplete      bool `json:"canComplete"`
	CanClose         bool `json:"canClose"`
	CanComment       bool `json:"canComment"`
	CanDeleteComment bool `json:"canDeleteComment"`
}

// TicketDetailResponse 工单详情：TicketRow 基础字段 + 正文/节点/时间线/可执行动作
type TicketDetailResponse struct {
	TicketRow
	Content           string           `json:"content"`
	Extra             string           `json:"extra"`
	Remark            string           `json:"remark"`
	Result            string           `json:"result"`
	BizType           string           `json:"bizType"`
	BizId             string           `json:"bizId"`
	ClosedAt          *time.Time       `json:"closedAt"`
	CancelledAt       *time.Time       `json:"cancelledAt"`
	CurrentNode       *TicketNodeInfo  `json:"currentNode"`
	Nodes             []TicketNodeInfo `json:"nodes"`
	Timeline          []TimelineItem   `json:"timeline"`
	TimelineTruncated bool             `json:"timelineTruncated"`
	Actions           TicketActions    `json:"actions"`
}

// StatusCount 按状态计数
type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// TypeStat 按类型统计
type TypeStat struct {
	TypeId          int     `json:"typeId"`
	TypeName        string  `json:"typeName"`
	Count           int64   `json:"count"`
	OverdueCount    int64   `json:"overdueCount"`
	AvgApproveHours float64 `json:"avgApproveHours"`
	AvgHandleHours  float64 `json:"avgHandleHours"`
}

// TicketStatsOverview 工单统计概览
type TicketStatsOverview struct {
	Total                 int64         `json:"total"`
	OpenCount             int64         `json:"openCount"`
	CompletedCount        int64         `json:"completedCount"`
	RejectedCount         int64         `json:"rejectedCount"`
	CancelledCount        int64         `json:"cancelledCount"`
	ClosedCount           int64         `json:"closedCount"`
	OverdueOpenCount      int64         `json:"overdueOpenCount"`
	OverdueCompletedCount int64         `json:"overdueCompletedCount"`
	AvgApproveHours       float64       `json:"avgApproveHours"`
	AvgHandleHours        float64       `json:"avgHandleHours"`
	ByStatus              []StatusCount `json:"byStatus"`
	ByType                []TypeStat    `json:"byType"`
}

// TicketStatsTrend 按天趋势（days 为窗口内连续日期，缺失日期计数补 0）
type TicketStatsTrend struct {
	Days      []string `json:"days"`
	Created   []int64  `json:"created"`
	Completed []int64  `json:"completed"`
}
