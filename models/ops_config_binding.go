package models

// OpsConfigBinding 配置项：模板 + 目标 + 远端路径/权限/校验命令的长期绑定。
type OpsConfigBinding struct {
	Name          string `gorm:"column:name;type:varchar(64);not null;comment:配置项名" json:"name"`
	TemplateId    int    `gorm:"column:template_id;type:int(11);not null;index:idx_config_binding_template;comment:模板ID" json:"templateId"`
	VarSetId      int    `gorm:"column:var_set_id;type:int(11);not null;default:0;comment:变量集ID（0 不使用）" json:"varSetId"`
	TargetType    string `gorm:"column:target_type;type:varchar(8);not null;default:'host';comment:目标类型 host/group" json:"targetType"`
	TargetIds     string `gorm:"column:target_ids;type:varchar(1000);not null;comment:规范化目标ID串（,1,5,）" json:"targetIds"`
	RemotePath    string `gorm:"column:remote_path;type:varchar(512);not null;comment:远端文件绝对路径" json:"remotePath"`
	FileMode      string `gorm:"column:file_mode;type:varchar(8);not null;default:'0644';comment:文件权限" json:"fileMode"`
	FileOwner     string `gorm:"column:file_owner;type:varchar(32);not null;comment:属主（空=不改）" json:"fileOwner"`
	FileGroup     string `gorm:"column:file_group;type:varchar(32);not null;comment:属组（空=不改）" json:"fileGroup"`
	UseSudo       string `gorm:"column:use_sudo;type:varchar(1);not null;default:0;comment:使用 sudo -n（1 是 0 否）" json:"useSudo"`
	BackupEnabled string `gorm:"column:backup_enabled;type:varchar(1);not null;default:1;comment:替换前备份（1 是 0 否）" json:"backupEnabled"`
	BackupKeep    int    `gorm:"column:backup_keep;type:int(11);not null;default:5;comment:备份保留份数" json:"backupKeep"`
	ValidateCmd   string `gorm:"column:validate_cmd;type:varchar(512);not null;comment:校验命令（白名单）" json:"validateCmd"`
	ReloadCmd     string `gorm:"column:reload_cmd;type:varchar(512);not null;comment:重载命令（白名单）" json:"reloadCmd"`
	Timeout       int    `gorm:"column:timeout;type:int(11);not null;default:120;comment:单主机超时秒" json:"timeout"`
	Description   string `gorm:"column:description;type:varchar(500);comment:说明" json:"description"`
	Enabled       string `gorm:"column:enabled;type:varchar(1);not null;default:1;index:idx_config_binding_enabled;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	Base
}

const TableOpsConfigBinding = "ops_config_binding"

func (OpsConfigBinding) TableName() string {
	return TableOpsConfigBinding
}
