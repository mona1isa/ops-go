package logs

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/zhany/ops-go/models"
)

// 登录日志默认保留天数：等保 2.0 要求审计记录保留不少于 6 个月
const defaultLoginLogRetentionDays = 180

// LoginLogCleanupService 登录日志保留期清理，与审计录像清理同构：
// 每天检查一次，按主键分批删除，避免大表一次性 DELETE 长时间持锁。
type LoginLogCleanupService struct {
	RetentionDays int
	Interval      time.Duration
}

// NewLoginLogCleanupService 读取 LOGIN_LOG_RETENTION_DAYS，0 或负数表示永久保留、不清理
func NewLoginLogCleanupService() *LoginLogCleanupService {
	days := defaultLoginLogRetentionDays
	if val := os.Getenv("LOGIN_LOG_RETENTION_DAYS"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			days = parsed
		} else {
			log.Printf("LOGIN_LOG_RETENTION_DAYS 不是合法整数，按默认 %d 天保留: %s", days, val)
		}
	}
	return &LoginLogCleanupService{RetentionDays: days, Interval: 24 * time.Hour}
}

func (s *LoginLogCleanupService) Start() {
	if s.RetentionDays <= 0 {
		log.Printf("登录日志清理已关闭（LOGIN_LOG_RETENTION_DAYS=%d，永久保留）", s.RetentionDays)
		return
	}
	log.Printf("登录日志清理服务已启动，保留 %d 天，检查间隔 %v", s.RetentionDays, s.Interval)

	// 首次延迟执行，避开启动期的 AutoMigrate 与菜单种子写入
	time.Sleep(time.Minute)
	s.clean()

	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()
	for range ticker.C {
		s.clean()
	}
}

// deleteBatch 每批删除的行数
const deleteBatch = 5000

func (s *LoginLogCleanupService) clean() {
	cutoff := time.Now().AddDate(0, 0, -s.RetentionDays)
	deleted := 0
	for {
		var ids []uint64
		if err := models.DB.Model(&models.SysLoginLog{}).
			Where("created_at < ?", cutoff).
			Order("id asc").Limit(deleteBatch).
			Pluck("id", &ids).Error; err != nil {
			log.Printf("查询过期登录日志失败: %v", err)
			return
		}
		if len(ids) == 0 {
			break
		}
		result := models.DB.Where("id IN ?", ids).Delete(&models.SysLoginLog{})
		if result.Error != nil {
			log.Printf("删除过期登录日志失败: %v", result.Error)
			return
		}
		deleted += int(result.RowsAffected)
		if len(ids) < deleteBatch {
			break
		}
	}
	if deleted > 0 {
		log.Printf("登录日志清理完成：截止 %s，删除 %d 条", cutoff.Format("2006-01-02 15:04:05"), deleted)
	}
}
