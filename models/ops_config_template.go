package models

import "time"

// OpsConfigTemplate 配置模板主表。
type OpsConfigTemplate struct {
	Name               string     `gorm:"column:name;type:varchar(64);not null;comment:模板名" json:"name"`
	Category           string     `gorm:"column:category;type:varchar(32);not null;comment:分类" json:"category"`
	Description        string     `gorm:"column:description;type:varchar(500);comment:说明" json:"description"`
	Enabled            string     `gorm:"column:enabled;type:varchar(1);not null;default:1;index:idx_config_template_enabled;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	PublishedVersionId int        `gorm:"column:published_version_id;type:int(11);not null;default:0;comment:当前发布版本ID" json:"publishedVersionId"`
	PublishedAt        *time.Time `gorm:"column:published_at;type:datetime;comment:最近发布时间" json:"publishedAt"`
	PublishedBy        string     `gorm:"column:published_by;type:varchar(32);comment:最近发布人用户名" json:"publishedBy"`
	Base
}

const TableOpsConfigTemplate = "ops_config_template"

func (OpsConfigTemplate) TableName() string {
	return TableOpsConfigTemplate
}
