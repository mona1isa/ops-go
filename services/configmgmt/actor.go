package configmgmt

// Actor 操作人身份：由 gin.Context 的 userId/userName 构造，绝不信任请求体中的身份字段。
type Actor struct {
	UserId       int
	UserName     string
	IsSuperAdmin bool // 用户 ID == 1
}
