package instance

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/zhany/ops-go/models"
)

// GhostSessionReaper 定时巡检"幽灵会话"：数据库标记为进行中(status=1)，
// 但 TCP/WebSocket 连接已异常断开、没有走正常关闭流程的会话。
// 这类会话会让会话录像页的"进行中"统计永久多算一个。
type GhostSessionReaper struct {
	// 超过该时长没有更新的进行中会话判定为幽灵会话
	Timeout time.Duration
	// 巡检间隔
	Interval time.Duration
	// 判断"卡住"用 updated_at：正常会话即使长期无输入，ReadJSON 断开时也会更新该字段，
	// 因此用 updated_at 而不是 start_time 能避免误杀长期挂机但连接健康的会话。
}

// NewGhostSessionReaper 从环境变量读取配置，默认 30 分钟超时、1 分钟巡检一次
func NewGhostSessionReaper() *GhostSessionReaper {
	timeoutMinutes := 30
	if val := os.Getenv("GHOST_SESSION_TIMEOUT_MINUTES"); val != "" {
		if minutes, err := strconv.Atoi(val); err == nil && minutes > 0 {
			timeoutMinutes = minutes
		}
	}
	intervalMinutes := 1
	if val := os.Getenv("GHOST_SESSION_REAPER_INTERVAL_MINUTES"); val != "" {
		if minutes, err := strconv.Atoi(val); err == nil && minutes > 0 {
			intervalMinutes = minutes
		}
	}

	return &GhostSessionReaper{
		Timeout:  time.Duration(timeoutMinutes) * time.Minute,
		Interval: time.Duration(intervalMinutes) * time.Minute,
	}
}

// Start 启动巡检定时任务（阻塞）
func (r *GhostSessionReaper) Start() {
	log.Printf("幽灵会话巡检服务已启动，超时阈值: %v，巡检间隔: %v", r.Timeout, r.Interval)
	// 启动后先巡检一次，清理进程重启前遗留的幽灵会话
	r.Reap()

	ticker := time.NewTicker(r.Interval)
	defer ticker.Stop()
	for range ticker.C {
		r.Reap()
	}
}

// Reap 执行一次巡检，把所有长时间未更新的进行中会话标记为异常中断。
// 返回被清理的会话 ID 列表，便于测试与调用方确认。
func (r *GhostSessionReaper) Reap() []string {
	cutoff := time.Now().Add(-r.Timeout)

	var stale []models.OpsSessionRecord
	if err := models.DB.Where("status = ? AND updated_at < ?", models.SessionStatusActive, cutoff).
		Find(&stale).Error; err != nil {
		log.Printf("查询幽灵会话失败: %v", err)
		return nil
	}

	reaped := make([]string, 0, len(stale))
	for _, record := range stale {
		now := time.Now()
		duration := int(now.Sub(record.StartTime).Seconds())
		if duration < 0 {
			duration = 0
		}
		updates := map[string]interface{}{
			"end_time": &now,
			"duration": duration,
			"status":   models.SessionStatusAborted,
		}
		// 带 status 条件更新，避免与正常关闭路径竞态：
		// 若会话已被正常关闭（status 已不是 1），这里不会覆盖它。
		result := models.DB.Model(&models.OpsSessionRecord{}).
			Where("id = ? AND status = ?", record.ID, models.SessionStatusActive).
			Updates(updates)
		if result.Error != nil {
			log.Printf("清理幽灵会话失败 [%s]: %v", record.SessionID, result.Error)
			continue
		}
		if result.RowsAffected == 0 {
			continue
		}
		reaped = append(reaped, record.SessionID)
		log.Printf("幽灵会话已自动结束: %s (用户=%d, 主机=%s, 开始于=%s)",
			record.SessionID, record.UserID, record.InstanceName, record.StartTime.Format("2006-01-02 15:04:05"))
	}

	if len(reaped) > 0 {
		log.Printf("本轮巡检清理了 %d 个幽灵会话", len(reaped))
	}
	return reaped
}
