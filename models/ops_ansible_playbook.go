package models

import "time"

// OpsAnsiblePlaybook Ansible Playbook 主表。
type OpsAnsiblePlaybook struct {
	Name               string     `gorm:"column:name;type:varchar(64);not null;comment:Playbook名" json:"name"`
	Description        string     `gorm:"column:description;type:varchar(500);comment:说明" json:"description"`
	Enabled            string     `gorm:"column:enabled;type:varchar(1);not null;default:1;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	PublishedVersionId int        `gorm:"column:published_version_id;type:int(11);not null;default:0;comment:当前发布版本ID" json:"publishedVersionId"`
	PublishedAt        *time.Time `gorm:"column:published_at;type:datetime;comment:最近发布时间" json:"publishedAt"`
	PublishedBy        string     `gorm:"column:published_by;type:varchar(32);comment:最近发布人用户名" json:"publishedBy"`
	Base
}

const TableOpsAnsiblePlaybook = "ops_ansible_playbook"

func (OpsAnsiblePlaybook) TableName() string {
	return TableOpsAnsiblePlaybook
}
