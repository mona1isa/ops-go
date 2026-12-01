package models

// OpsDbBackupPolicy 数据库备份策略
type OpsDbBackupPolicy struct {
	InstanceId  int    `gorm:"column:instance_id;index;not null;comment:数据库实例ID" json:"instanceId"`
	IntervalSec int    `gorm:"column:interval_sec;type:int(11);not null;default:3600;comment:备份间隔(秒)" json:"intervalSec"`
	RetainDays  int    `gorm:"column:retain_days;type:int(11);not null;default:7;comment:备份保留天数" json:"retainDays"`
	Enabled     string `gorm:"column:enabled;type:varchar(1);default:1;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	LastRunAt   int64  `gorm:"column:last_run_at;type:bigint;default:0;comment:上次备份时间(Unix秒)" json:"lastRunAt"`
	Base
}

const TableOpsDbBackupPolicy = "ops_db_backup_policy"

func (OpsDbBackupPolicy) TableName() string {
	return TableOpsDbBackupPolicy
}
