package logs

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/zhany/ops-go/models"
)

// 审计类日志默认保留天数：与登录日志一致，等保 2.0 要求审计记录保留不少于 6 个月。
const defaultAuditLogRetentionDays = 180

// AuditLogCleanupService 审计类表保留期清理。
// 仅按 created_at 删除过期行，按主键分批（PG/MySQL 通用：先 Pluck id 再 DELETE ... IN）。
// 环境变量 AUDIT_LOG_RETENTION_DAYS <= 0 时关闭清理（永久保留）。
type AuditLogCleanupService struct {
	RetentionDays int
	Interval      time.Duration
}

// auditLogTable 一张待清理的审计表：模型 + 可读名称（用于日志）。
type auditLogTable struct {
	name  string
	model any
}

// auditLogTables 只增不删的审计表清单（系统审计日志、高危指令拦截、SQL 执行审计、
// 告警事件、告警通知记录）。会话录像由 RecordingCleanupService 单独处理。
var auditLogTables = []auditLogTable{
	{name: "系统操作日志(sys_log)", model: &models.SysLog{}},
	{name: "高危指令拦截日志(ops_command_block_log)", model: &models.OpsCommandBlockLog{}},
	{name: "SQL 执行审计日志(ops_db_query_log)", model: &models.OpsDbQueryLog{}},
	{name: "告警事件(ops_monitor_alert_event)", model: &models.OpsMonitorAlertEvent{}},
	{name: "告警通知记录(ops_monitor_notify_log)", model: &models.OpsMonitorNotifyLog{}},
}

// NewAuditLogCleanupService 读取 AUDIT_LOG_RETENTION_DAYS，<=0 表示永久保留。
func NewAuditLogCleanupService() *AuditLogCleanupService {
	days := defaultAuditLogRetentionDays
	if val := os.Getenv("AUDIT_LOG_RETENTION_DAYS"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			days = parsed
		} else {
			log.Printf("AUDIT_LOG_RETENTION_DAYS 不是合法整数，按默认 %d 天保留: %s", days, val)
		}
	}
	return &AuditLogCleanupService{RetentionDays: days, Interval: 24 * time.Hour}
}

func (s *AuditLogCleanupService) Start() {
	if s.RetentionDays <= 0 {
		log.Printf("审计日志清理已关闭（AUDIT_LOG_RETENTION_DAYS=%d，永久保留）", s.RetentionDays)
		return
	}
	log.Printf("审计日志清理服务已启动，保留 %d 天，检查间隔 %v", s.RetentionDays, s.Interval)

	// 首次延迟执行，避开启动期的 AutoMigrate 与菜单种子写入
	time.Sleep(2 * time.Minute)
	s.cleanAll()

	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()
	for range ticker.C {
		s.cleanAll()
	}
}

func (s *AuditLogCleanupService) cleanAll() {
	for _, table := range auditLogTables {
		s.cleanTable(table)
	}
}

func (s *AuditLogCleanupService) cleanTable(table auditLogTable) {
	cutoff := time.Now().AddDate(0, 0, -s.RetentionDays)
	deleted := 0
	for {
		var ids []int64
		if err := models.DB.Model(table.model).
			Where("created_at < ?", cutoff).
			Order("id asc").Limit(deleteBatch).
			Pluck("id", &ids).Error; err != nil {
			log.Printf("查询过期%s失败: %v", table.name, err)
			return
		}
		if len(ids) == 0 {
			break
		}
		result := models.DB.Where("id IN ?", ids).Delete(table.model)
		if result.Error != nil {
			log.Printf("删除过期%s失败: %v", table.name, result.Error)
			return
		}
		deleted += int(result.RowsAffected)
		if len(ids) < deleteBatch {
			break
		}
	}
	if deleted > 0 {
		log.Printf("审计日志清理完成：%s 截止 %s，删除 %d 条", table.name, cutoff.Format("2006-01-02 15:04:05"), deleted)
	}
}
