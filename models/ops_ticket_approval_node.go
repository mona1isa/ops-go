package models

import "time"

// OpsTicketApprovalNode 工单审批节点实例：提交时从流程模板快照生成，后续修改流程不影响在途工单。
type OpsTicketApprovalNode struct {
	TicketId     int        `gorm:"column:ticket_id;type:int(11);not null;uniqueIndex:uk_node_ticket_round_seq,priority:1;index:idx_node_ticket_status,priority:1;comment:工单ID" json:"ticketId"`
	Round        int        `gorm:"column:round;type:int(11);not null;uniqueIndex:uk_node_ticket_round_seq,priority:2;comment:所属审批轮次" json:"round"`
	Seq          int        `gorm:"column:seq;type:int(11);not null;uniqueIndex:uk_node_ticket_round_seq,priority:3;comment:本轮顺序" json:"seq"`
	Name         string     `gorm:"column:name;type:varchar(64);not null;comment:节点名快照" json:"name"`
	ApproveMode  string     `gorm:"column:approve_mode;type:varchar(8);not null;default:any;comment:审批模式快照（any）" json:"approveMode"`
	ApproverType string     `gorm:"column:approver_type;type:varchar(8);not null;comment:审批人类型快照（user/role）" json:"approverType"`
	ApproverIds  string     `gorm:"column:approver_ids;type:varchar(1000);not null;comment:审批人ID串快照" json:"approverIds"`
	Status       string     `gorm:"column:status;type:varchar(16);not null;default:waiting;index:idx_node_ticket_status,priority:2;index:idx_node_status;comment:节点状态" json:"status"`
	ApproverId   int        `gorm:"column:approver_id;type:int(11);not null;default:0;comment:实际处理人ID" json:"approverId"`
	ApproverName string     `gorm:"column:approver_name;type:varchar(32);comment:实际处理人用户名" json:"approverName"`
	Comment      string     `gorm:"column:comment;type:varchar(1000);comment:审批意见" json:"comment"`
	ActedAt      *time.Time `gorm:"column:acted_at;type:datetime;comment:处理时间" json:"actedAt"`
	Base
}

const TableOpsTicketApprovalNode = "ops_ticket_approval_node"

func (OpsTicketApprovalNode) TableName() string {
	return TableOpsTicketApprovalNode
}
