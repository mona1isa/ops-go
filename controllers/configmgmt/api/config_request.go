package api

// 配置管理模块请求参数。全部静态 POST，ID 走请求体；操作人身份由 gin.Context 提供，请求体身份字段一律忽略。

// IdRequest 通用 ID 请求
type IdRequest struct {
	Id int `json:"id" binding:"required"`
}

// TargetOptionsRequest 目标主机/分组下拉
type TargetOptionsRequest struct {
	Keyword string `json:"keyword"`
}

// TemplatePageRequest 配置模板分页
type TemplatePageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	Keyword  string `json:"keyword"`
	Category string `json:"category"`
	Enabled  string `json:"enabled"`
}

// TemplateAddRequest 新增配置模板（创建模板 + 版本 1）
type TemplateAddRequest struct {
	Name         string `json:"name" binding:"required"`
	Category     string `json:"category"`
	Description  string `json:"description"`
	Enabled      string `json:"enabled"`
	Content      string `json:"content" binding:"required"`
	VariableDefs string `json:"variableDefs"`
	Remark       string `json:"remark" binding:"required"`
}

// TemplateEditRequest 编辑配置模板元数据
type TemplateEditRequest struct {
	Id          int    `json:"id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Enabled     string `json:"enabled"`
}

// TemplateDetailRequest 模板详情
type TemplateDetailRequest struct {
	Id        int `json:"id" binding:"required"`
	VersionId int `json:"versionId"`
}

// TemplateVersionSaveRequest 保存不可变新版本
type TemplateVersionSaveRequest struct {
	TemplateId   int    `json:"templateId" binding:"required"`
	Content      string `json:"content" binding:"required"`
	VariableDefs string `json:"variableDefs"`
	Remark       string `json:"remark" binding:"required"`
}

// TemplateVersionDetailRequest 版本详情
type TemplateVersionDetailRequest struct {
	TemplateId int `json:"templateId" binding:"required"`
	VersionId  int `json:"versionId" binding:"required"`
}

// TemplateVersionListRequest 版本列表
type TemplateVersionListRequest struct {
	TemplateId int `json:"templateId" binding:"required"`
}

// TemplateVersionDiffRequest 版本对比
type TemplateVersionDiffRequest struct {
	TemplateId    int `json:"templateId" binding:"required"`
	FromVersionId int `json:"fromVersionId" binding:"required"`
	ToVersionId   int `json:"toVersionId" binding:"required"`
}

// TemplatePublishRequest 发布/回滚模板版本
type TemplatePublishRequest struct {
	TemplateId int    `json:"templateId" binding:"required"`
	VersionId  int    `json:"versionId" binding:"required"`
	Remark     string `json:"remark"`
}

// TemplateRenderPreviewRequest 模板渲染预览（已保存版本或未保存草稿）
type TemplateRenderPreviewRequest struct {
	TemplateId   int               `json:"templateId"`
	VersionId    int               `json:"versionId"`
	Content      string            `json:"content"`
	VariableDefs string            `json:"variableDefs"`
	VarSetId     int               `json:"varSetId"`
	Overrides    map[string]string `json:"overrides"`
	HostId       int               `json:"hostId"`
}

// VarSetItemRequest 变量集变量项
type VarSetItemRequest struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Sensitive bool   `json:"sensitive"`
}

// VarSetPageRequest 变量集分页
type VarSetPageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	Keyword  string `json:"keyword"`
	Enabled  string `json:"enabled"`
}

// VarSetAddRequest 新增变量集
type VarSetAddRequest struct {
	Name        string              `json:"name" binding:"required"`
	Description string              `json:"description"`
	Enabled     string              `json:"enabled"`
	Vars        []VarSetItemRequest `json:"vars"`
}

// VarSetEditRequest 编辑变量集
type VarSetEditRequest struct {
	Id          int                 `json:"id" binding:"required"`
	Name        string              `json:"name" binding:"required"`
	Description string              `json:"description"`
	Enabled     string              `json:"enabled"`
	Vars        []VarSetItemRequest `json:"vars"`
}

// VarSetToggleRequest 启停变量集
type VarSetToggleRequest struct {
	Id      int    `json:"id" binding:"required"`
	Enabled string `json:"enabled"`
}

// BindingPageRequest 配置项分页
type BindingPageRequest struct {
	PageNum    int    `json:"pageNum"`
	PageSize   int    `json:"pageSize"`
	Keyword    string `json:"keyword"`
	TemplateId int    `json:"templateId"`
	Enabled    string `json:"enabled"`
}

// BindingSaveRequest 新增/编辑配置项
type BindingSaveRequest struct {
	Id            int    `json:"id"`
	Name          string `json:"name" binding:"required"`
	TemplateId    int    `json:"templateId" binding:"required"`
	VarSetId      int    `json:"varSetId"`
	TargetType    string `json:"targetType"`
	TargetIds     []int  `json:"targetIds"`
	RemotePath    string `json:"remotePath" binding:"required"`
	FileMode      string `json:"fileMode"`
	FileOwner     string `json:"fileOwner"`
	FileGroup     string `json:"fileGroup"`
	UseSudo       string `json:"useSudo"`
	BackupEnabled string `json:"backupEnabled"`
	BackupKeep    int    `json:"backupKeep"`
	ValidateCmd   string `json:"validateCmd"`
	ReloadCmd     string `json:"reloadCmd"`
	Timeout       int    `json:"timeout"`
	Description   string `json:"description"`
	Enabled       string `json:"enabled"`
}

// BindingToggleRequest 启停配置项
type BindingToggleRequest struct {
	Id      int    `json:"id" binding:"required"`
	Enabled string `json:"enabled"`
}

// DeployPreviewRequest 下发预览（配置项模式或临时模式）
type DeployPreviewRequest struct {
	BindingId     int               `json:"bindingId"`
	TemplateId    int               `json:"templateId"`
	VarSetId      int               `json:"varSetId"`
	TargetType    string            `json:"targetType"`
	TargetIds     []int             `json:"targetIds"`
	RemotePath    string            `json:"remotePath"`
	FileMode      string            `json:"fileMode"`
	FileOwner     string            `json:"fileOwner"`
	FileGroup     string            `json:"fileGroup"`
	UseSudo       string            `json:"useSudo"`
	BackupEnabled string            `json:"backupEnabled"`
	BackupKeep    int               `json:"backupKeep"`
	ValidateCmd   string            `json:"validateCmd"`
	ReloadCmd     string            `json:"reloadCmd"`
	Timeout       int               `json:"timeout"`
	Overrides     map[string]string `json:"overrides"`
	TicketId      int               `json:"ticketId"`
}

// DeployConfirmRequest 确认下发
type DeployConfirmRequest struct {
	TaskId int `json:"taskId" binding:"required"`
}

// DeployPageRequest 下发记录分页
type DeployPageRequest struct {
	PageNum    int    `json:"pageNum"`
	PageSize   int    `json:"pageSize"`
	Status     string `json:"status"`
	Action     string `json:"action"`
	TemplateId int    `json:"templateId"`
	BindingId  int    `json:"bindingId"`
	Keyword    string `json:"keyword"`
	StartAt    int64  `json:"startAt"`
	EndAt      int64  `json:"endAt"`
}

// DeployRollbackRequest 手工回滚
type DeployRollbackRequest struct {
	TaskId  int    `json:"taskId" binding:"required"`
	Comment string `json:"comment"`
}

// AnsiblePageRequest Playbook 分页
type AnsiblePageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	Keyword  string `json:"keyword"`
	Enabled  string `json:"enabled"`
}

// AnsibleAddRequest 新增 Playbook（创建 + 版本 1）
type AnsibleAddRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Enabled     string `json:"enabled"`
	Content     string `json:"content" binding:"required"`
	DefaultVars string `json:"defaultVars"`
	Remark      string `json:"remark" binding:"required"`
}

// AnsibleEditRequest 编辑 Playbook 元数据
type AnsibleEditRequest struct {
	Id          int    `json:"id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Enabled     string `json:"enabled"`
}

// AnsibleDetailRequest Playbook 详情
type AnsibleDetailRequest struct {
	Id        int `json:"id" binding:"required"`
	VersionId int `json:"versionId"`
}

// AnsibleVersionSaveRequest 保存 Playbook 不可变新版本
type AnsibleVersionSaveRequest struct {
	PlaybookId  int    `json:"playbookId" binding:"required"`
	Content     string `json:"content" binding:"required"`
	DefaultVars string `json:"defaultVars"`
	Remark      string `json:"remark" binding:"required"`
}

// AnsibleVersionDetailRequest 版本详情
type AnsibleVersionDetailRequest struct {
	PlaybookId int `json:"playbookId" binding:"required"`
	VersionId  int `json:"versionId" binding:"required"`
}

// AnsibleVersionListRequest 版本列表
type AnsibleVersionListRequest struct {
	PlaybookId int `json:"playbookId" binding:"required"`
}

// AnsibleVersionDiffRequest 版本对比
type AnsibleVersionDiffRequest struct {
	PlaybookId    int `json:"playbookId" binding:"required"`
	FromVersionId int `json:"fromVersionId" binding:"required"`
	ToVersionId   int `json:"toVersionId" binding:"required"`
}

// AnsiblePublishRequest 发布/回滚 Playbook 版本
type AnsiblePublishRequest struct {
	PlaybookId int    `json:"playbookId" binding:"required"`
	VersionId  int    `json:"versionId" binding:"required"`
	Remark     string `json:"remark"`
}

// AnsibleExecuteRequest 执行预览与执行共用入参
type AnsibleExecuteRequest struct {
	PlaybookId int            `json:"playbookId" binding:"required"`
	VersionId  int            `json:"versionId"`
	TargetType string         `json:"targetType"`
	TargetIds  []int          `json:"targetIds"`
	VarSetId   int            `json:"varSetId"`
	ExtraVars  map[string]any `json:"extraVars"`
	CheckMode  string         `json:"checkMode"`
	Timeout    int            `json:"timeout"`
	TicketId   int            `json:"ticketId"`
}

// AnsibleRunPageRequest 执行记录分页
type AnsibleRunPageRequest struct {
	PageNum    int    `json:"pageNum"`
	PageSize   int    `json:"pageSize"`
	Status     string `json:"status"`
	PlaybookId int    `json:"playbookId"`
	CheckMode  string `json:"checkMode"`
	Keyword    string `json:"keyword"`
	StartAt    int64  `json:"startAt"`
	EndAt      int64  `json:"endAt"`
}
