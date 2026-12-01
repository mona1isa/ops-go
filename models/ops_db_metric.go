package models

// OpsDbMetric 数据库监控指标采样
type OpsDbMetric struct {
	InstanceId   int     `gorm:"column:instance_id;index;not null;comment:数据库实例ID" json:"instanceId"`
	Connections  float64 `gorm:"column:connections;type:decimal(18,2);default:0;comment:当前连接数" json:"connections"`
	Qps          float64 `gorm:"column:qps;type:decimal(18,2);default:0;comment:每秒查询数" json:"qps"`
	SlowQueries  float64 `gorm:"column:slow_queries;type:decimal(18,2);default:0;comment:慢查询累计/计数" json:"slowQueries"`
	ReplDelaySec float64 `gorm:"column:repl_delay_sec;type:decimal(18,2);default:-1;comment:主从延迟秒（-1 表示不可用）" json:"replDelaySec"`
	Role         string  `gorm:"column:role;type:varchar(16);comment:角色 master/slave/standalone" json:"role"`
	Status       string  `gorm:"column:status;type:varchar(16);default:ok;comment:采集状态 ok/error" json:"status"`
	ErrorMessage string  `gorm:"column:error_message;type:varchar(500);comment:采集失败原因" json:"errorMessage"`
	Base
}

const TableOpsDbMetric = "ops_db_metric"

func (OpsDbMetric) TableName() string {
	return TableOpsDbMetric
}
