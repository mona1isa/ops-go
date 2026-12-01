package models

// 资产发现来源
const (
	DiscoverySourceSSH     = "ssh"
	DiscoverySourceNetwork = "network"
	DiscoverySourceSNMP    = "snmp"
)

// 资产发现任务状态
const (
	DiscoveryStatusRunning = "running"
	DiscoveryStatusSuccess = "success"
	DiscoveryStatusPartial = "partial"
	DiscoveryStatusFailed  = "failed"
)

// OpsAssetDiscoveryTask 资产发现任务
type OpsAssetDiscoveryTask struct {
	Source      string `gorm:"column:source;type:varchar(16);not null;comment:发现来源 ssh/network/snmp" json:"source"`
	TargetConfig string `gorm:"column:target_config;type:text;comment:发现目标配置（JSON，敏感字段需掩码返回）" json:"targetConfig"`
	Status      string `gorm:"column:status;type:varchar(16);default:running;comment:任务状态" json:"status"`
	FoundCount  int    `gorm:"column:found_count;type:int(11);default:0;comment:发现结果数" json:"foundCount"`
	StartedAt   int64  `gorm:"column:started_at;type:bigint;default:0;comment:开始时间(Unix秒)" json:"startedAt"`
	FinishedAt  int64  `gorm:"column:finished_at;type:bigint;default:0;comment:结束时间(Unix秒)" json:"finishedAt"`
	Error       string `gorm:"column:error;type:varchar(1000);comment:部分失败信息" json:"error"`
	Base
}

const TableOpsAssetDiscoveryTask = "ops_asset_discovery_task"

func (OpsAssetDiscoveryTask) TableName() string {
	return TableOpsAssetDiscoveryTask
}
