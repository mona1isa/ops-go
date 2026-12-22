package instance

import (
	"strings"
	"testing"
	"time"
)

func TestReconstructCommands(t *testing.T) {
	started := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	events := []castEvent{
		{Time: 1.0, Type: "o", Data: "echo hel"},
		{Time: 1.2, Type: "o", Data: "lo\r\n"},
		{Time: 2.0, Type: "o", Data: "rm -rf /tmp/x\r\n"},
		{Time: 3.0, Type: "o", Data: "cat /etc/passw\b\r\n"}, // 退格删掉最后一个 w
		{Time: 4.0, Type: "o", Data: "\x1b[32mgrep -rn secret\x1b[0m\r\n"},
		{Time: 5.0, Type: "o", Data: "whoami"}, // 未以回车结束
	}
	cmds := ReconstructCommands(events, started)
	if len(cmds) != 5 {
		t.Fatalf("命令数=%d，期望 5：%+v", len(cmds), cmds)
	}
	want := []string{"echo hello", "rm -rf /tmp/x", "cat /etc/pass", "grep -rn secret", "whoami"}
	for i, c := range cmds {
		if c.Command != want[i] {
			t.Errorf("第 %d 条命令=%q，期望 %q", i, c.Command, want[i])
		}
	}
	if cmds[0].At.IsZero() || cmds[0].At.Before(started) {
		t.Fatalf("命令时间异常：%v", cmds[0].At)
	}
}

func TestParseCastEvents(t *testing.T) {
	content := `{"version": 2, "width": 80, "height": 24}
[1.0, "o", "ls -la\r\n"]
[2.0, "o", "echo hi\r\n"]
not-a-json-line
[3, "o", "pwd\r\n"]
`
	events, err := ParseCastEvents(strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("事件数=%d，期望 3（跳过 header 与坏行）：%+v", len(events), events)
	}
	if events[0].Data != "ls -la\r\n" || events[2].Data != "pwd\r\n" {
		t.Fatalf("事件解析异常：%+v", events)
	}
}
