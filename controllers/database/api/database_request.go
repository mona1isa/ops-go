package api

// 数据库运维模块请求参数。ID 通过请求体传递，保持静态路径以适配 Casbin 精确匹配。

// DbPageRequest 实例分页查询
type DbPageRequest struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Enabled  string `json:"enabled"`
}

// DbInstanceRequest 实例新增/编辑
type DbInstanceRequest struct {
	Id       int    `json:"id"`
	Name     string `json:"name" binding:"required"`
	Type     string `json:"type" binding:"required"`
	Host     string `json:"host" binding:"required"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password"`
	Options  string `json:"options"`
	Enabled  string `json:"enabled"`
	Remark   string `json:"remark"`
}

// DbIdRequest 实例删除/启停/测试连接
type DbIdRequest struct {
	Id      int    `json:"id" binding:"required"`
	Enabled string `json:"enabled"`
}

// DbExecuteRequest SQL/Redis 命令执行
type DbExecuteRequest struct {
	InstanceId int    `json:"instanceId" binding:"required"`
	Sql        string `json:"sql" binding:"required"`
	AllowWrite bool   `json:"allowWrite"`
	Database   string `json:"database"` // 前端维护的当前库，非空时覆盖实例配置的库名
}

// DbLogPageRequest 查询历史分页
type DbLogPageRequest struct {
	PageNum    int    `json:"pageNum"`
	PageSize   int    `json:"pageSize"`
	InstanceId int    `json:"instanceId"`
	Success    string `json:"success"`
	Keyword    string `json:"keyword"`
}

// BackupPolicyPageRequest 备份策略分页查询
type BackupPolicyPageRequest struct {
	PageNum    int    `json:"pageNum"`
	PageSize   int    `json:"pageSize"`
	InstanceId int    `json:"instanceId"`
	Enabled    string `json:"enabled"`
}

// BackupPolicyRequest 备份策略新增/编辑
type BackupPolicyRequest struct {
	Id          int    `json:"id"`
	InstanceId  int    `json:"instanceId" binding:"required"`
	IntervalSec int    `json:"intervalSec" binding:"required"`
	RetainDays  int    `json:"retainDays" binding:"required"`
	Enabled     string `json:"enabled"`
	Remark      string `json:"remark"`
}

// BackupPolicyIdRequest 备份策略删除/启停
type BackupPolicyIdRequest struct {
	Id      int    `json:"id" binding:"required"`
	Enabled string `json:"enabled"`
}

// BackupRecordPageRequest 备份记录分页查询
type BackupRecordPageRequest struct {
	PageNum    int `json:"pageNum"`
	PageSize   int `json:"pageSize"`
	InstanceId int `json:"instanceId"`
}

// BackupRecordIdRequest 备份记录删除/下载/恢复预览
type BackupRecordIdRequest struct {
	Id int `json:"id" binding:"required"`
}

// BackupRunRequest 立即执行备份
type BackupRunRequest struct {
	InstanceId int `json:"instanceId" binding:"required"`
}

// MetricCurrentRequest 最新指标查询
type MetricCurrentRequest struct {
	InstanceId int `json:"instanceId"`
}

// MetricHistoryRequest 指标历史查询
type MetricHistoryRequest struct {
	InstanceId int   `json:"instanceId" binding:"required"`
	StartAt    int64 `json:"startAt"`
	EndAt      int64 `json:"endAt"`
	Limit      int   `json:"limit"`
}
