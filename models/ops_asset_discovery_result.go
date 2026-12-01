package models

// 发现结果状态
const (
	DiscoveryResultNew      = "new"
	DiscoveryResultUpdated  = "updated"
	DiscoveryResultSkipped  = "skipped"
	DiscoveryResultImported = "imported"
)

// OpsAssetDiscoveryResult 资产发现结果（预览，不自动入库为资产）
type OpsAssetDiscoveryResult struct {
	TaskId    int    `gorm:"column:task_id;index;not null;comment:发现任务ID" json:"taskId"`
	Ip        string `gorm:"column:ip;type:varchar(64);index;comment:发现的IP" json:"ip"`
	ModelType string `gorm:"column:model_type;type:varchar(32);comment:推测资产模型类型" json:"modelType"`
	Name      string `gorm:"column:name;type:varchar(128);comment:资产名称" json:"name"`
	Status    string `gorm:"column:status;type:varchar(16);default:new;comment:结果状态 new/updated/skipped/imported" json:"status"`
	Detail    string `gorm:"column:detail;type:text;comment:发现详情（JSON）" json:"detail"`
	AssetId   int    `gorm:"column:asset_id;type:int(11);default:0;comment:导入后的资产ID（0 表示未导入）" json:"assetId"`
	Base
}

const TableOpsAssetDiscoveryResult = "ops_asset_discovery_result"

func (OpsAssetDiscoveryResult) TableName() string {
	return TableOpsAssetDiscoveryResult
}
