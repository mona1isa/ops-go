package models

// OpsConfigTemplateChange 模板发布/回滚变更记录（Remark 使用 Base.Remark）。
type OpsConfigTemplateChange struct {
	TemplateId    int    `gorm:"column:template_id;type:int(11);not null;comment:模板ID" json:"templateId"`
	Action        string `gorm:"column:action;type:varchar(16);not null;comment:publish 发布 / rollback 回滚" json:"action"`
	FromVersionId int    `gorm:"column:from_version_id;type:int(11);not null;default:0;comment:原发布版本ID" json:"fromVersionId"`
	FromVersionNo int    `gorm:"column:from_version_no;type:int(11);not null;default:0;comment:原发布版本号" json:"fromVersionNo"`
	ToVersionId   int    `gorm:"column:to_version_id;type:int(11);not null;comment:新发布版本ID" json:"toVersionId"`
	ToVersionNo   int    `gorm:"column:to_version_no;type:int(11);not null;comment:新发布版本号" json:"toVersionNo"`
	OperatorId    int    `gorm:"column:operator_id;type:int(11);not null;comment:操作人ID" json:"operatorId"`
	OperatorName  string `gorm:"column:operator_name;type:varchar(32);not null;comment:操作人用户名" json:"operatorName"`
	Base
}

const TableOpsConfigTemplateChange = "ops_config_template_change"

func (OpsConfigTemplateChange) TableName() string {
	return TableOpsConfigTemplateChange
}
