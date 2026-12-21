package configmgmt

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
)

var (
	remotePathPattern  = regexp.MustCompile(`^/[A-Za-z0-9_./@+,-]{1,400}$`)
	fileModePattern    = regexp.MustCompile(`^0[0-7]{3}$`)
	fileOwnerPattern   = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	validateCmdPattern = regexp.MustCompile(`^(?:nginx -t(?: -c /[A-Za-z0-9_./@-]+)?|httpd -t|systemd-analyze verify /[A-Za-z0-9_./@-]+|(?:bash|sh) -n /[A-Za-z0-9_./@-]+|python3? -m py_compile /[A-Za-z0-9_./@-]+|jq empty /[A-Za-z0-9_./@-]+|true)$`)
	reloadCmdPattern   = regexp.MustCompile(`^(?:nginx -s (?:reload|reopen)|systemctl (?:reload|restart|reload-or-restart) [A-Za-z0-9@._-]+|apache2ctl (?:graceful|reload)|httpd -k (?:graceful|restart)|supervisorctl (?:reread|update)(?: (?:all|[A-Za-z0-9_.:-]+))?|true)$`)
)

// forbiddenPathPrefixes 禁止写入的系统路径前缀（即使配置项误填也拒绝）。
var forbiddenPathPrefixes = []string{
	"/etc/shadow",
	"/etc/gshadow",
	"/etc/sudoers",
	"/etc/sudoers.d/",
	"/etc/ssh/authorized_keys",
	"/etc/ssh/authorized_keys2",
	"/root/.ssh/",
	"/proc/",
	"/sys/",
	"/dev/",
}

// ValidateRemotePath 校验远端路径：绝对路径、合法字符、Clean 后不变、不能是 /、禁止前缀。
func ValidateRemotePath(p string) error {
	if p == "" || !remotePathPattern.MatchString(p) {
		return errors.New("远端路径不合法：需为绝对路径且仅包含字母、数字、_ . / @ + , -")
	}
	if p == "/" || path.Clean(p) != p {
		return errors.New("远端路径不合法：不能是根目录，不能包含 ..、重复斜杠或结尾斜杠")
	}
	for _, prefix := range forbiddenPathPrefixes {
		if strings.HasPrefix(p, prefix) || p == strings.TrimSuffix(prefix, "/") {
			return fmt.Errorf("远端路径命中禁止写入的系统路径：%s", prefix)
		}
	}
	return nil
}

// ValidateFileMode 校验文件权限（如 0644）。
func ValidateFileMode(mode string) error {
	if !fileModePattern.MatchString(mode) {
		return errors.New("文件权限不合法：需形如 0644（^0[0-7]{3}$）")
	}
	return nil
}

// ValidateOwnerName 校验属主/属组名（允许为空表示不改）。
func ValidateOwnerName(name string) error {
	if name == "" {
		return nil
	}
	if !fileOwnerPattern.MatchString(name) {
		return fmt.Errorf("属主/属组名不合法：%q（需小写字母或下划线开头，仅含小写字母、数字、下划线、连字符，≤32 字符）", name)
	}
	return nil
}

// ValidateValidateCmd 校验校验命令白名单（空允许；不允许自带 sudo）。
func ValidateValidateCmd(cmd string) error {
	if cmd == "" {
		return nil
	}
	if !validateCmdPattern.MatchString(cmd) {
		return fmt.Errorf("校验命令不在白名单内：%q（不允许包含 sudo 或 shell 元字符）", cmd)
	}
	return nil
}

// ValidateReloadCmd 校验重载命令白名单（空允许；不允许自带 sudo）。
func ValidateReloadCmd(cmd string) error {
	if cmd == "" {
		return nil
	}
	if !reloadCmdPattern.MatchString(cmd) {
		return fmt.Errorf("重载命令不在白名单内：%q（不允许包含 sudo 或 shell 元字符）", cmd)
	}
	return nil
}

// shellQuote 单引号包裹并把 ' 替换为 '"'"'，防止路径中的特殊字符被 shell 解释。
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// ShellQuote 导出给测试/其他包使用。
func ShellQuote(s string) string {
	return shellQuote(s)
}

// SudoPrefix 按 use_sudo 生成统一前缀 sudo -n（非交互，无免密 sudo 立即失败）。
func SudoPrefix(useSudo bool) string {
	if useSudo {
		return "sudo -n "
	}
	return ""
}

// HostSpec 单主机下发规格（纯结构，不依赖 models）。
type HostSpec struct {
	RemotePath    string
	FileMode      string
	FileOwner     string
	FileGroup     string
	UseSudo       bool
	BackupEnabled bool
	BackupKeep    int
	ValidateCmd   string
	ReloadCmd     string
	Timeout       int
}

// NormalizeHostSpec 填充默认值并统一校验路径/权限/属主/命令/保留份数/超时。
func NormalizeHostSpec(spec HostSpec) (HostSpec, error) {
	if spec.FileMode == "" {
		spec.FileMode = "0644"
	}
	if spec.BackupKeep == 0 {
		spec.BackupKeep = 5
	}
	if spec.Timeout == 0 {
		spec.Timeout = 120
	}
	if err := ValidateRemotePath(spec.RemotePath); err != nil {
		return spec, err
	}
	if err := ValidateFileMode(spec.FileMode); err != nil {
		return spec, err
	}
	if err := ValidateOwnerName(spec.FileOwner); err != nil {
		return spec, err
	}
	if err := ValidateOwnerName(spec.FileGroup); err != nil {
		return spec, err
	}
	if err := ValidateValidateCmd(spec.ValidateCmd); err != nil {
		return spec, err
	}
	if err := ValidateReloadCmd(spec.ReloadCmd); err != nil {
		return spec, err
	}
	if spec.BackupKeep < 1 || spec.BackupKeep > 20 {
		return spec, fmt.Errorf("备份保留份数需在 1-20 之间")
	}
	if spec.Timeout < DeployMinTimeout || spec.Timeout > DeployMaxTimeout {
		return spec, fmt.Errorf("单主机超时需在 %d-%d 秒之间", DeployMinTimeout, DeployMaxTimeout)
	}
	return spec, nil
}

// CommandStep 命令步骤预览（不包含真实内容与随机临时名）。
type CommandStep struct {
	Step    string `json:"step"`
	Title   string `json:"title"`
	Command string `json:"command"`
}

const (
	tmpPlaceholder      = "<tmp>"
	backupPlaceholderTS = "<yyyyMMddHHmmss>"
)

// BuildSteps 生成下发命令步骤预览（占位符形式，不执行）。
func BuildSteps(spec HostSpec) ([]CommandStep, error) {
	spec, err := NormalizeHostSpec(spec)
	if err != nil {
		return nil, err
	}
	prefix := SudoPrefix(spec.UseSudo)
	pathQ := shellQuote(spec.RemotePath)
	tmpQ := shellQuote(tmpPlaceholder)
	steps := make([]CommandStep, 0, 8)
	steps = append(steps, CommandStep{Step: StageBackup, Title: "探测原文件是否存在", Command: prefix + "test -e " + pathQ})
	if spec.BackupEnabled {
		steps = append(steps, CommandStep{Step: StageBackup, Title: "备份原文件", Command: prefix + "cp -a " + pathQ + " " + shellQuote(spec.RemotePath+".ops-go-bak-"+backupPlaceholderTS)})
	}
	steps = append(steps, CommandStep{Step: StageWrite, Title: "通过 stdin 写入临时文件", Command: prefix + "tee " + tmpQ + " > /dev/null"})
	steps = append(steps, CommandStep{Step: StageWrite, Title: "设置文件权限", Command: prefix + "chmod " + spec.FileMode + " " + tmpQ})
	if ownerTarget := chownTarget(spec.FileOwner, spec.FileGroup); ownerTarget != "" {
		steps = append(steps, CommandStep{Step: StageWrite, Title: "设置属主/属组", Command: prefix + "chown " + shellQuote(ownerTarget) + " " + tmpQ})
	}
	steps = append(steps, CommandStep{Step: StageReplace, Title: "原子替换目标文件", Command: prefix + "mv -f " + tmpQ + " " + pathQ})
	if spec.ValidateCmd != "" {
		steps = append(steps, CommandStep{Step: StageValidate, Title: "校验配置", Command: prefix + spec.ValidateCmd})
	}
	if spec.ReloadCmd != "" {
		steps = append(steps, CommandStep{Step: StageReload, Title: "重载服务", Command: prefix + spec.ReloadCmd})
	}
	steps = append(steps, CommandStep{Step: StageDone, Title: fmt.Sprintf("清理临时文件并轮转备份（保留最新 %d 份）", spec.BackupKeep), Command: prefix + "rm -f " + tmpQ})
	return steps, nil
}

func chownTarget(owner, group string) string {
	if owner == "" && group == "" {
		return ""
	}
	if group == "" {
		return owner
	}
	if owner == "" {
		return ":" + group
	}
	return owner + ":" + group
}

// TempPath 生成与目标同目录的临时文件路径：.<basename>.ops-go-tmp-<8位hex>。
func TempPath(remotePath, randHex string) string {
	dir := path.Dir(remotePath)
	base := path.Base(remotePath)
	return path.Join(dir, "."+base+".ops-go-tmp-"+randHex)
}

// BackupPath 生成备份文件路径：<path>.ops-go-bak-<yyyyMMddHHmmss>。
func BackupPath(remotePath string, now time.Time) string {
	return remotePath + ".ops-go-bak-" + now.Format("20060102150405")
}

// BackupPrefix 备份文件名前缀（不含路径），用于备份轮转匹配。
func BackupPrefix(remotePath string) string {
	return path.Base(remotePath) + ".ops-go-bak-"
}

// ProbeCommand 探测原文件是否存在（退出码 0 存在 / 1 不存在）。
func ProbeCommand(spec HostSpec) string {
	return SudoPrefix(spec.UseSudo) + "test -e " + shellQuote(spec.RemotePath)
}

// BackupCommand 备份原文件。
func BackupCommand(spec HostSpec, backupPath string) string {
	return SudoPrefix(spec.UseSudo) + "cp -a " + shellQuote(spec.RemotePath) + " " + shellQuote(backupPath)
}

// WriteTempCommand 通过 stdin 写入临时文件（内容不经 shell）。
func WriteTempCommand(spec HostSpec, tmpPath string) string {
	return SudoPrefix(spec.UseSudo) + "tee " + shellQuote(tmpPath) + " > /dev/null"
}

// ChmodCommand 设置临时文件权限。
func ChmodCommand(spec HostSpec, tmpPath string) string {
	return SudoPrefix(spec.UseSudo) + "chmod " + spec.FileMode + " " + shellQuote(tmpPath)
}

// ChownCommand 设置属主/属组；属主与属组均为空时返回空串表示跳过。
func ChownCommand(spec HostSpec, tmpPath string) string {
	target := chownTarget(spec.FileOwner, spec.FileGroup)
	if target == "" {
		return ""
	}
	return SudoPrefix(spec.UseSudo) + "chown " + shellQuote(target) + " " + shellQuote(tmpPath)
}

// ReplaceCommand 原子替换目标文件。
func ReplaceCommand(spec HostSpec, tmpPath string) string {
	return SudoPrefix(spec.UseSudo) + "mv -f " + shellQuote(tmpPath) + " " + shellQuote(spec.RemotePath)
}

// CleanupCommand 清理临时文件（失败路径 best-effort）。
func CleanupCommand(spec HostSpec, tmpPath string) string {
	return SudoPrefix(spec.UseSudo) + "rm -f " + shellQuote(tmpPath)
}

// ValidateStepCommand 校验命令（应用 use_sudo 前缀）。
func ValidateStepCommand(spec HostSpec) string {
	return SudoPrefix(spec.UseSudo) + spec.ValidateCmd
}

// ReloadStepCommand 重载命令（应用 use_sudo 前缀）。
func ReloadStepCommand(spec HostSpec) string {
	return SudoPrefix(spec.UseSudo) + spec.ReloadCmd
}

// RestoreBackupCommand 用备份恢复目标文件。
func RestoreBackupCommand(spec HostSpec, backupPath string) string {
	return SudoPrefix(spec.UseSudo) + "mv -f " + shellQuote(backupPath) + " " + shellQuote(spec.RemotePath)
}

// RemoveTargetCommand 删除目标文件（原文件不存在时回滚/校验失败）。
func RemoveTargetCommand(spec HostSpec) string {
	return SudoPrefix(spec.UseSudo) + "rm -f " + shellQuote(spec.RemotePath)
}

// CheckFileExistsCommand 检查指定路径是否存在。
func CheckFileExistsCommand(spec HostSpec, target string) string {
	return SudoPrefix(spec.UseSudo) + "test -e " + shellQuote(target)
}
