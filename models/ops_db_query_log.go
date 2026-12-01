package models

// OpsDbQueryLog SQL 执行审计日志
type OpsDbQueryLog struct {
	InstanceId   int    `gorm:"column:instance_id;index;not null;comment:实例ID" json:"instanceId"`
	InstanceName string `gorm:"column:instance_name;type:varchar(128);comment:实例名称（快照）" json:"instanceName"`
	DbType       string `gorm:"column:db_type;type:varchar(16);comment:数据库类型" json:"dbType"`
	SqlText      string `gorm:"column:sql_text;type:text;comment:执行的语句" json:"sqlText"`
	RowsCount    int    `gorm:"column:rows_count;type:int(11);default:0;comment:返回行数" json:"rowsCount"`
	DurationMs   int64  `gorm:"column:duration_ms;type:bigint;default:0;comment:耗时(毫秒)" json:"durationMs"`
	Success      string `gorm:"column:success;type:varchar(1);default:1;comment:是否成功（1 成功 0 失败）" json:"success"`
	ErrorMessage string `gorm:"column:error_message;type:varchar(500);comment:失败或被拒原因" json:"errorMessage"`
	Operator     string `gorm:"column:operator;type:varchar(32);comment:操作人ID" json:"operator"`
	AllowWrite   string `gorm:"column:allow_write;type:varchar(1);default:0;comment:是否允许写操作" json:"allowWrite"`
	Base
}

const TableOpsDbQueryLog = "ops_db_query_log"

func (OpsDbQueryLog) TableName() string {
	return TableOpsDbQueryLog
}
