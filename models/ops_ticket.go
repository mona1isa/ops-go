package models

import "time"

// OpsTicket 工单主表。
// 业务时间戳单独建列，不依赖 Base.created_at；提交时对类型/流程配置做快照。
type OpsTicket struct {
	TicketNo         string     `gorm:"column:ticket_no;type:varchar(32);not null;uniqueIndex:uk_ticket_no;comment:工单号" json:"ticketNo"`
	TypeId           int        `gorm:"column:type_id;type:int(11);not null;index:idx_ticket_type;comment:类型ID" json:"typeId"`
	TypeName         string     `gorm:"column:type_name;type:varchar(64);not null;comment:类型名快照" json:"typeName"`
	Title            string     `gorm:"column:title;type:varchar(128);not null;comment:标题" json:"title"`
	Content          string     `gorm:"column:content;type:longtext;comment:申请说明/详情" json:"content"`
	Extra            string     `gorm:"column:extra;type:text;comment:扩展字段JSON" json:"extra"`
	Priority         string     `gorm:"column:priority;type:varchar(8);not null;default:normal;comment:优先级（low/normal/high/urgent）" json:"priority"`
	Status           string     `gorm:"column:status;type:varchar(16);not null;default:draft;index:idx_ticket_status;index:idx_ticket_applicant,priority:2;index:idx_ticket_due,priority:1;comment:状态" json:"status"`
	ApplicantId      int        `gorm:"column:applicant_id;type:int(11);not null;index:idx_ticket_applicant,priority:1;comment:申请人用户ID" json:"applicantId"`
	ApplicantName    string     `gorm:"column:applicant_name;type:varchar(32);not null;comment:申请人用户名快照" json:"applicantName"`
	FlowId           int        `gorm:"column:flow_id;type:int(11);not null;default:0;comment:提交时绑定的流程ID" json:"flowId"`
	FlowName         string     `gorm:"column:flow_name;type:varchar(64);comment:流程名快照" json:"flowName"`
	Round            int        `gorm:"column:round;type:int(11);not null;default:0;comment:审批轮次" json:"round"`
	CurrentNodeId    int        `gorm:"column:current_node_id;type:int(11);not null;default:0;comment:当前激活审批节点实例ID" json:"currentNodeId"`
	CurrentNodeSeq   int        `gorm:"column:current_node_seq;type:int(11);not null;default:0;comment:当前节点序号" json:"currentNodeSeq"`
	SubmittedAt      *time.Time `gorm:"column:submitted_at;type:datetime;comment:最近一次提交时间" json:"submittedAt"`
	ApprovedAt       *time.Time `gorm:"column:approved_at;type:datetime;comment:全部审批通过时间" json:"approvedAt"`
	ExecStartedAt    *time.Time `gorm:"column:exec_started_at;type:datetime;comment:开始执行时间" json:"execStartedAt"`
	CompletedAt      *time.Time `gorm:"column:completed_at;type:datetime;index:idx_ticket_completed;comment:完成时间" json:"completedAt"`
	ClosedAt         *time.Time `gorm:"column:closed_at;type:datetime;comment:关闭时间" json:"closedAt"`
	CancelledAt      *time.Time `gorm:"column:cancelled_at;type:datetime;comment:取消时间" json:"cancelledAt"`
	DueAt            *time.Time `gorm:"column:due_at;type:datetime;index:idx_ticket_due,priority:2;comment:SLA截止时间" json:"dueAt"`
	SlaHours         int        `gorm:"column:sla_hours;type:int(11);not null;default:0;comment:提交时的类型SLA快照" json:"slaHours"`
	NeedExecute      string     `gorm:"column:need_execute;type:varchar(1);not null;default:1;comment:提交时的类型need_execute快照" json:"needExecute"`
	AllowSelfApprove string     `gorm:"column:allow_self_approve;type:varchar(1);not null;default:0;comment:提交时的类型allow_self_approve快照" json:"allowSelfApprove"`
	Result           string     `gorm:"column:result;type:varchar(1000);comment:最终结果/执行结果说明" json:"result"`
	BizType          string     `gorm:"column:biz_type;type:varchar(32);comment:关联业务类型（预留）" json:"bizType"`
	BizId            string     `gorm:"column:biz_id;type:varchar(64);comment:关联业务主键（预留）" json:"bizId"`
	Base
}

const TableOpsTicket = "ops_ticket"

func (OpsTicket) TableName() string {
	return TableOpsTicket
}
