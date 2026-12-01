package models

// 证书部署任务状态
const (
	CertDeployPreview  = "preview"
	CertDeployConfirmed = "confirmed"
	CertDeploySuccess  = "success"
	CertDeployFailed   = "failed"
)

// OpsCertDeployTask 证书 SSH 部署任务（预览确认后执行）
type OpsCertDeployTask struct {
	AssetId         int    `gorm:"column:asset_id;index;not null;comment:SSL资产ID" json:"assetId"`
	TargetInstanceId int   `gorm:"column:target_instance_id;type:int(11);not null;comment:目标主机ID" json:"targetInstanceId"`
	CertPath        string `gorm:"column:cert_path;type:varchar(512);not null;comment:本地证书相对路径" json:"certPath"`
	KeyPath         string `gorm:"column:key_path;type:varchar(512);not null;comment:本地私钥相对路径" json:"keyPath"`
	RemoteCertPath  string `gorm:"column:remote_cert_path;type:varchar(512);not null;comment:远端证书路径" json:"remoteCertPath"`
	RemoteKeyPath   string `gorm:"column:remote_key_path;type:varchar(512);not null;comment:远端私钥路径" json:"remoteKeyPath"`
	ReloadCommand   string `gorm:"column:reload_command;type:varchar(512);comment:重载命令(白名单)" json:"reloadCommand"`
	PreviewCommands string `gorm:"column:preview_commands;type:text;comment:预览命令列表(JSON)" json:"previewCommands"`
	Status          string `gorm:"column:status;type:varchar(16);default:preview;comment:任务状态" json:"status"`
	Operator        string `gorm:"column:operator;type:varchar(32);comment:操作人ID" json:"operator"`
	Error           string `gorm:"column:error;type:varchar(1000);comment:失败原因" json:"error"`
	Base
}

const TableOpsCertDeployTask = "ops_cert_deploy_task"

func (OpsCertDeployTask) TableName() string {
	return TableOpsCertDeployTask
}
