package models

// OpsTicketType 工单类型：内置 4 类（权限申请/资源申请/故障处理/变更申请）+ 自定义类型。
// 标志列（enabled/builtin/need_execute/allow_self_approve）一律 varchar(1)，Go 侧传 '0'/'1' 字符串。
type OpsTicketType struct {
	Code             string `gorm:"column:code;type:varchar(32);not null;uniqueIndex:uk_ticket_type_code;comment:类型编码" json:"code"`
	Name             string `gorm:"column:name;type:varchar(64);not null;comment:显示名" json:"name"`
	Description      string `gorm:"column:description;type:varchar(500);comment:说明" json:"description"`
	Icon             string `gorm:"column:icon;type:varchar(64);comment:展示图标" json:"icon"`
	NeedExecute      string `gorm:"column:need_execute;type:varchar(1);not null;default:1;comment:审批通过后需执行（1 是 0 否）" json:"needExecute"`
	AllowSelfApprove string `gorm:"column:allow_self_approve;type:varchar(1);not null;default:0;comment:允许申请人自审（1 是 0 否）" json:"allowSelfApprove"`
	Executor         string `gorm:"column:executor;type:varchar(32);not null;default:none;comment:执行器标识（预留）" json:"executor"`
	ExecConfig       string `gorm:"column:exec_config;type:text;comment:执行器参数JSON（预留，仅保存）" json:"execConfig"`
	SlaHours         int    `gorm:"column:sla_hours;type:int(11);not null;default:0;comment:SLA时限（小时，0不限）" json:"slaHours"`
	FlowId           int    `gorm:"column:flow_id;type:int(11);not null;default:0;comment:绑定审批流程ID" json:"flowId"`
	Sort             int    `gorm:"column:sort;type:int(11);not null;default:1;index:idx_ticket_type_enabled,priority:2;comment:排序（升序）" json:"sort"`
	Enabled          string `gorm:"column:enabled;type:varchar(1);not null;default:1;index:idx_ticket_type_enabled,priority:1;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	Builtin          string `gorm:"column:builtin;type:varchar(1);not null;default:0;comment:内置类型（1 是 0 否）" json:"builtin"`
	Base
}

const TableOpsTicketType = "ops_ticket_type"

func (OpsTicketType) TableName() string {
	return TableOpsTicketType
}
