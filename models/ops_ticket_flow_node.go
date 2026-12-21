package models

// OpsTicketFlowNode 审批流程节点模板（串行）。
// approver_ids 保存规范化 ID 串 ",1,5,"，用 LIKE '%,5,%' 匹配，双库通用。
type OpsTicketFlowNode struct {
	FlowId       int    `gorm:"column:flow_id;type:int(11);not null;uniqueIndex:uk_flow_node_seq,priority:1;index:idx_flow_node_flow;comment:所属流程ID" json:"flowId"`
	Seq          int    `gorm:"column:seq;type:int(11);not null;uniqueIndex:uk_flow_node_seq,priority:2;comment:串行顺序（1..n）" json:"seq"`
	Name         string `gorm:"column:name;type:varchar(64);not null;comment:节点名称" json:"name"`
	ApproverType string `gorm:"column:approver_type;type:varchar(8);not null;comment:审批人类型（user/role）" json:"approverType"`
	ApproverIds  string `gorm:"column:approver_ids;type:varchar(1000);not null;comment:规范化审批人ID串（,1,5,）" json:"approverIds"`
	ApproveMode  string `gorm:"column:approve_mode;type:varchar(8);not null;default:any;comment:审批模式（any 或签）" json:"approveMode"`
	Base
}

const TableOpsTicketFlowNode = "ops_ticket_flow_node"

func (OpsTicketFlowNode) TableName() string {
	return TableOpsTicketFlowNode
}
