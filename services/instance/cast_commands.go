package instance

import (
	"bufio"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"time"
)

// CastCommand 从 asciinema v2 录像中还原出的一条用户输入命令。
type CastCommand struct {
	SessionID string    `json:"sessionId"`
	Time      float64   `json:"time"`    // 相对会话开始时间（秒）
	At        time.Time `json:"at"`      // 会话开始时间 + 相对时间，便于展示
	Command   string    `json:"command"` // 已还原的命令行（含可打印字符）
}

// castEvent asciinema v2 事件行：[time, "o"|"i"|"r", "data"]
// 本项目录像只写 "o"（stdout/用户输入回显），"i" 为输入事件，也一并纳入解析。
type castEvent struct {
	Time float64
	Type string
	Data string
}

// ansiEscapePattern 匹配 ANSI CSI/OSC/单字符转义序列，还原命令时剔除。
var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*(\x07|\x1b\\)|\x1b[@-Z\\-_]`)

// ParseCastEvents 解析 asciinema v2 文本：首行为 header（忽略），其余为事件行。
// 容错：跳过无法解析的行，不因单行损坏中断整段录像。
func ParseCastEvents(r io.Reader) ([]castEvent, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	events := make([]castEvent, 0)
	first := true
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if first {
			first = false
			var header map[string]any
			if json.Unmarshal([]byte(line), &header) == nil {
				continue // 合法 header，跳过
			}
			// 首行不是 header，也当作事件尝试解析
		}
		var arr []json.RawMessage
		if err := json.Unmarshal([]byte(line), &arr); err != nil || len(arr) < 3 {
			continue
		}
		var t float64
		if json.Unmarshal(arr[0], &t) != nil {
			continue
		}
		var typ string
		if json.Unmarshal(arr[1], &typ) != nil {
			continue
		}
		var data string
		if json.Unmarshal(arr[2], &data) != nil {
			continue
		}
		events = append(events, castEvent{Time: t, Type: typ, Data: data})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

// ReconstructCommands 从事件流还原用户输入的命令行。
// 规则：仅处理 "o"/"i" 事件；遇到 \r（回车）视为一条命令结束；
// \b（退格）删除上一个字符；\n 保留为可打印字符但通常不出现于行输入；
// 剔除 ANSI 转义序列；忽略控制字符（除 \r、\b、\n、\t）。
func ReconstructCommands(events []castEvent, startedAt time.Time) []CastCommand {
	out := make([]CastCommand, 0)
	var line strings.Builder
	var lineTime float64
	flush := func(t float64) {
		cmd := strings.TrimRight(line.String(), "\r\n")
		if strings.TrimSpace(cmd) != "" {
			at := startedAt
			if !startedAt.IsZero() {
				at = startedAt.Add(time.Duration(t * float64(time.Second)))
			}
			out = append(out, CastCommand{Time: t, At: at, Command: cmd})
		}
		line.Reset()
	}
	for _, ev := range events {
		if ev.Type != "o" && ev.Type != "i" {
			continue
		}
		data := ansiEscapePattern.ReplaceAllString(ev.Data, "")
		for _, r := range data {
			switch r {
			case '\r':
				flush(ev.Time)
			case '\b':
				s := line.String()
				if len(s) > 0 {
					// 退格只删除一个字节；UTF-8 多字节字符按 rune 回退
					runes := []rune(s)
					line.Reset()
					line.WriteString(string(runes[:len(runes)-1]))
				}
			case '\n':
				// 换行在终端里通常伴随 \r；此处不强制结束，仅忽略
			case '\t':
				line.WriteRune(' ')
			default:
				if r < 0x20 || r == 0x7f {
					continue // 其他控制字符忽略
				}
				if line.Len() == 0 {
					lineTime = ev.Time
				}
				line.WriteRune(r)
			}
		}
	}
	// 会话结束时未以回车结束的残留输入也算一条
	flush(lineTime)
	return out
}
