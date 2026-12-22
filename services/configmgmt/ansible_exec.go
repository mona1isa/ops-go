package configmgmt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// PlayRecapHost PLAY RECAP 解析结果。
type PlayRecapHost struct {
	Host        string `json:"host"`
	Ok          int    `json:"ok"`
	Changed     int    `json:"changed"`
	Unreachable int    `json:"unreachable"`
	Failed      int    `json:"failed"`
	Skipped     int    `json:"skipped"`
}

// AnsibleTarget inventory 目标（含解密后凭证，仅内存使用）。
type AnsibleTarget struct {
	InstanceId int
	Alias      string
	Name       string
	Ip         string
	Port       int
	User       string
	AuthType   string // key | password
	Password   string // 明文密码（仅写入临时 inventory，绝不入库/日志）
	KeyFile    string // 临时私钥文件路径
}

// InventoryAlias 生成 inventory 主机别名。
func InventoryAlias(instanceId int) string {
	return "host_" + strconv.Itoa(instanceId)
}

// ValidatePlaybookYAML 校验 Playbook：顶层为非空 plays 列表，每个 play 有非空字符串 hosts。
func ValidatePlaybookYAML(content string) error {
	if len(content) > MaxPlaybookContentBytes {
		return fmt.Errorf("Playbook 内容不能超过 %dKB", MaxPlaybookContentBytes/1024)
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("Playbook 内容不能为空")
	}
	var raw any
	if err := yaml.Unmarshal([]byte(content), &raw); err != nil {
		return fmt.Errorf("Playbook YAML 解析失败：%s", err.Error())
	}
	plays, ok := raw.([]any)
	if !ok || len(plays) == 0 {
		return fmt.Errorf("Playbook 必须是非空 YAML 列表（至少 1 个 play）")
	}
	for i, item := range plays {
		play, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("第 %d 个 play 必须是 YAML 映射（键值对象）", i+1)
		}
		hosts, exists := play["hosts"]
		if !exists {
			return fmt.Errorf("第 %d 个 play 缺少 hosts 字段", i+1)
		}
		hs, ok := hosts.(string)
		if !ok || strings.TrimSpace(hs) == "" {
			return fmt.Errorf("第 %d 个 play 的 hosts 必须是非空字符串", i+1)
		}
	}
	return nil
}

// ParseDefaultVars 解析并校验 Playbook default_vars JSON（非敏感简单值）。
func ParseDefaultVars(raw string) (map[string]any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return map[string]any{}, nil
	}
	if len(raw) > MaxDefaultVarsBytes {
		return nil, fmt.Errorf("默认变量不能超过 %dKB", MaxDefaultVarsBytes/1024)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(trimmed), &m); err != nil {
		return nil, fmt.Errorf("默认变量必须是合法的 JSON 对象")
	}
	if m == nil {
		m = map[string]any{}
	}
	if err := ValidateSimpleJSONValue(m); err != nil {
		return nil, fmt.Errorf("默认变量值不合法：%s", err.Error())
	}
	return m, nil
}

// ValidateSimpleJSONValue 仅允许字符串/数字/布尔/null/字符串数组/嵌套对象简单值。
func ValidateSimpleJSONValue(v any) error {
	switch val := v.(type) {
	case nil, string, bool, float64:
		return nil
	case []any:
		for _, item := range val {
			if _, nested := item.(map[string]any); nested {
				return fmt.Errorf("数组元素不支持嵌套对象")
			}
			if err := ValidateSimpleJSONValue(item); err != nil {
				return err
			}
		}
		return nil
	case map[string]any:
		for _, item := range val {
			if err := ValidateSimpleJSONValue(item); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("不支持的 JSON 值类型")
	}
}

// BuildInventoryYAML 生成 YAML inventory（避免 INI 注入；密码/私钥路径由 yaml.v3 安全序列化）。
func BuildInventoryYAML(hosts []AnsibleTarget) ([]byte, error) {
	if len(hosts) == 0 {
		return nil, fmt.Errorf("目标主机不能为空")
	}
	hostMap := make(map[string]any, len(hosts))
	for _, h := range hosts {
		alias := strings.TrimSpace(h.Alias)
		if alias == "" {
			alias = InventoryAlias(h.InstanceId)
		}
		if _, dup := hostMap[alias]; dup {
			return nil, fmt.Errorf("inventory 主机别名重复：%s", alias)
		}
		port := h.Port
		if port <= 0 {
			port = 22
		}
		entry := map[string]any{
			"ansible_host": h.Ip,
			"ansible_port": port,
			"ansible_user": h.User,
		}
		switch h.AuthType {
		case "password":
			entry["ansible_password"] = h.Password
		case "key":
			if h.KeyFile == "" {
				return nil, fmt.Errorf("主机 %s 缺少密钥临时文件路径", alias)
			}
			entry["ansible_ssh_private_key_file"] = h.KeyFile
		default:
			return nil, fmt.Errorf("主机 %s 认证类型不合法：%q", alias, h.AuthType)
		}
		hostMap[alias] = entry
	}
	doc := map[string]any{
		"all": map[string]any{
			"vars": map[string]any{
				"ansible_ssh_common_args": "-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR",
			},
			"hosts": hostMap,
		},
	}
	return yaml.Marshal(doc)
}

// BuildAnsibleArgs 固定顺序生成 ansible-playbook 参数（不透传任意 CLI 参数）。
func BuildAnsibleArgs(invPath, varsPath, playbookPath string, checkMode bool) []string {
	args := []string{"-i", invPath, "-e", "@" + varsPath}
	if checkMode {
		args = append(args, "--check")
	}
	args = append(args, playbookPath)
	return args
}

// MinimalAnsibleEnv 构造最小环境变量集合：不继承 DB_DSN/JWT_SECRET/RSA_PRIVATE_KEY 等。
func MinimalAnsibleEnv(tmpDir string) []string {
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		pathEnv = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
	}
	return []string{
		"PATH=" + pathEnv,
		"HOME=" + tmpDir,
		"TMPDIR=" + tmpDir,
		"LANG=C.UTF-8",
		"PYTHONIOENCODING=utf-8",
		"ANSIBLE_CONFIG=" + filepath.Join(tmpDir, "ansible.cfg"),
		"ANSIBLE_HOST_KEY_CHECKING=False",
		"ANSIBLE_FORCE_COLOR=0",
		"ANSIBLE_NOCOLOR=1",
		"ANSIBLE_RETRY_FILES_ENABLED=False",
		"ANSIBLE_LOCAL_TEMP=" + filepath.Join(tmpDir, ".ansible"),
		"ANSIBLE_REMOTE_TEMP=/tmp/.ansible-ops",
	}
}

var recapKVPattern = regexp.MustCompile(`(\w+)=(\d+)`)

// ParsePlayRecap 从输出中尽力解析 PLAY RECAP 的每主机摘要。
func ParsePlayRecap(output string) []PlayRecapHost {
	out := make([]PlayRecapHost, 0)
	seen := map[string]bool{}
	for _, line := range strings.Split(output, "\n") {
		if !strings.Contains(line, "ok=") || !strings.Contains(line, "changed=") {
			continue
		}
		idx := strings.Index(line, " : ")
		if idx <= 0 {
			continue
		}
		host := strings.TrimSpace(line[:idx])
		if idx2 := strings.IndexByte(host, ' '); idx2 >= 0 {
			host = host[:idx2]
		}
		if host == "" || seen[host] {
			continue
		}
		vals := map[string]int{}
		for _, m := range recapKVPattern.FindAllStringSubmatch(line[idx:], -1) {
			n, err := strconv.Atoi(m[2])
			if err == nil {
				vals[m[1]] = n
			}
		}
		if _, ok := vals["ok"]; !ok {
			continue
		}
		seen[host] = true
		out = append(out, PlayRecapHost{
			Host: host, Ok: vals["ok"], Changed: vals["changed"],
			Unreachable: vals["unreachable"], Failed: vals["failed"], Skipped: vals["skipped"],
		})
	}
	return out
}

// LimitedBuffer 限制最大字节数的输出缓冲（超出丢弃并置 truncated）。
type LimitedBuffer struct {
	buf       bytes.Buffer
	max       int
	truncated bool
}

// NewLimitedBuffer 创建限制缓冲。
func NewLimitedBuffer(max int) *LimitedBuffer {
	if max <= 0 {
		max = AnsibleOutputLimit
	}
	return &LimitedBuffer{max: max}
}

func (b *LimitedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len() >= b.max {
		b.truncated = true
		return len(p), nil
	}
	remain := b.max - b.buf.Len()
	if len(p) > remain {
		b.buf.Write(p[:remain])
		b.truncated = true
		return len(p), nil
	}
	b.buf.Write(p)
	return len(p), nil
}

func (b *LimitedBuffer) String() string { return b.buf.String() }
func (b *LimitedBuffer) Bytes() []byte  { return b.buf.Bytes() }
func (b *LimitedBuffer) Truncated() bool {
	return b.truncated
}

// CommandRunner 进程执行抽象（便于 fakeRunner 单测）。
type CommandRunner interface {
	Run(ctx context.Context, bin string, args []string, env []string, dir string) (output []byte, exitCode int, timedOut bool, err error)
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, bin string, args []string, env []string, dir string) ([]byte, int, bool, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = env
	cmd.Dir = dir
	configureProcessGroup(cmd)
	cmd.Cancel = func() error { return killProcessGroup(cmd) }
	cmd.WaitDelay = 5 * time.Second
	// 缓冲上限设为 limit+1：真实进程输出超过 limit 时多留 1 字节，
	// 让 RunAnsibleCommand 通过 len(output) > AnsibleOutputLimit 识别到截断并标记 truncated。
	// 若缓冲上限恰为 limit，输出被截到正好 limit 字节，截断标记永远无法回传。
	buf := NewLimitedBuffer(AnsibleOutputLimit + 1)
	cmd.Stdout = buf
	cmd.Stderr = buf
	runErr := cmd.Run()
	if cmd.Process != nil && ctx.Err() != nil {
		_ = killProcessGroup(cmd)
	}
	code := 0
	timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			code = exitErr.ExitCode()
			if code < 0 {
				code = -1
			}
		} else if ctx.Err() == nil {
			return buf.Bytes(), -1, timedOut, runErr
		}
	}
	if ctx.Err() != nil {
		return buf.Bytes(), code, timedOut, nil
	}
	return buf.Bytes(), code, timedOut, nil
}

// AnsibleRunResult 单次 Ansible 进程执行结果。
type AnsibleRunResult struct {
	Output    string
	ExitCode  int
	TimedOut  bool
	Cancelled bool
	Truncated bool
	Err       error
}

// RunAnsibleCommand 通过 CommandRunner 执行 ansible-playbook 并归一化超时/取消/截断结果。
func RunAnsibleCommand(ctx context.Context, runner CommandRunner, bin string, args, env []string, dir string) AnsibleRunResult {
	if runner == nil {
		return AnsibleRunResult{Err: errors.New("Ansible 执行器未初始化")}
	}
	output, code, timedOut, err := runner.Run(ctx, bin, args, env, dir)
	res := AnsibleRunResult{ExitCode: code, TimedOut: timedOut, Err: err}
	s := string(output)
	if len(s) > AnsibleOutputLimit {
		s = truncateBytes(s, AnsibleOutputLimit)
		res.Truncated = true
	}
	res.Output = s
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		res.TimedOut = true
		res.Err = nil
	} else if errors.Is(ctx.Err(), context.Canceled) {
		res.Cancelled = true
		res.Err = nil
	}
	return res
}

// AnsibleStatus 控制节点 ansible-playbook 环境检测结果。
type AnsibleStatus struct {
	Available  bool      `json:"available"`
	BinaryPath string    `json:"binaryPath"`
	Version    string    `json:"version"`
	Message    string    `json:"message"`
	CheckedAt  time.Time `json:"checkedAt"`
}

const ansibleMissingMessage = "当前 Ops-Go 服务器未安装 ansible-playbook（控制节点依赖）。请安装 ansible-core 或设置环境变量 ANSIBLE_PLAYBOOK_BIN 指向可执行文件；目标机无需安装 Ansible。也可改用『任务编排』的 Shell/脚本模板通过 SSH 下发。"

// DetectAnsibleStatus 检测 ansible-playbook 是否可用（每次调用真实探测；服务层做 60 秒缓存）。
func DetectAnsibleStatus() AnsibleStatus {
	st := AnsibleStatus{CheckedAt: time.Now()}
	bin := strings.TrimSpace(os.Getenv("ANSIBLE_PLAYBOOK_BIN"))
	if bin == "" {
		p, err := exec.LookPath("ansible-playbook")
		if err != nil {
			st.Message = ansibleMissingMessage
			return st
		}
		bin = p
	} else {
		info, err := os.Stat(bin)
		if err != nil || info.IsDir() {
			st.BinaryPath = bin
			st.Message = "环境变量 ANSIBLE_PLAYBOOK_BIN 指向的可执行文件不存在：" + bin + "。请安装 ansible-core 或修正该环境变量；目标机无需安装 Ansible。"
			return st
		}
	}
	st.BinaryPath = bin
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--version")
	configureProcessGroup(cmd)
	cmd.Cancel = func() error { return killProcessGroup(cmd) }
	out, err := cmd.CombinedOutput()
	if err != nil {
		st.Message = "无法执行 ansible-playbook --version：" + truncateRunes(strings.TrimSpace(string(out)), 200) + "；请确认 ansible-core 安装完整。"
		return st
	}
	version := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	st.Available = true
	st.Version = version
	st.Message = ""
	return st
}
