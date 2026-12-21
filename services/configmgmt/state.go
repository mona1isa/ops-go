package configmgmt

// 下发任务状态
const (
	DeployStatusPreview     = "preview"
	DeployStatusRunning     = "running"
	DeployStatusSuccess     = "success"
	DeployStatusPartialFail = "partial_fail"
	DeployStatusFailed      = "failed"
	DeployStatusCancelled   = "cancelled"
)

// 下发动作
const (
	DeployActionDeploy   = "deploy"
	DeployActionRollback = "rollback"
)

// 主机下发状态 / 阶段
const (
	HostDeployPending = "pending"
	HostDeployRunning = "running"
	HostDeploySuccess = "success"
	HostDeployFailed  = "failed"

	StagePrepare  = "prepare"
	StageRender   = "render"
	StageConnect  = "connect"
	StageBackup   = "backup"
	StageWrite    = "write"
	StageReplace  = "replace"
	StageValidate = "validate"
	StageReload   = "reload"
	StageDone     = "done"
	StageRollback = "rollback"
)

// Ansible 执行状态
const (
	AnsibleRunPending   = "pending"
	AnsibleRunRunning   = "running"
	AnsibleRunSuccess   = "success"
	AnsibleRunFailed    = "failed"
	AnsibleRunTimeout   = "timeout"
	AnsibleRunCancelled = "cancelled"
)

// 版本变更动作
const (
	ChangeActionPublish  = "publish"
	ChangeActionRollback = "rollback"
)

// 目标类型
const (
	TargetTypeHost  = "host"
	TargetTypeGroup = "group"
)

// 变量来源
const (
	VarSourceDefault  = "default"
	VarSourceVarSet   = "varset"
	VarSourceOverride = "override"
	VarSourceHost     = "host"
	VarSourceUnset    = "unset"
)

// 变量类型
const (
	VarTypeString = "string"
	VarTypeNumber = "number"
	VarTypeBool   = "bool"
)

// 限制常量（设计 11.1 / 14.1）
const (
	MaxTemplateContentBytes = 256 * 1024
	MaxPlaybookContentBytes = 256 * 1024
	MaxDefaultVarsBytes     = 32 * 1024
	MaxVarDefs              = 200
	MaxVarValueBytes        = 4 * 1024
	MaxOverrides            = 100
	MaxOverridesBytes       = 64 * 1024
	MaxExtraVars            = 100
	MaxExtraVarsBytes       = 64 * 1024
	MaxDiffLines            = 10000
	MaxRemarkRunes          = 500
	AnsibleOutputLimit      = 256 * 1024
	HostOutputLimit         = 16 * 1024
	DeployMaxConcurrent     = 10
	AnsibleMaxConcurrent    = 4
	AnsibleDefaultTimeout   = 300
	AnsibleMinTimeout       = 10
	AnsibleMaxTimeout       = 3600
	DeployMinTimeout        = 5
	DeployMaxTimeout        = 3600
)

// ValidFlag 是否合法 '0'/'1' 标志
func ValidFlag(v string) bool {
	return v == "0" || v == "1"
}

// FlagBool '1' -> true
func FlagBool(v string) bool {
	return v == "1"
}

// BoolFlag bool -> '1'/'0'
func BoolFlag(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
