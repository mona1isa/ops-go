package api

import "time"

// TargetHostItem 目标主机下拉项
type TargetHostItem struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Ip       string `json:"ip"`
	Os       string `json:"os"`
	GroupIds []int  `json:"groupIds"`
}

// TargetGroupItem 目标分组下拉项
type TargetGroupItem struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	ParentId int    `json:"parentId"`
}

// TargetOptionsResponse 目标主机/分组下拉
type TargetOptionsResponse struct {
	Hosts  []TargetHostItem  `json:"hosts"`
	Groups []TargetGroupItem `json:"groups"`
}

// TemplateRow 配置模板列表行
type TemplateRow struct {
	Id                 int        `json:"id"`
	Name               string     `json:"name"`
	Category           string     `json:"category"`
	Description        string     `json:"description"`
	Enabled            string     `json:"enabled"`
	PublishedVersionId int        `json:"publishedVersionId"`
	PublishedVersionNo int        `json:"publishedVersionNo"`
	PublishedAt        *time.Time `json:"publishedAt"`
	PublishedBy        string     `json:"publishedBy"`
	VersionCount       int        `json:"versionCount"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

// TemplateVersionDetail 模板版本详情
type TemplateVersionDetail struct {
	Id           int       `json:"id"`
	VersionNo    int       `json:"versionNo"`
	Content      string    `json:"content"`
	VariableDefs string    `json:"variableDefs"`
	Remark       string    `json:"remark"`
	CreatedBy    string    `json:"createdBy"`
	CreatedAt    time.Time `json:"createdAt"`
}

// TemplateDetailResponse 模板详情
type TemplateDetailResponse struct {
	Template           TemplateRow            `json:"template"`
	Version            *TemplateVersionDetail `json:"version"`
	LatestVersionNo    int                    `json:"latestVersionNo"`
	PublishedVersionId int                    `json:"publishedVersionId"`
}

// TemplateAddResponse 新增模板返回
type TemplateAddResponse struct {
	Id        int `json:"id"`
	VersionId int `json:"versionId"`
	VersionNo int `json:"versionNo"`
}

// VersionSaveResponse 保存版本返回
type VersionSaveResponse struct {
	VersionId int `json:"versionId"`
	VersionNo int `json:"versionNo"`
}

// VersionListItem 版本列表项（模板/Playbook 共用）
type VersionListItem struct {
	Id        int       `json:"id"`
	VersionNo int       `json:"versionNo"`
	Remark    string    `json:"remark"`
	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
	Published bool      `json:"published"`
}

// VersionRef 版本引用
type VersionRef struct {
	VersionId int `json:"versionId"`
	VersionNo int `json:"versionNo"`
}

// ContentDiff 行级 diff 结果
type ContentDiff struct {
	Unified string `json:"unified"`
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	Changed int    `json:"changed"`
}

// KeyDiffItem 变量/键级差异项（from/to 为 JSON 值或 null）
type KeyDiffItem struct {
	Name   string `json:"name"`
	Change string `json:"change"`
	From   any    `json:"from"`
	To     any    `json:"to"`
}

// VersionDiffResponse 版本对比
type VersionDiffResponse struct {
	From      VersionRef    `json:"from"`
	To        VersionRef    `json:"to"`
	Content   ContentDiff   `json:"content"`
	Variables []KeyDiffItem `json:"variables"`
}

// PublishResponse 发布/回滚返回
type PublishResponse struct {
	Action string `json:"action"`
}

// VariableSourceItem 变量来源表项（敏感值已掩码）
type VariableSourceItem struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Required     bool   `json:"required"`
	Sensitive    bool   `json:"sensitive"`
	Source       string `json:"source"`
	Value        string `json:"value"`
	DefaultValue string `json:"defaultValue"`
	Used         bool   `json:"used"`
}

// RenderPreviewResponse 模板渲染预览
type RenderPreviewResponse struct {
	Rendered  string               `json:"rendered"`
	Masked    bool                 `json:"masked"`
	Variables []VariableSourceItem `json:"variables"`
	Errors    []string             `json:"errors"`
	Warnings  []string             `json:"warnings"`
}

// TemplateOption 配置模板下拉
type TemplateOption struct {
	Id                 int    `json:"id"`
	Name               string `json:"name"`
	PublishedVersionId int    `json:"publishedVersionId"`
	PublishedVersionNo int    `json:"publishedVersionNo"`
	Enabled            string `json:"enabled"`
}

// VarSetRow 变量集列表行
type VarSetRow struct {
	Id             int       `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Enabled        string    `json:"enabled"`
	VarCount       int       `json:"varCount"`
	SensitiveCount int       `json:"sensitiveCount"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// VarSetViewItem 变量集变量视图项
type VarSetViewItem struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Sensitive bool   `json:"sensitive"`
	HasValue  bool   `json:"hasValue"`
}

// VarSetDetail 变量集详情
type VarSetDetail struct {
	Id          int              `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Enabled     string           `json:"enabled"`
	Vars        []VarSetViewItem `json:"vars"`
}

// VarSetOption 变量集下拉
type VarSetOption struct {
	Id       int      `json:"id"`
	Name     string   `json:"name"`
	VarNames []string `json:"varNames"`
}

// BindingRow 配置项列表行
type BindingRow struct {
	Id                int       `json:"id"`
	Name              string    `json:"name"`
	TemplateId        int       `json:"templateId"`
	TemplateName      string    `json:"templateName"`
	TemplateVersionNo int       `json:"templateVersionNo"`
	TemplateEnabled   string    `json:"templateEnabled"`
	VarSetId          int       `json:"varSetId"`
	VarSetName        string    `json:"varSetName"`
	TargetType        string    `json:"targetType"`
	TargetCount       int       `json:"targetCount"`
	RemotePath        string    `json:"remotePath"`
	ValidateCmd       string    `json:"validateCmd"`
	ReloadCmd         string    `json:"reloadCmd"`
	UseSudo           string    `json:"useSudo"`
	Enabled           string    `json:"enabled"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// BindingTargetItem 配置项目标项
type BindingTargetItem struct {
	Type string `json:"type"`
	Id   int    `json:"id"`
	Name string `json:"name"`
	Ip   string `json:"ip,omitempty"`
}

// HostBrief 主机简要信息
type HostBrief struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Ip   string `json:"ip"`
}

// BindingDetail 配置项详情
type BindingDetail struct {
	Id            int                 `json:"id"`
	Name          string              `json:"name"`
	TemplateId    int                 `json:"templateId"`
	TemplateName  string              `json:"templateName"`
	VarSetId      int                 `json:"varSetId"`
	VarSetName    string              `json:"varSetName"`
	TargetType    string              `json:"targetType"`
	TargetIds     []int               `json:"targetIds"`
	RemotePath    string              `json:"remotePath"`
	FileMode      string              `json:"fileMode"`
	FileOwner     string              `json:"fileOwner"`
	FileGroup     string              `json:"fileGroup"`
	UseSudo       string              `json:"useSudo"`
	BackupEnabled string              `json:"backupEnabled"`
	BackupKeep    int                 `json:"backupKeep"`
	ValidateCmd   string              `json:"validateCmd"`
	ReloadCmd     string              `json:"reloadCmd"`
	Timeout       int                 `json:"timeout"`
	Description   string              `json:"description"`
	Enabled       string              `json:"enabled"`
	CreatedAt     time.Time           `json:"createdAt"`
	UpdatedAt     time.Time           `json:"updatedAt"`
	Targets       []BindingTargetItem `json:"targets"`
	TargetHosts   []HostBrief         `json:"targetHosts"`
}

// CommandPreviewItem 命令步骤预览项
type CommandPreviewItem struct {
	Step    string `json:"step"`
	Title   string `json:"title"`
	Command string `json:"command"`
}

// DeployPreviewHost 下发预览的主机项
type DeployPreviewHost struct {
	InstanceId      int                  `json:"instanceId"`
	InstanceName    string               `json:"instanceName"`
	InstanceIp      string               `json:"instanceIp"`
	KeyId           int                  `json:"keyId"`
	KeyName         string               `json:"keyName"`
	RenderedPreview string               `json:"renderedPreview"`
	VarsSnapshot    []VariableSourceItem `json:"varsSnapshot"`
	CommandsPreview []CommandPreviewItem `json:"commandsPreview"`
}

// DeployPreviewResponse 下发预览返回
type DeployPreviewResponse struct {
	TaskId int                  `json:"taskId"`
	Hosts  []DeployPreviewHost  `json:"hosts"`
	Vars   []VariableSourceItem `json:"vars"`
}

// DeployTaskRow 下发任务列表行
type DeployTaskRow struct {
	Id                int        `json:"id"`
	TaskNo            string     `json:"taskNo"`
	Action            string     `json:"action"`
	SourceTaskId      int        `json:"sourceTaskId"`
	BindingId         int        `json:"bindingId"`
	TemplateId        int        `json:"templateId"`
	TemplateName      string     `json:"templateName"`
	TemplateVersionNo int        `json:"templateVersionNo"`
	Status            string     `json:"status"`
	TotalHosts        int        `json:"totalHosts"`
	SuccessHosts      int        `json:"successHosts"`
	FailHosts         int        `json:"failHosts"`
	RollbackStarted   string     `json:"rollbackStarted"`
	TicketId          int        `json:"ticketId"`
	OperatorName      string     `json:"operatorName"`
	CreatedAt         time.Time  `json:"createdAt"`
	StartedAt         *time.Time `json:"startedAt"`
	FinishedAt        *time.Time `json:"finishedAt"`
}

// DeployHostItem 下发任务主机结果项
type DeployHostItem struct {
	InstanceId      int        `json:"instanceId"`
	InstanceName    string     `json:"instanceName"`
	InstanceIp      string     `json:"instanceIp"`
	Port            int        `json:"port"`
	KeyName         string     `json:"keyName"`
	Status          string     `json:"status"`
	Stage           string     `json:"stage"`
	RenderedPreview string     `json:"renderedPreview"`
	CommandsPreview string     `json:"commandsPreview"`
	VarsSnapshot    string     `json:"varsSnapshot"`
	BackupPath      string     `json:"backupPath"`
	HadOriginal     string     `json:"hadOriginal"`
	RolledBack      string     `json:"rolledBack"`
	RollbackError   string     `json:"rollbackError"`
	Error           string     `json:"error"`
	Output          string     `json:"output"`
	DurationMs      int64      `json:"durationMs"`
	StartedAt       *time.Time `json:"startedAt"`
	FinishedAt      *time.Time `json:"finishedAt"`
}

// DeployTaskDetail 下发任务详情
type DeployTaskDetail struct {
	Id                int              `json:"id"`
	TaskNo            string           `json:"taskNo"`
	Action            string           `json:"action"`
	SourceTaskId      int              `json:"sourceTaskId"`
	BindingId         int              `json:"bindingId"`
	TemplateId        int              `json:"templateId"`
	TemplateName      string           `json:"templateName"`
	TemplateVersionId int              `json:"templateVersionId"`
	TemplateVersionNo int              `json:"templateVersionNo"`
	TicketId          int              `json:"ticketId"`
	Status            string           `json:"status"`
	TotalHosts        int              `json:"totalHosts"`
	SuccessHosts      int              `json:"successHosts"`
	FailHosts         int              `json:"failHosts"`
	RollbackStarted   string           `json:"rollbackStarted"`
	OperatorName      string           `json:"operatorName"`
	Error             string           `json:"error"`
	SpecSnapshot      string           `json:"specSnapshot"`
	VarsSnapshot      string           `json:"varsSnapshot"`
	CreatedAt         time.Time        `json:"createdAt"`
	StartedAt         *time.Time       `json:"startedAt"`
	FinishedAt        *time.Time       `json:"finishedAt"`
	Hosts             []DeployHostItem `json:"hosts"`
}

// DeployRollbackResponse 回滚任务创建返回
type DeployRollbackResponse struct {
	RollbackTaskId int `json:"rollbackTaskId"`
}

// AnsibleRow Playbook 列表行
type AnsibleRow struct {
	Id                 int        `json:"id"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	Enabled            string     `json:"enabled"`
	PublishedVersionId int        `json:"publishedVersionId"`
	PublishedVersionNo int        `json:"publishedVersionNo"`
	PublishedAt        *time.Time `json:"publishedAt"`
	PublishedBy        string     `json:"publishedBy"`
	VersionCount       int        `json:"versionCount"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

// AnsibleVersionDetail Playbook 版本详情
type AnsibleVersionDetail struct {
	Id          int       `json:"id"`
	VersionNo   int       `json:"versionNo"`
	Content     string    `json:"content"`
	DefaultVars string    `json:"defaultVars"`
	Remark      string    `json:"remark"`
	CreatedBy   string    `json:"createdBy"`
	CreatedAt   time.Time `json:"createdAt"`
}

// AnsibleDetailResponse Playbook 详情
type AnsibleDetailResponse struct {
	Playbook           AnsibleRow            `json:"playbook"`
	Version            *AnsibleVersionDetail `json:"version"`
	LatestVersionNo    int                   `json:"latestVersionNo"`
	PublishedVersionId int                   `json:"publishedVersionId"`
}

// AnsibleAddResponse 新增 Playbook 返回
type AnsibleAddResponse struct {
	Id        int `json:"id"`
	VersionId int `json:"versionId"`
	VersionNo int `json:"versionNo"`
}

// AnsiblePlaybookRef Playbook 版本引用
type AnsiblePlaybookRef struct {
	VersionId   int    `json:"versionId"`
	VersionNo   int    `json:"versionNo"`
	ContentHash string `json:"contentHash"`
}

// AnsibleInventoryItem 执行预览 inventory 项（不含凭证）
type AnsibleInventoryItem struct {
	InstanceId int    `json:"instanceId"`
	Alias      string `json:"alias"`
	Name       string `json:"name"`
	Ip         string `json:"ip"`
	Port       int    `json:"port"`
	User       string `json:"user"`
	AuthType   string `json:"authType"`
}

// AnsibleVarItem 执行预览变量项（敏感值为 ******）
type AnsibleVarItem struct {
	Name      string `json:"name"`
	Source    string `json:"source"`
	Value     string `json:"value"`
	Sensitive bool   `json:"sensitive"`
}

// AnsibleExecutePreviewResponse 执行预览返回
type AnsibleExecutePreviewResponse struct {
	AnsibleAvailable bool                   `json:"ansibleAvailable"`
	BinaryPath       string                 `json:"binaryPath"`
	Version          string                 `json:"version"`
	Command          string                 `json:"command"`
	Playbook         AnsiblePlaybookRef     `json:"playbook"`
	PlaybookContent  string                 `json:"playbookContent"`
	Inventory        []AnsibleInventoryItem `json:"inventory"`
	Vars             []AnsibleVarItem       `json:"vars"`
	CheckMode        bool                   `json:"checkMode"`
	Warnings         []string               `json:"warnings"`
}

// AnsibleExecuteResponse 执行创建返回
type AnsibleExecuteResponse struct {
	RunId int    `json:"runId"`
	RunNo string `json:"runNo"`
}

// AnsibleRunRow 执行记录列表行
type AnsibleRunRow struct {
	Id              int        `json:"id"`
	RunNo           string     `json:"runNo"`
	PlaybookId      int        `json:"playbookId"`
	PlaybookName    string     `json:"playbookName"`
	VersionNo       int        `json:"versionNo"`
	CheckMode       string     `json:"checkMode"`
	TargetCount     int        `json:"targetCount"`
	VarSetId        int        `json:"varSetId"`
	Timeout         int        `json:"timeout"`
	Status          string     `json:"status"`
	ExitCode        int        `json:"exitCode"`
	OutputTruncated string     `json:"outputTruncated"`
	TicketId        int        `json:"ticketId"`
	OperatorName    string     `json:"operatorName"`
	StartedAt       *time.Time `json:"startedAt"`
	FinishedAt      *time.Time `json:"finishedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
}

// PlayRecapItem PLAY RECAP 摘要项
type PlayRecapItem struct {
	Host        string `json:"host"`
	Ok          int    `json:"ok"`
	Changed     int    `json:"changed"`
	Unreachable int    `json:"unreachable"`
	Failed      int    `json:"failed"`
	Skipped     int    `json:"skipped"`
}

// AnsibleRunDetail 执行详情
type AnsibleRunDetail struct {
	Id                int                 `json:"id"`
	RunNo             string              `json:"runNo"`
	PlaybookId        int                 `json:"playbookId"`
	PlaybookName      string              `json:"playbookName"`
	PlaybookVersionId int                 `json:"playbookVersionId"`
	VersionNo         int                 `json:"versionNo"`
	TicketId          int                 `json:"ticketId"`
	CheckMode         string              `json:"checkMode"`
	TargetType        string              `json:"targetType"`
	TargetIds         []int               `json:"targetIds"`
	TargetCount       int                 `json:"targetCount"`
	VarSetId          int                 `json:"varSetId"`
	ExtraVars         string              `json:"extraVars"`
	VarsSnapshot      string              `json:"varsSnapshot"`
	Timeout           int                 `json:"timeout"`
	Status            string              `json:"status"`
	ExitCode          int                 `json:"exitCode"`
	Output            string              `json:"output"`
	OutputTruncated   string              `json:"outputTruncated"`
	HostSummary       []PlayRecapItem     `json:"hostSummary"`
	Error             string              `json:"error"`
	OperatorName      string              `json:"operatorName"`
	CreatedAt         time.Time           `json:"createdAt"`
	StartedAt         *time.Time          `json:"startedAt"`
	FinishedAt        *time.Time          `json:"finishedAt"`
	TargetSummary     []BindingTargetItem `json:"targetSummary"`
}
