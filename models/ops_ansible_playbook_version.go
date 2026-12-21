package models

// OpsAnsiblePlaybookVersion Playbook 不可变版本（Remark 使用 Base.Remark 作为变更说明）。
type OpsAnsiblePlaybookVersion struct {
	PlaybookId  int    `gorm:"column:playbook_id;type:int(11);not null;uniqueIndex:uk_apv_playbook_version,priority:1;index:idx_apv_playbook;comment:Playbook ID" json:"playbookId"`
	VersionNo   int    `gorm:"column:version_no;type:int(11);not null;uniqueIndex:uk_apv_playbook_version,priority:2;comment:版本号" json:"versionNo"`
	Content     string `gorm:"column:content;type:longtext;not null;comment:YAML内容" json:"content"`
	DefaultVars string `gorm:"column:default_vars;type:text;comment:默认变量JSON对象（非敏感）" json:"defaultVars"`
	Base
}

const TableOpsAnsiblePlaybookVersion = "ops_ansible_playbook_version"

func (OpsAnsiblePlaybookVersion) TableName() string {
	return TableOpsAnsiblePlaybookVersion
}
