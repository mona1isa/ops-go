package models

// OpsTicketFlow 审批流程模板。
type OpsTicketFlow struct {
	Name        string `gorm:"column:name;type:varchar(64);not null;comment:流程名称" json:"name"`
	Description string `gorm:"column:description;type:varchar(500);comment:说明" json:"description"`
	Enabled     string `gorm:"column:enabled;type:varchar(1);not null;default:1;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	Base
}

const TableOpsTicketFlow = "ops_ticket_flow"

func (OpsTicketFlow) TableName() string {
	return TableOpsTicketFlow
}
