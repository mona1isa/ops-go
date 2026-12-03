package instance

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

func setupReaperTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&models.OpsSessionRecord{}); err != nil {
		t.Fatalf("迁移测试表失败: %v", err)
	}
	models.DB = db
}

func TestGhostSessionReaperReapsStaleOnly(t *testing.T) {
	setupReaperTestDB(t)
	now := time.Now()

	stale := models.OpsSessionRecord{
		SessionID: "stale-session", UserID: 1, InstanceID: 1,
		StartTime: now.Add(-2 * time.Hour), Status: models.SessionStatusActive,
	}
	fresh := models.OpsSessionRecord{
		SessionID: "fresh-session", UserID: 1, InstanceID: 1,
		StartTime: now.Add(-5 * time.Minute), Status: models.SessionStatusActive,
	}
	completed := models.OpsSessionRecord{
		SessionID: "completed-session", UserID: 1, InstanceID: 1,
		StartTime: now.Add(-2 * time.Hour), Status: models.SessionStatusCompleted,
	}
	if err := models.DB.Create(&stale).Error; err != nil {
		t.Fatal(err)
	}
	if err := models.DB.Create(&fresh).Error; err != nil {
		t.Fatal(err)
	}
	if err := models.DB.Create(&completed).Error; err != nil {
		t.Fatal(err)
	}

	// 把 stale 的 updated_at 手动设置为 2 小时前（GORM Create 会写入当前时间）
	if err := models.DB.Model(&models.OpsSessionRecord{}).
		Where("session_id = ?", stale.SessionID).
		Update("updated_at", now.Add(-2*time.Hour)).Error; err != nil {
		t.Fatal(err)
	}

	reaper := &GhostSessionReaper{Timeout: 30 * time.Minute}
	reaped := reaper.Reap()
	if len(reaped) != 1 || reaped[0] != stale.SessionID {
		t.Fatalf("期望只清理 1 个幽灵会话，实际: %v", reaped)
	}

	var gotStale, gotFresh, gotCompleted models.OpsSessionRecord
	models.DB.Where("session_id = ?", stale.SessionID).First(&gotStale)
	models.DB.Where("session_id = ?", fresh.SessionID).First(&gotFresh)
	models.DB.Where("session_id = ?", completed.SessionID).First(&gotCompleted)

	if gotStale.Status != models.SessionStatusAborted {
		t.Errorf("幽灵会话应被标记为异常中断，实际状态 %d", gotStale.Status)
	}
	if gotFresh.Status != models.SessionStatusActive {
		t.Errorf("健康会话不应被清理，实际状态 %d", gotFresh.Status)
	}
	if gotCompleted.Status != models.SessionStatusCompleted {
		t.Errorf("已结束会话不应被改动，实际状态 %d", gotCompleted.Status)
	}
}
