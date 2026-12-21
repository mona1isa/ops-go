package models

// OpsTicketRecord 流转/审批记录（时间线来源、幂等键去重）。
type OpsTicketRecord struct {
	TicketId     int    `gorm:"column:ticket_id;type:int(11);not null;comment:工单ID" json:"ticketId"`
	Round        int    `gorm:"column:round;type:int(11);not null;default:0;comment:审批轮次" json:"round"`
	NodeId       int    `gorm:"column:node_id;type:int(11);not null;default:0;comment:审批节点实例ID（工单级动作为0）" json:"nodeId"`
	NodeName     string `gorm:"column:node_name;type:varchar(64);comment:节点名快照" json:"nodeName"`
	Action       string `gorm:"column:action;type:varchar(24);not null;index:idx_record_operator,priority:2;comment:动作" json:"action"`
	FromStatus   string `gorm:"column:from_status;type:varchar(16);comment:动作前工单状态" json:"fromStatus"`
	ToStatus     string `gorm:"column:to_status;type:varchar(16);comment:动作后工单状态" json:"toStatus"`
	OperatorId   int    `gorm:"column:operator_id;type:int(11);not null;index:idx_record_operator,priority:1;comment:操作人ID" json:"operatorId"`
	OperatorName string `gorm:"column:operator_name;type:varchar(32);not null;comment:操作人用户名" json:"operatorName"`
	Comment      string `gorm:"column:comment;type:varchar(1000);comment:意见/原因" json:"comment"`
	DedupKey     string `gorm:"column:dedup_key;type:varchar(64);not null;uniqueIndex:uk_record_dedup;comment:幂等键" json:"dedupKey"`
	Base
}

const TableOpsTicketRecord = "ops_ticket_record"

func (OpsTicketRecord) TableName() string {
	return TableOpsTicketRecord
}
