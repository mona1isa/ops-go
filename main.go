package main

import (
	"github.com/zhany/ops-go/bastion"
	"github.com/zhany/ops-go/controllers/instance"
	"github.com/zhany/ops-go/routers"
	cmdbService "github.com/zhany/ops-go/services/cmdb"
	configService "github.com/zhany/ops-go/services/configmgmt"
	databaseService "github.com/zhany/ops-go/services/database"
	instanceService "github.com/zhany/ops-go/services/instance"
	logService "github.com/zhany/ops-go/services/logs"
	monitorService "github.com/zhany/ops-go/services/monitor"
	systemService "github.com/zhany/ops-go/services/system"
	ticketService "github.com/zhany/ops-go/services/ticket"
	"log"
	"os"
)

func main() {
	// 注册 WebSocket 会话终止器
	instanceService.RegisterTerminator(instance.GetWebSocketTerminator())

	// 初始化高危指令规则（内置规则入库 + 加载到内存缓存），必须在堡垒机启动前完成，
	// 否则缓存为空，CheckCommand 会放行所有命令
	instanceService.InitDangerousCommands()
	// 启动堡垒机服务
	go bastion.Init()
	// 启动主机健康检查服务
	go instanceService.NewHealthCheckService().Start()
	// 启动审计录像自动清理服务
	go instanceService.NewRecordingCleanupService().Start()
	// 启动幽灵会话巡检服务（清理浏览器直接关闭等异常断开遗留的"进行中"会话）
	go instanceService.NewGhostSessionReaper().Start()
	// 初始化监控告警菜单
	monitorService.InitMonitorMenu()
	// 初始化资产管理菜单
	cmdbService.InitCmdbMenu()
	// 清理上次进程遗留的资产发现任务（goroutine 已随进程消失）
	cmdbService.RecoverOrphanTasks()
	// 初始化数据库运维菜单
	databaseService.InitDatabaseMenu()
	// 启动数据库备份调度与监控采集服务
	go (&databaseService.BackupService{}).StartScheduler()
	go databaseService.NewDbMonitorService().Start()
	// 启动证书/域名到期告警评估服务（扫描资产到期时间，复用监控告警通知链路）
	go cmdbService.NewCertAlertEvaluator().Start()
	// 补齐主机管理批量导入按钮权限
	instanceService.InitInstanceImportMenu()
	// 初始化任务编排菜单与按钮权限（含脚本管理），必须在 SyncRolePolicies 之前
	instanceService.InitTaskMenu()
	// 启动主机指标采集服务
	go monitorService.NewCollectorService().Start()
	// 启动告警规则评估服务
	go monitorService.NewEvaluatorService().Start()
	// 初始化日志中心菜单
	logService.InitLogMenu()
	// 初始化工单模块基础数据（默认流程/内置类型/索引）与菜单权限，必须在 SyncRolePolicies 之前
	ticketService.InitTicketBaseData()
	ticketService.InitTicketMenu()
	// 初始化配置管理菜单与按钮权限，并恢复上次进程遗留的执行中任务，必须在 SyncRolePolicies 之前
	configService.InitConfigMenu()
	configService.RecoverInterruptedTasks()
	// 修正首页统计接口 URL 并补齐页面加载必需的基础接口权限菜单，必须在 SyncRolePolicies 之前
	systemService.InitBaseApiMenus()
	// 按 sys_role_menu 补齐各角色的 Casbin 策略，使种子新增的菜单/按钮对非超管角色立即可用
	systemService.SyncRolePolicies()
	// 启动日志采集服务（SSH 增量拉取 → Loki）
	go logService.NewLogCollectorService().Start()
	// 启动日志告警评估服务
	go logService.NewLogAlertEvaluator().Start()
	// 启动登录日志保留期清理服务（LOGIN_LOG_RETENTION_DAYS，默认 180 天，0 为永久保留）
	go logService.NewLoginLogCleanupService().Start()
	// 启动审计类日志保留期清理服务（AUDIT_LOG_RETENTION_DAYS，默认 180 天，0 为永久保留）
	go logService.NewAuditLogCleanupService().Start()
	// 启动Web服务
	r := routers.Init()
	err := r.Run(":" + os.Getenv("APP_PORT"))
	if err != nil {
		log.Println("服务启动异常：", err)
		return
	}
	log.Println("服务已成功启动.")

}
