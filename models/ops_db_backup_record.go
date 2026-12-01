package models

// 备份状态
const (
	DbBackupSuccess = "success"
	DbBackupFailed  = "failed"
	DbBackupRunning = "running"
)

// OpsDbBackupRecord 数据库备份记录
type OpsDbBackupRecord struct {
	InstanceId   int    `gorm:"column:instance_id;index;not null;comment:数据库实例ID" json:"instanceId"`
	InstanceName string `gorm:"column:instance_name;type:varchar(128);comment:实例名称（快照）" json:"instanceName"`
	DbType       string `gorm:"column:db_type;type:varchar(16);comment:数据库类型" json:"dbType"`
	FileName     string `gorm:"column:file_name;type:varchar(255);not null;comment:备份文件名" json:"fileName"`
	FilePath     string `gorm:"column:file_path;type:varchar(512);not null;comment:备份文件绝对路径" json:"filePath"`
	SizeBytes    int64  `gorm:"column:size_bytes;type:bigint;default:0;comment:压缩后大小(字节)" json:"sizeBytes"`
	Status       string `gorm:"column:status;type:varchar(16);default:running;comment:备份状态" json:"status"`
	DurationMs   int64  `gorm:"column:duration_ms;type:bigint;default:0;comment:耗时(毫秒)" json:"durationMs"`
	ErrorMessage string `gorm:"column:error_message;type:varchar(500);comment:失败原因" json:"errorMessage"`
	Operator     string `gorm:"column:operator;type:varchar(32);comment:触发人（手动备份时）" json:"operator"`
	Base
}

const TableOpsDbBackupRecord = "ops_db_backup_record"

func (OpsDbBackupRecord) TableName() string {
	return TableOpsDbBackupRecord
}
