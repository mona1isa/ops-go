package models

import "time"

// OpsConfigDeployTask 配置下发/回滚任务。
type OpsConfigDeployTask struct {
	TaskNo            string     `gorm:"column:task_no;type:varchar(32);not null;uniqueIndex:uk_config_deploy_task_no;comment:任务号 CD<YYYYMMDD>-<id六位>" json:"taskNo"`
	Action            string     `gorm:"column:action;type:varchar(16);not null;default:'deploy';comment:deploy 下发 / rollback 回滚" json:"action"`
	SourceTaskId      int        `gorm:"column:source_task_id;type:int(11);not null;default:0;index:idx_cdt_source;comment:回滚任务指向原下发任务ID" json:"sourceTaskId"`
	BindingId         int        `gorm:"column:binding_id;type:int(11);not null;default:0;index:idx_cdt_binding;comment:来源配置项ID" json:"bindingId"`
	TemplateId        int        `gorm:"column:template_id;type:int(11);not null;comment:模板ID" json:"templateId"`
	TemplateVersionId int        `gorm:"column:template_version_id;type:int(11);not null;comment:使用的模板版本ID" json:"templateVersionId"`
	TemplateVersionNo int        `gorm:"column:template_version_no;type:int(11);not null;comment:版本号快照" json:"templateVersionNo"`
	TicketId          int        `gorm:"column:ticket_id;type:int(11);not null;default:0;comment:关联工单ID（预留）" json:"ticketId"`
	SpecSnapshot      string     `gorm:"column:spec_snapshot;type:longtext;not null;comment:配置快照JSON" json:"specSnapshot"`
	VarsSnapshot      string     `gorm:"column:vars_snapshot;type:text;not null;comment:掩码后的变量快照JSON" json:"varsSnapshot"`
	Status            string     `gorm:"column:status;type:varchar(16);not null;default:'preview';index:idx_cdt_status;comment:任务状态" json:"status"`
	TotalHosts        int        `gorm:"column:total_hosts;type:int(11);not null;default:0;comment:目标主机数" json:"totalHosts"`
	SuccessHosts      int        `gorm:"column:success_hosts;type:int(11);not null;default:0;comment:成功数" json:"successHosts"`
	FailHosts         int        `gorm:"column:fail_hosts;type:int(11);not null;default:0;comment:失败数" json:"failHosts"`
	RollbackStarted   string     `gorm:"column:rollback_started;type:varchar(1);not null;default:0;comment:是否已发起回滚（1 是 0 否）" json:"rollbackStarted"`
	OperatorId        int        `gorm:"column:operator_id;type:int(11);not null;comment:操作人ID" json:"operatorId"`
	OperatorName      string     `gorm:"column:operator_name;type:varchar(32);not null;comment:操作人用户名" json:"operatorName"`
	Error             string     `gorm:"column:error;type:varchar(1000);comment:任务级失败原因" json:"error"`
	StartedAt         *time.Time `gorm:"column:started_at;type:datetime;comment:执行开始" json:"startedAt"`
	FinishedAt        *time.Time `gorm:"column:finished_at;type:datetime;comment:执行结束" json:"finishedAt"`
	Base
}

const TableOpsConfigDeployTask = "ops_config_deploy_task"

func (OpsConfigDeployTask) TableName() string {
	return TableOpsConfigDeployTask
}
