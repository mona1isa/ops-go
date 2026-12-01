package models

import "github.com/zhany/ops-go/utils"

// 数据库实例类型
const (
	DbTypeMySQL    = "mysql"
	DbTypePostgres = "postgres"
	DbTypeRedis    = "redis"
)

// 数据库实例连接状态
const (
	DbStatusOnline  = "online"
	DbStatusOffline = "offline"
	DbStatusUnknown = "unknown"
)

// OpsDbInstance 数据库运维实例
type OpsDbInstance struct {
	Name         string `gorm:"column:name;type:varchar(128);not null;uniqueIndex:uk_db_instance_name;comment:实例名称" json:"name"`
	Type         string `gorm:"column:type;type:varchar(16);not null;comment:类型 mysql/postgres/redis" json:"type"`
	Host         string `gorm:"column:host;type:varchar(128);not null;comment:主机地址" json:"host"`
	Port         int    `gorm:"column:port;type:int(11);not null;comment:端口" json:"port"`
	Database     string `gorm:"column:database_name;type:varchar(128);comment:库名（redis 可留空）" json:"database"`
	Username     string `gorm:"column:username;type:varchar(128);comment:用户名（redis 可留空）" json:"username"`
	Password     string `gorm:"column:password;type:varchar(1024);comment:加密后的密码，严禁下发前端" json:"-"`
	Options      string `gorm:"column:options;type:varchar(512);comment:扩展参数（JSON：sslmode 等）" json:"options"`
	Enabled      string `gorm:"column:enabled;type:varchar(1);default:1;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	Status       string `gorm:"column:status;type:varchar(16);default:unknown;comment:最近连通性" json:"status"`
	LastCheckAt  int64  `gorm:"column:last_check_at;type:bigint;default:0;comment:最近连通性检查时间(Unix秒)" json:"lastCheckAt"`
	Base
}

const TableOpsDbInstance = "ops_db_instance"

func (OpsDbInstance) TableName() string {
	return TableOpsDbInstance
}

// GetPlainPassword 获取明文密码（仅服务端内部使用）
func (i *OpsDbInstance) GetPlainPassword() (string, error) {
	return utils.DecryptKey(i.Password)
}
