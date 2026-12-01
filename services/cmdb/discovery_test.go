package cmdb

import (
	"strings"
	"testing"

	"github.com/zhany/ops-go/models"
)

func TestParseFingerprint(t *testing.T) {
	output := "hostname=web01\ncpu=8\nmem_mb=16384\nos=Linux\nip=10.0.0.5\narch=x86_64\nunknown=unknown\n"
	got := parseFingerprint(output)
	if got["hostname"] != "web01" || got["cpu"] != "8" || got["mem_mb"] != "16384" {
		t.Fatalf("指纹解析失败: %+v", got)
	}
	if _, ok := got["unknown"]; ok {
		t.Fatal("unknown 值应被忽略")
	}
	if len(parseFingerprint("garbage\n\n=novalue")) != 0 {
		t.Fatal("无 key=value 的输出应返回空映射")
	}
}

func TestMapSysObjectIDToModelType(t *testing.T) {
	tests := map[string]string{
		".1.3.6.1.4.1.9.1.1234":     models.CmdbModelNetwork,
		".1.3.6.1.4.1.2011.2.3":     models.CmdbModelNetwork,
		".1.3.6.1.4.1.8072.3.2.10":  models.CmdbModelServer,
		".1.3.6.1.4.1.99999.1.2":    models.CmdbModelNetwork,
	}
	for oid, want := range tests {
		if got := mapSysObjectIDToModelType(oid); got != want {
			t.Fatalf("mapSysObjectIDToModelType(%q) = %q, 期望 %q", oid, got, want)
		}
	}
}

func TestGuessModelType(t *testing.T) {
	if got := guessModelType([]int{22, 80}); got != models.CmdbModelServer {
		t.Fatalf("22/80 应推测为服务器，实际 %q", got)
	}
	if got := guessModelType([]int{3306}); got != models.CmdbModelDatabase {
		t.Fatalf("3306 应推测为数据库，实际 %q", got)
	}
	if got := guessModelType([]int{161}); got != models.CmdbModelNetwork {
		t.Fatalf("161 应推测为网络设备，实际 %q", got)
	}
}

func TestDedupFindings(t *testing.T) {
	findings := []DiscoveryFinding{
		{Ip: "10.0.0.1", Name: "a"},
		{Ip: "10.0.0.2", Name: "b"},
		{Ip: "10.0.0.1", Name: "a-dup"},
		{Ip: "", Name: "empty"},
	}
	got := dedupFindings(findings)
	if len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" {
		t.Fatalf("应按 IP 去重并保序，实际 %+v", got)
	}
}

func TestMaskDiscoveryConfig(t *testing.T) {
	config := `{"targets":["192.168.1.1"],"community":"public","password":"secret"}`
	masked := maskDiscoveryConfig(config)
	if strings.Contains(masked, "public") || strings.Contains(masked, "secret") {
		t.Fatalf("敏感字段未掩码: %s", masked)
	}
	if !strings.Contains(masked, "******") {
		t.Fatalf("掩码结果应包含 ******: %s", masked)
	}
	if !strings.Contains(masked, "192.168.1.1") {
		t.Fatalf("非敏感字段应保留: %s", masked)
	}
	if got := maskDiscoveryConfig(""); got != "" {
		t.Fatalf("空配置应保持为空: %q", got)
	}
}

func TestJoinDiscoverErrors(t *testing.T) {
	if err := joinDiscoverErrors(nil); err != nil {
		t.Fatalf("空错误列表应返回 nil: %v", err)
	}
	err := joinDiscoverErrors([]string{"主机A失败", "主机B失败"})
	if err == nil || !strings.Contains(err.Error(), "主机A失败") || !strings.Contains(err.Error(), "主机B失败") {
		t.Fatalf("错误应拼接: %v", err)
	}
}

func TestTruncateDiscoveryText(t *testing.T) {
	if got := truncateDiscoveryText("a\nb\r\nc", 20); got != "a b  c" {
		t.Fatalf("换行未替换为空格: %q", got)
	}
	if got := truncateDiscoveryText(strings.Repeat("x", 100), 10); len(got) != 10 {
		t.Fatalf("应截断到 10 字符，实际 %d", len(got))
	}
}
