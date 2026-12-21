package models

// OpsConfigTemplateVersion 模板不可变版本（Remark 使用 Base.Remark 作为变更说明）。
type OpsConfigTemplateVersion struct {
	TemplateId   int    `gorm:"column:template_id;type:int(11);not null;uniqueIndex:uk_ctv_template_version,priority:1;index:idx_ctv_template;comment:模板ID" json:"templateId"`
	VersionNo    int    `gorm:"column:version_no;type:int(11);not null;uniqueIndex:uk_ctv_template_version,priority:2;comment:版本号" json:"versionNo"`
	Content      string `gorm:"column:content;type:longtext;not null;comment:模板内容" json:"content"`
	VariableDefs string `gorm:"column:variable_defs;type:text;comment:变量定义JSON" json:"variableDefs"`
	Base
}

const TableOpsConfigTemplateVersion = "ops_config_template_version"

func (OpsConfigTemplateVersion) TableName() string {
	return TableOpsConfigTemplateVersion
}
