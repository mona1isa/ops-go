package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers/database"
)

// DatabaseRouter 数据库运维相关路由。全部为静态 POST 路径，
// 因为 Casbin 的策略匹配是精确相等，带路径参数的路由无法授权给非超管角色。
type DatabaseRouter struct{}

// Setup 注册数据库运维模块路由
func (*DatabaseRouter) Setup(r *gin.RouterGroup) {
	instance := database.DbInstanceController{}
	query := database.DbQueryController{}
	backup := database.DbBackupController{}
	monitor := database.DbMonitorController{}

	group := r.Group("/database")
	{
		group.POST("/instance/page", instance.PageHandler)
		group.POST("/instance/add", instance.AddHandler)
		group.POST("/instance/edit", instance.EditHandler)
		group.POST("/instance/delete", instance.DeleteHandler)
		group.POST("/instance/toggle", instance.ToggleHandler)
		group.POST("/instance/test", instance.TestHandler)
		group.POST("/instance/options", instance.OptionsHandler)

		group.POST("/query/execute", query.ExecuteHandler)
		group.POST("/query/log-page", query.LogPageHandler)

		group.POST("/backup/policy-page", backup.PolicyPageHandler)
		group.POST("/backup/policy-add", backup.PolicyAddHandler)
		group.POST("/backup/policy-edit", backup.PolicyEditHandler)
		group.POST("/backup/policy-delete", backup.PolicyDeleteHandler)
		group.POST("/backup/policy-toggle", backup.PolicyToggleHandler)
		group.POST("/backup/run", backup.RunHandler)
		group.POST("/backup/record-page", backup.RecordPageHandler)
		group.POST("/backup/record-delete", backup.RecordDeleteHandler)
		group.POST("/backup/restore-preview", backup.RestorePreviewHandler)
		group.POST("/backup/download", backup.DownloadHandler)

		group.POST("/monitor/current", monitor.CurrentHandler)
		group.POST("/monitor/history", monitor.HistoryHandler)
	}
}
