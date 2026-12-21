package models

import "time"

// OpsAnsibleRun Ansible 执行记录。
type OpsAnsibleRun struct {
	RunNo             string     `gorm:"column:run_no;type:varchar(32);not null;uniqueIndex:uk_ansible_run_no;comment:执行号 AR<YYYYMMDD>-<id六位>" json:"runNo"`
	PlaybookId        int        `gorm:"column:playbook_id;type:int(11);not null;index:idx_ar_playbook;comment:Playbook ID" json:"playbookId"`
	PlaybookVersionId int        `gorm:"column:playbook_version_id;type:int(11);not null;comment:版本ID" json:"playbookVersionId"`
	VersionNo         int        `gorm:"column:version_no;type:int(11);not null;comment:版本号快照" json:"versionNo"`
	TicketId          int        `gorm:"column:ticket_id;type:int(11);not null;default:0;comment:关联工单ID（预留）" json:"ticketId"`
	CheckMode         string     `gorm:"column:check_mode;type:varchar(1);not null;default:0;comment:check模式（1 是 0 否）" json:"checkMode"`
	TargetType        string     `gorm:"column:target_type;type:varchar(8);not null;comment:host/group" json:"targetType"`
	TargetIds         string     `gorm:"column:target_ids;type:varchar(1000);not null;comment:规范化目标ID串" json:"targetIds"`
	VarSetId          int        `gorm:"column:var_set_id;type:int(11);not null;default:0;comment:变量集ID" json:"varSetId"`
	ExtraVars         string     `gorm:"column:extra_vars;type:text;comment:本次extraVars JSON（仅非敏感）" json:"extraVars"`
	VarsSnapshot      string     `gorm:"column:vars_snapshot;type:text;comment:合并后的变量快照（掩码）" json:"varsSnapshot"`
	Timeout           int        `gorm:"column:timeout;type:int(11);not null;default:300;comment:超时秒（10-3600）" json:"timeout"`
	Status            string     `gorm:"column:status;type:varchar(16);not null;default:'pending';index:idx_ar_status;comment:执行状态" json:"status"`
	ExitCode          int        `gorm:"column:exit_code;type:int(11);not null;default:0;comment:进程退出码" json:"exitCode"`
	Output            string     `gorm:"column:output;type:longtext;comment:合并输出（截断≤256KB，已掩码）" json:"output"`
	OutputTruncated   string     `gorm:"column:output_truncated;type:varchar(1);not null;default:0;comment:输出是否截断（1 是 0 否）" json:"outputTruncated"`
	HostSummary       string     `gorm:"column:host_summary;type:text;comment:PLAY RECAP 摘要JSON" json:"hostSummary"`
	Error             string     `gorm:"column:error;type:varchar(1000);comment:失败/超时/取消原因" json:"error"`
	OperatorId        int        `gorm:"column:operator_id;type:int(11);not null;comment:操作人ID" json:"operatorId"`
	OperatorName      string     `gorm:"column:operator_name;type:varchar(32);not null;comment:操作人用户名" json:"operatorName"`
	StartedAt         *time.Time `gorm:"column:started_at;type:datetime;comment:开始" json:"startedAt"`
	FinishedAt        *time.Time `gorm:"column:finished_at;type:datetime;comment:结束" json:"finishedAt"`
	Base
}

const TableOpsAnsibleRun = "ops_ansible_run"

func (OpsAnsibleRun) TableName() string {
	return TableOpsAnsibleRun
}
