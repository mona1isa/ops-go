package configmgmt

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// HostResult 单主机下发/回滚结果（由调用方落库）。
type HostResult struct {
	Status        string
	Stage         string
	BackupPath    string
	HadOriginal   bool
	RolledBack    bool
	RollbackError string
	Error         string
	Output        string
	DurationMs    int64
	StartedAt     time.Time
	FinishedAt    time.Time
}

func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}

func truncateBytes(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	b := s[:maxBytes]
	for len(b) > 0 && !utf8.ValidString(b) {
		b = b[:len(b)-1]
	}
	return b
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// hostOutput 收集步骤输出并截断到 16KB（按 UTF-8 安全截断）。
type hostOutput struct {
	b         strings.Builder
	truncated bool
}

func (o *hostOutput) add(label, text string) {
	if o.b.Len() >= HostOutputLimit {
		o.truncated = true
		return
	}
	piece := ""
	if label != "" {
		piece += "$ " + label + "\n"
	}
	piece += text
	if piece != "" && !strings.HasSuffix(piece, "\n") {
		piece += "\n"
	}
	remain := HostOutputLimit - o.b.Len()
	if len(piece) > remain {
		o.b.WriteString(truncateBytes(piece, remain))
		o.truncated = true
		return
	}
	o.b.WriteString(piece)
}

func (o *hostOutput) String() string {
	s := o.b.String()
	if o.truncated {
		marker := "\n...[输出超过 16KB 已截断]"
		limit := HostOutputLimit - len(marker)
		if limit < 0 {
			limit = 0
		}
		return truncateBytes(s, limit) + marker
	}
	return s
}

// maskHostResult 对单主机结果的对外/落库文本字段做敏感值掩码。
// 远端 output/error 可能回显含敏感值的配置内容，必须在落库与详情返回前统一处理。
func maskHostResult(res *HostResult, secrets []string) {
	res.Output = MaskSensitive(res.Output, secrets)
	res.Error = MaskSensitive(res.Error, secrets)
	res.RollbackError = MaskSensitive(res.RollbackError, secrets)
}

func stepErrText(err error, exitCode int, output string) string {
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "执行超时"
		}
		if errors.Is(err, context.Canceled) {
			return "执行已取消"
		}
		return err.Error()
	}
	if exitCode != 0 {
		msg := fmt.Sprintf("退出码 %d", exitCode)
		if trimmed := strings.TrimSpace(output); trimmed != "" {
			msg += "：" + truncateRunes(trimmed, 500)
		}
		return msg
	}
	return ""
}

// DeployToHost 单主机下发状态机：hash 校验 → 探测 → 备份 → stdin 写临时文件 → chmod/chown →
// 原子替换 → 校验 → 重载 → 清理/轮转；校验或重载失败自动回滚。
func DeployToHost(ctx context.Context, remote Remote, spec HostSpec, content []byte, renderHash string) HostResult {
	started := time.Now()
	res := HostResult{Status: HostDeployFailed, StartedAt: started}
	out := &hostOutput{}
	finish := func(status, stage string) HostResult {
		res.Status = status
		res.Stage = stage
		res.Output = out.String()
		res.FinishedAt = time.Now()
		res.DurationMs = res.FinishedAt.Sub(started).Milliseconds()
		return res
	}

	norm, err := NormalizeHostSpec(spec)
	if err != nil {
		res.Error = err.Error()
		return finish(HostDeployFailed, StagePrepare)
	}
	spec = norm

	// 渲染哈希校验在任何远端命令之前完成
	sum := sha256.Sum256(content)
	actual := hex.EncodeToString(sum[:])
	if renderHash == "" || actual != renderHash {
		res.Error = "预览后模板/变量已变化，请重新预览"
		return finish(HostDeployFailed, StageRender)
	}
	if remote == nil {
		res.Error = "未建立远端连接"
		return finish(HostDeployFailed, StagePrepare)
	}

	rctx, cancel := context.WithTimeout(ctx, time.Duration(spec.Timeout)*time.Second)
	defer cancel()

	run := func(cmd string, stdin []byte) (string, int, error) {
		o, code, e := remote.Run(rctx, cmd, stdin)
		if o != "" && cmd != "" {
			// 不记录 stdin 内容；命令文本由服务端生成（不含敏感值）
			out.add(cmd, o)
		}
		return o, code, e
	}
	cleanupTemp := func(tmpPath string, tempActive bool) {
		if !tempActive {
			return
		}
		cctx, ccancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer ccancel()
		o, _, e := remote.Run(cctx, CleanupCommand(spec, tmpPath), nil)
		if o != "" {
			out.add("cleanup", o)
		}
		if e != nil {
			out.add("cleanup", e.Error())
		}
	}

	// 1. 探测原文件
	probeOut, probeCode, probeErr := run(ProbeCommand(spec), nil)
	if probeErr != nil {
		res.Error = "连接或执行失败：" + stepErrText(probeErr, probeCode, probeOut)
		return finish(HostDeployFailed, StageConnect)
	}
	if probeCode != 0 && probeCode != 1 {
		res.Error = "探测原文件失败：" + stepErrText(nil, probeCode, probeOut)
		return finish(HostDeployFailed, StageBackup)
	}
	hadOriginal := probeCode == 0
	res.HadOriginal = hadOriginal

	// 2. 备份
	if hadOriginal && spec.BackupEnabled {
		backupPath := BackupPath(spec.RemotePath, time.Now())
		bo, bcode, berr := run(BackupCommand(spec, backupPath), nil)
		if berr != nil || bcode != 0 {
			res.Error = "备份原文件失败：" + stepErrText(berr, bcode, bo)
			return finish(HostDeployFailed, StageBackup)
		}
		res.BackupPath = backupPath
	}

	// 3. 写临时文件（内容走 stdin，不经 shell）
	randHex, err := randomHex(8)
	if err != nil {
		res.Error = "生成临时文件名失败"
		return finish(HostDeployFailed, StagePrepare)
	}
	tmpPath := TempPath(spec.RemotePath, randHex)
	tempActive := true
	wo, wcode, werr := run(WriteTempCommand(spec, tmpPath), content)
	if werr != nil || wcode != 0 {
		cleanupTemp(tmpPath, tempActive)
		res.Error = "写入临时文件失败：" + stepErrText(werr, wcode, wo)
		return finish(HostDeployFailed, StageWrite)
	}
	if co, ccode, cerr := run(ChmodCommand(spec, tmpPath), nil); cerr != nil || ccode != 0 {
		cleanupTemp(tmpPath, tempActive)
		res.Error = "设置文件权限失败：" + stepErrText(cerr, ccode, co)
		return finish(HostDeployFailed, StageWrite)
	}
	if chownCmd := ChownCommand(spec, tmpPath); chownCmd != "" {
		oo, ocode, oerr := run(chownCmd, nil)
		if oerr != nil || ocode != 0 {
			cleanupTemp(tmpPath, tempActive)
			res.Error = "设置属主/属组失败：" + stepErrText(oerr, ocode, oo)
			return finish(HostDeployFailed, StageWrite)
		}
	}

	rollback := func() {
		rbctx, rbcancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer rbcancel()
		var cmd string
		if hadOriginal {
			if res.BackupPath == "" {
				res.RollbackError = "未开启备份，无法自动恢复原文件"
				res.RolledBack = false
				return
			}
			cmd = RestoreBackupCommand(spec, res.BackupPath)
		} else {
			cmd = RemoveTargetCommand(spec)
		}
		o, code, e := remote.Run(rbctx, cmd, nil)
		if o != "" {
			out.add("rollback", o)
		}
		if e != nil || code != 0 {
			res.RollbackError = "自动恢复失败：" + stepErrText(e, code, o)
			res.RolledBack = false
			return
		}
		res.RolledBack = true
	}

	// 4. 原子替换
	ro, rcode, rerr := run(ReplaceCommand(spec, tmpPath), nil)
	if rerr != nil || rcode != 0 {
		cleanupTemp(tmpPath, tempActive)
		res.Error = "原子替换失败：" + stepErrText(rerr, rcode, ro)
		return finish(HostDeployFailed, StageReplace)
	}
	tempActive = false

	// 5. 校验（失败自动回滚，不执行 reload）
	if spec.ValidateCmd != "" {
		vo, vcode, verr := run(ValidateStepCommand(spec), nil)
		if verr != nil || vcode != 0 {
			res.Error = "校验失败：" + stepErrText(verr, vcode, vo)
			rollback()
			return finish(HostDeployFailed, StageValidate)
		}
	}

	// 6. 重载（失败自动回滚，并 best-effort 重载旧配置）
	if spec.ReloadCmd != "" {
		lo, lcode, lerr := run(ReloadStepCommand(spec), nil)
		if lerr != nil || lcode != 0 {
			res.Error = "重载失败：" + stepErrText(lerr, lcode, lo)
			rollback()
			if res.RolledBack {
				oldCtx, oldCancel := context.WithTimeout(context.Background(), 15*time.Second)
				o, _, e := remote.Run(oldCtx, ReloadStepCommand(spec), nil)
				oldCancel()
				if o != "" {
					out.add("reload(old config)", o)
				}
				if e != nil {
					out.add("reload(old config)", e.Error())
				}
			}
			return finish(HostDeployFailed, StageReload)
		}
	}

	// 7. 清理临时文件（best-effort）
	cleanupTemp(tmpPath, tempActive)

	// 8. 备份轮转：仅保留最新 backup_keep 份（失败仅记录，不影响主结果）
	if res.BackupPath != "" && spec.BackupEnabled {
		rotCtx, rotCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer rotCancel()
		dir := path.Dir(spec.RemotePath)
		if names, listErr := remote.List(rotCtx, dir); listErr != nil {
			out.add("backup rotate", "列出备份目录失败："+listErr.Error())
		} else {
			prefix := BackupPrefix(spec.RemotePath)
			matches := make([]string, 0)
			for _, name := range names {
				if strings.HasPrefix(name, prefix) {
					matches = append(matches, name)
				}
			}
			sort.Sort(sort.Reverse(sort.StringSlice(matches)))
			keep := spec.BackupKeep
			if keep < 1 {
				keep = 5
			}
			for i := keep; i < len(matches); i++ {
				full := path.Join(dir, matches[i])
				if removeErr := remote.Remove(rotCtx, full); removeErr != nil {
					out.add("backup rotate", "删除旧备份失败："+removeErr.Error())
				}
			}
		}
	}

	return finish(HostDeploySuccess, StageDone)
}

// RollbackHost 手工回滚单主机：恢复备份（或删除新写入文件）并执行 reload。
func RollbackHost(ctx context.Context, remote Remote, spec HostSpec, backupPath string, hadOriginal bool) HostResult {
	started := time.Now()
	res := HostResult{Status: HostDeployFailed, StartedAt: started, BackupPath: backupPath, HadOriginal: hadOriginal}
	out := &hostOutput{}
	finish := func(status, stage string) HostResult {
		res.Status = status
		res.Stage = stage
		res.Output = out.String()
		res.FinishedAt = time.Now()
		res.DurationMs = res.FinishedAt.Sub(started).Milliseconds()
		return res
	}
	fail := func(stage, msg string) HostResult {
		res.Error = msg
		res.RollbackError = msg
		return finish(HostDeployFailed, stage)
	}
	norm, err := NormalizeHostSpec(spec)
	if err != nil {
		return fail(StagePrepare, err.Error())
	}
	spec = norm
	if remote == nil {
		return fail(StagePrepare, "未建立远端连接")
	}
	rctx, cancel := context.WithTimeout(ctx, time.Duration(spec.Timeout)*time.Second)
	defer cancel()
	run := func(cmd string) (string, int, error) {
		o, code, e := remote.Run(rctx, cmd, nil)
		if o != "" {
			out.add(cmd, o)
		}
		return o, code, e
	}
	if hadOriginal {
		if backupPath == "" {
			return fail(StageRollback, "缺少备份文件路径，无法恢复")
		}
		co, ccode, cerr := run(CheckFileExistsCommand(spec, backupPath))
		if cerr != nil || ccode != 0 {
			return fail(StageRollback, "备份文件不存在或不可访问："+stepErrText(cerr, ccode, co))
		}
		mo, mcode, merr := run(RestoreBackupCommand(spec, backupPath))
		if merr != nil || mcode != 0 {
			return fail(StageRollback, "恢复备份失败："+stepErrText(merr, mcode, mo))
		}
	} else {
		ro, rcode, rerr := run(RemoveTargetCommand(spec))
		if rerr != nil || rcode != 0 {
			return fail(StageRollback, "删除新写入文件失败："+stepErrText(rerr, rcode, ro))
		}
	}
	if spec.ReloadCmd != "" {
		lo, lcode, lerr := run(ReloadStepCommand(spec))
		if lerr != nil || lcode != 0 {
			return fail(StageReload, "恢复后重载失败："+stepErrText(lerr, lcode, lo))
		}
	}
	res.Status = HostDeploySuccess
	res.RolledBack = true
	return finish(HostDeploySuccess, StageDone)
}
