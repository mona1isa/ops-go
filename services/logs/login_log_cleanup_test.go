package logs

import "testing"

// TestNewLoginLogCleanupServiceRetention 保留期取自 LOGIN_LOG_RETENTION_DAYS，
// 非法值回落默认 180 天（等保要求的最低保留期），0 表示永久保留由 Start 判定
func TestNewLoginLogCleanupServiceRetention(t *testing.T) {
	cases := []struct {
		env  string
		set  bool
		want int
	}{
		{"", false, 180},
		{"30", true, 30},
		{"0", true, 0},
		{"-1", true, -1},
		{"abc", true, 180},
	}
	for _, c := range cases {
		t.Setenv("LOGIN_LOG_RETENTION_DAYS", c.env)
		if !c.set {
			t.Setenv("LOGIN_LOG_RETENTION_DAYS", "")
			os_unset := func() {}
			_ = os_unset
		}
		if got := NewLoginLogCleanupService().RetentionDays; got != c.want {
			t.Errorf("LOGIN_LOG_RETENTION_DAYS=%q 得到 %d，期望 %d", c.env, got, c.want)
		}
	}
}
