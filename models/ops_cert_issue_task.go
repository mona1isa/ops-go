package models

// 证书签发任务状态
const (
	CertIssuePending = "pending"
	CertIssueIssuing = "issuing"
	CertIssueSuccess = "success"
	CertIssueFailed  = "failed"
)

// OpsCertIssueTask ACME 证书签发任务
type OpsCertIssueTask struct {
	Domains   string `gorm:"column:domains;type:varchar(512);not null;comment:域名列表(逗号分隔)" json:"domains"`
	Provider  string `gorm:"column:provider;type:varchar(32);not null;comment:DNS provider cloudflare/aliyun" json:"provider"`
	Email     string `gorm:"column:email;type:varchar(128);comment:ACME 账户邮箱" json:"email"`
	Status    string `gorm:"column:status;type:varchar(16);default:pending;comment:任务状态" json:"status"`
	CertPath  string `gorm:"column:cert_path;type:varchar(512);comment:证书相对路径(不存内容)" json:"certPath"`
	KeyPath   string `gorm:"column:key_path;type:varchar(512);comment:私钥相对路径(不存内容)" json:"keyPath"`
	NotBefore int64  `gorm:"column:not_before;type:bigint;default:0;comment:生效时间(Unix秒)" json:"notBefore"`
	ExpiredAt int64  `gorm:"column:expired_at;type:bigint;default:0;comment:到期时间(Unix秒)" json:"expiredAt"`
	Error     string `gorm:"column:error;type:varchar(1000);comment:失败原因" json:"error"`
	AssetId   int    `gorm:"column:asset_id;type:int(11);default:0;comment:关联SSL资产ID" json:"assetId"`
	Base
}

const TableOpsCertIssueTask = "ops_cert_issue_task"

func (OpsCertIssueTask) TableName() string {
	return TableOpsCertIssueTask
}
