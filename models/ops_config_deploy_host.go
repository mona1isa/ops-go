package models

import "time"

// OpsConfigDeployHost 每主机下发/回滚结果与快照（渲染内容、变量快照均为掩码后）。
type OpsConfigDeployHost struct {
	TaskId          int        `gorm:"column:task_id;type:int(11);not null;uniqueIndex:uk_dh_task_instance,priority:1;index:idx_dh_task;comment:任务ID" json:"taskId"`
	InstanceId      int        `gorm:"column:instance_id;type:int(11);not null;uniqueIndex:uk_dh_task_instance,priority:2;comment:主机ID" json:"instanceId"`
	InstanceName    string     `gorm:"column:instance_name;type:varchar(64);not null;comment:主机名快照" json:"instanceName"`
	InstanceIp      string     `gorm:"column:instance_ip;type:varchar(64);not null;comment:IP快照" json:"instanceIp"`
	Port            int        `gorm:"column:port;type:int(11);not null;default:22;comment:SSH端口" json:"port"`
	KeyId           int        `gorm:"column:key_id;type:int(11);not null;default:0;comment:凭证ID" json:"keyId"`
	KeyName         string     `gorm:"column:key_name;type:varchar(64);comment:凭证名" json:"keyName"`
	KeyUser         string     `gorm:"column:key_user;type:varchar(64);comment:登录用户" json:"keyUser"`
	Status          string     `gorm:"column:status;type:varchar(16);not null;default:'pending';comment:主机状态" json:"status"`
	Stage           string     `gorm:"column:stage;type:varchar(16);not null;comment:最后所处阶段" json:"stage"`
	RenderedPreview string     `gorm:"column:rendered_preview;type:longtext;comment:掩码后的渲染内容" json:"renderedPreview"`
	RenderHash      string     `gorm:"column:render_hash;type:varchar(64);comment:真实渲染内容sha256" json:"renderHash"`
	VarsSnapshot    string     `gorm:"column:vars_snapshot;type:text;comment:该主机掩码变量快照JSON" json:"varsSnapshot"`
	CommandsPreview string     `gorm:"column:commands_preview;type:text;comment:命令步骤预览JSON" json:"commandsPreview"`
	BackupPath      string     `gorm:"column:backup_path;type:varchar(512);comment:备份文件路径" json:"backupPath"`
	HadOriginal     string     `gorm:"column:had_original;type:varchar(1);not null;default:0;comment:替换前原文件是否存在（1 是 0 否）" json:"hadOriginal"`
	RolledBack      string     `gorm:"column:rolled_back;type:varchar(1);not null;default:0;comment:是否已回滚成功（1 是 0 否）" json:"rolledBack"`
	RollbackError   string     `gorm:"column:rollback_error;type:varchar(1000);comment:回滚失败原因" json:"rollbackError"`
	Error           string     `gorm:"column:error;type:varchar(1000);comment:失败原因（含阶段）" json:"error"`
	Output          string     `gorm:"column:output;type:text;comment:步骤输出汇总（截断）" json:"output"`
	DurationMs      int64      `gorm:"column:duration_ms;type:bigint;not null;default:0;comment:耗时毫秒" json:"durationMs"`
	StartedAt       *time.Time `gorm:"column:started_at;type:datetime;comment:开始" json:"startedAt"`
	FinishedAt      *time.Time `gorm:"column:finished_at;type:datetime;comment:结束" json:"finishedAt"`
	Base
}

const TableOpsConfigDeployHost = "ops_config_deploy_host"

func (OpsConfigDeployHost) TableName() string {
	return TableOpsConfigDeployHost
}
