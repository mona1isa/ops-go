package models

// OpsMonitorGroupRule 组合告警规则：引用多条普通告警规则，按 AND/OR 聚合后触发。
// 普通规则保持单条件评估不变，组合规则只负责聚合它们的命中结果，复用同一套事件状态机。
type OpsMonitorGroupRule struct {
	Name         string `gorm:"column:name;type:varchar(128);not null;comment:组合规则名称" json:"name"`
	Logic        string `gorm:"column:logic;type:varchar(4);default:'AND';comment:聚合逻辑 AND 或 OR" json:"logic"`
	RuleIds      string `gorm:"column:rule_ids;type:varchar(512);not null;comment:子规则ID列表(逗号分隔,2-10个)" json:"ruleIds"`
	Severity     int8   `gorm:"column:severity;type:tinyint;default:2;comment:组合告警级别(覆盖子规则)" json:"severity"`
	ForSec       int    `gorm:"column:for_sec;type:int(11);default:0;comment:组合持续时长(秒)" json:"forSec"`
	CooldownSec  int    `gorm:"column:cooldown_sec;type:int(11);default:300;comment:重复告警冷却(秒)" json:"cooldownSec"`
	SilenceUntil int64  `gorm:"column:silence_until;type:bigint;default:0;comment:静默截止时间(Unix秒)，0 表示不静默" json:"silenceUntil"`
	Muted        string `gorm:"column:muted;type:varchar(1);default:0;comment:静音（1 只记录事件不通知 0 正常）" json:"muted"`
	ChannelIds   string `gorm:"column:channel_ids;type:varchar(255);comment:通知渠道ID列表(逗号分隔)" json:"channelIds"`
	Enabled      string `gorm:"column:enabled;type:varchar(1);default:1;comment:启用状态（1 启用 0 停用）" json:"enabled"`
	Base
}

const TableOpsMonitorGroupRule = "ops_monitor_group_rule"

func (OpsMonitorGroupRule) TableName() string {
	return TableOpsMonitorGroupRule
}

// 组合规则聚合逻辑
const (
	GroupLogicAND = "AND"
	GroupLogicOR  = "OR"
)
