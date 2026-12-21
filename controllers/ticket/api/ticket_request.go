package api

// 工单/审批流程模块请求参数。接口全部为静态 POST 路径，ID 通过请求体传递。
// 操作人身份一律从 gin.Context 取，请求体中的任何身份字段都会被忽略。

// TicketTypePageRequest 工单类型分页查询
type TicketTypePageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	Keyword  string `json:"keyword"`
	Enabled  string `json:"enabled"`
}

// TicketTypeRequest 工单类型新增/编辑
type TicketTypeRequest struct {
	Id               int    `json:"id"`
	Code             string `json:"code"`
	Name             string `json:"name" binding:"required"`
	Description      string `json:"description"`
	Icon             string `json:"icon"`
	NeedExecute      string `json:"needExecute"`
	AllowSelfApprove string `json:"allowSelfApprove"`
	Executor         string `json:"executor"`
	ExecConfig       string `json:"execConfig"`
	SlaHours         int    `json:"slaHours"`
	FlowId           int    `json:"flowId"`
	Sort             int    `json:"sort"`
	Enabled          string `json:"enabled"`
	Remark           string `json:"remark"`
}

// TicketTypeToggleRequest 工单类型启停
type TicketTypeToggleRequest struct {
	Id      int    `json:"id" binding:"required"`
	Enabled string `json:"enabled"`
}

// TicketFlowPageRequest 审批流程分页查询
type TicketFlowPageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	Keyword  string `json:"keyword"`
	Enabled  string `json:"enabled"`
}

// TicketFlowNodeRequest 审批流程节点入参（顺序即 seq）
type TicketFlowNodeRequest struct {
	Name         string `json:"name"`
	ApproverType string `json:"approverType"`
	ApproverIds  []int  `json:"approverIds"`
	ApproveMode  string `json:"approveMode"`
}

// TicketFlowRequest 审批流程新增/编辑
type TicketFlowRequest struct {
	Id          int                     `json:"id"`
	Name        string                  `json:"name" binding:"required"`
	Description string                  `json:"description"`
	Enabled     string                  `json:"enabled"`
	Nodes       []TicketFlowNodeRequest `json:"nodes"`
}

// TicketFlowToggleRequest 审批流程启停
type TicketFlowToggleRequest struct {
	Id      int    `json:"id" binding:"required"`
	Enabled string `json:"enabled"`
}

// TicketIdRequest 仅带工单/评论 ID 的通用请求
type TicketIdRequest struct {
	Id int `json:"id" binding:"required"`
}

// TicketMinePageRequest 我的工单分页查询（强制 applicant_id=当前用户）
type TicketMinePageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	Status   string `json:"status"`
	TypeId   int    `json:"typeId"`
	Keyword  string `json:"keyword"`
	Priority string `json:"priority"`
	Overdue  string `json:"overdue"`
}

// TicketTodoPageRequest 待我审批分页查询
type TicketTodoPageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	TypeId   int    `json:"typeId"`
	Keyword  string `json:"keyword"`
	Priority string `json:"priority"`
}

// TicketHandledPageRequest 经手工单分页查询
type TicketHandledPageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	TypeId   int    `json:"typeId"`
	Status   string `json:"status"`
	Keyword  string `json:"keyword"`
}

// TicketAllPageRequest 全部工单分页查询（仅工单管理员）
type TicketAllPageRequest struct {
	PageNum   int    `json:"pageNum"`
	PageSize  int    `json:"pageSize"`
	Status    string `json:"status"`
	TypeId    int    `json:"typeId"`
	Priority  string `json:"priority"`
	Keyword   string `json:"keyword"`
	Applicant string `json:"applicant"`
	Overdue   string `json:"overdue"`
	StartAt   int64  `json:"startAt"`
	EndAt     int64  `json:"endAt"`
}

// TicketAddRequest 新建工单草稿
type TicketAddRequest struct {
	TypeId   int    `json:"typeId" binding:"required"`
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content"`
	Priority string `json:"priority"`
	Extra    string `json:"extra"`
	Remark   string `json:"remark"`
}

// TicketEditRequest 编辑工单草稿
type TicketEditRequest struct {
	Id       int    `json:"id" binding:"required"`
	TypeId   int    `json:"typeId" binding:"required"`
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content"`
	Priority string `json:"priority"`
	Extra    string `json:"extra"`
}

// TicketActionRequest 工单状态动作通用入参：
// approve/reject/withdraw/cancel/close 使用 Comment；complete 使用 Result。
type TicketActionRequest struct {
	Id      int    `json:"id" binding:"required"`
	Comment string `json:"comment"`
	Result  string `json:"result"`
}

// TicketCommentAddRequest 发表评论
type TicketCommentAddRequest struct {
	TicketId int    `json:"ticketId" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

// TicketCommentDeleteRequest 删除评论
type TicketCommentDeleteRequest struct {
	Id int `json:"id" binding:"required"`
}

// TicketStatsRequest 统计查询（overview/trend 共用）；startAt/endAt 为 Unix 秒。
type TicketStatsRequest struct {
	StartAt int64 `json:"startAt"`
	EndAt   int64 `json:"endAt"`
	TypeId  int   `json:"typeId"`
}
