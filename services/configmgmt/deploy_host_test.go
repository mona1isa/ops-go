package configmgmt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"testing"
)

type fakeRemote struct {
	mu      sync.Mutex
	cmds    []string
	stdins  [][]byte
	handler func(cmd string, stdin []byte) (string, int, error)
	list    []string
	removed []string
}

func (f *fakeRemote) Run(ctx context.Context, cmd string, stdin []byte) (string, int, error) {
	f.mu.Lock()
	f.cmds = append(f.cmds, cmd)
	if stdin != nil {
		cp := make([]byte, len(stdin))
		copy(cp, stdin)
		f.stdins = append(f.stdins, cp)
	}
	f.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", -1, err
	}
	if f.handler != nil {
		return f.handler(cmd, stdin)
	}
	return "", 0, nil
}

func (f *fakeRemote) List(ctx context.Context, dir string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return f.list, nil
}

func (f *fakeRemote) Remove(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	f.removed = append(f.removed, path)
	f.mu.Unlock()
	return nil
}

func (f *fakeRemote) Close() error { return nil }

func testSpec() HostSpec {
	return HostSpec{
		RemotePath: "/etc/nginx/app.conf", FileMode: "0644", FileOwner: "root", FileGroup: "nginx",
		BackupEnabled: true, BackupKeep: 2, ValidateCmd: "nginx -t", ReloadCmd: "nginx -s reload", Timeout: 10,
	}
}

func testHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// TestMaskHostResult 验证下发/回滚结果的对外文本字段对敏感值掩码。
func TestMaskHostResult(t *testing.T) {
	res := HostResult{
		Output:        "db_password=supersecret token=abc123",
		Error:         "failed with supersecret",
		RollbackError: "rollback supersecret and abc123",
	}
	maskHostResult(&res, []string{"supersecret", "abc123"})
	for _, field := range []string{res.Output, res.Error, res.RollbackError} {
		if strings.Contains(field, "supersecret") || strings.Contains(field, "abc123") {
			t.Fatalf("敏感值未掩码：%q", field)
		}
	}
	if !strings.Contains(res.Output, "******") {
		t.Fatalf("应包含掩码标记：%q", res.Output)
	}
}

func TestDeployHostSuccessPath(t *testing.T) {
	content := "server { listen 80; }\n"
	fr := &fakeRemote{
		list: []string{
			"app.conf.ops-go-bak-20260101000000",
			"app.conf.ops-go-bak-20260102000000",
			"app.conf.ops-go-bak-20260103000000",
		},
		handler: func(cmd string, stdin []byte) (string, int, error) {
			if strings.Contains(cmd, "tee ") && string(stdin) != content {
				return "bad stdin", 1, nil
			}
			return "", 0, nil
		},
	}
	res := DeployToHost(context.Background(), fr, testSpec(), []byte(content), testHash(content))
	if res.Status != HostDeploySuccess || res.Stage != StageDone {
		t.Fatalf("结果=%+v", res)
	}
	if !res.HadOriginal || res.BackupPath == "" || res.RolledBack {
		t.Fatalf("备份/回滚标记异常：%+v", res)
	}
	if len(fr.cmds) < 8 {
		t.Fatalf("命令数不足：%v", fr.cmds)
	}
	// 命令顺序：probe → cp → tee → chmod → chown → mv → validate → reload → cleanup
	if !strings.Contains(fr.cmds[0], "test -e '/etc/nginx/app.conf'") {
		t.Errorf("首条命令应为探测：%s", fr.cmds[0])
	}
	if !strings.Contains(fr.cmds[1], "cp -a '/etc/nginx/app.conf'") {
		t.Errorf("第二条命令应为备份：%s", fr.cmds[1])
	}
	if !strings.Contains(fr.cmds[2], "tee '") {
		t.Errorf("第三条命令应为 tee：%s", fr.cmds[2])
	}
	foundValidate, foundReload := false, false
	for _, c := range fr.cmds {
		if c == "nginx -t" {
			foundValidate = true
		}
		if c == "nginx -s reload" {
			foundReload = true
		}
	}
	if !foundValidate || !foundReload {
		t.Errorf("缺少校验/重载命令：%v", fr.cmds)
	}
	if len(fr.removed) != 1 || !strings.HasSuffix(fr.removed[0], "app.conf.ops-go-bak-20260101000000") {
		t.Fatalf("备份轮转应只删除最旧一份：%v", fr.removed)
	}
}

func TestDeployHostHashMismatchNoRemoteCommand(t *testing.T) {
	fr := &fakeRemote{}
	res := DeployToHost(context.Background(), fr, testSpec(), []byte("new"), "wrong-hash")
	if res.Status != HostDeployFailed || res.Stage != StageRender {
		t.Fatalf("结果=%+v", res)
	}
	if len(fr.cmds) != 0 {
		t.Fatalf("哈希不一致不应发起任何远端命令：%v", fr.cmds)
	}
	if !strings.Contains(res.Error, "重新预览") {
		t.Fatalf("错误信息=%q", res.Error)
	}
}

func TestDeployHostValidateFailureRollback(t *testing.T) {
	content := "bad config\n"
	var backupPath string
	fr := &fakeRemote{
		handler: func(cmd string, stdin []byte) (string, int, error) {
			switch {
			case strings.Contains(cmd, "cp -a "):
				backupPath = strings.Trim(strings.Split(cmd, " ")[3], "'")
				return "", 0, nil
			case cmd == "nginx -t":
				return "nginx: configuration file test failed", 1, nil
			default:
				return "", 0, nil
			}
		},
	}
	res := DeployToHost(context.Background(), fr, testSpec(), []byte(content), testHash(content))
	if res.Status != HostDeployFailed || res.Stage != StageValidate {
		t.Fatalf("结果=%+v", res)
	}
	if !res.RolledBack {
		t.Fatalf("校验失败应自动回滚成功：%+v", res)
	}
	if backupPath == "" {
		t.Fatal("未捕获备份路径")
	}
	foundRestore, foundReload := false, false
	for _, c := range fr.cmds {
		if strings.Contains(c, "mv -f '"+backupPath+"' '/etc/nginx/app.conf'") {
			foundRestore = true
		}
		if c == "nginx -s reload" {
			foundReload = true
		}
	}
	if !foundRestore {
		t.Errorf("缺少恢复备份命令：%v", fr.cmds)
	}
	if foundReload {
		t.Errorf("校验失败不应执行 reload：%v", fr.cmds)
	}
}

func TestDeployHostReloadFailureRollbackAndBestEffortReload(t *testing.T) {
	content := "good config\n"
	reloadCount := 0
	fr := &fakeRemote{
		handler: func(cmd string, stdin []byte) (string, int, error) {
			if cmd == "nginx -s reload" {
				reloadCount++
				if reloadCount == 1 {
					return "reload failed", 1, nil
				}
				return "", 0, nil
			}
			return "", 0, nil
		},
	}
	res := DeployToHost(context.Background(), fr, testSpec(), []byte(content), testHash(content))
	if res.Status != HostDeployFailed || res.Stage != StageReload {
		t.Fatalf("结果=%+v", res)
	}
	if !res.RolledBack {
		t.Fatalf("reload 失败应恢复备份：%+v", res)
	}
	if reloadCount < 2 {
		t.Fatalf("恢复旧配置后应 best-effort 再 reload，实际次数=%d", reloadCount)
	}
}

func TestDeployHostNoOriginalValidateFailureRemovesFile(t *testing.T) {
	content := "bad\n"
	fr := &fakeRemote{
		handler: func(cmd string, stdin []byte) (string, int, error) {
			switch {
			case strings.Contains(cmd, "test -e "):
				return "", 1, nil
			case cmd == "nginx -t":
				return "bad", 1, nil
			default:
				return "", 0, nil
			}
		},
	}
	res := DeployToHost(context.Background(), fr, testSpec(), []byte(content), testHash(content))
	if res.Status != HostDeployFailed || res.Stage != StageValidate || res.HadOriginal {
		t.Fatalf("结果=%+v", res)
	}
	if !res.RolledBack {
		t.Fatalf("原文件不存在时回滚成功应置 rolled_back：%+v", res)
	}
	foundRemove := false
	for _, c := range fr.cmds {
		if c == "rm -f '/etc/nginx/app.conf'" {
			foundRemove = true
		}
	}
	if !foundRemove {
		t.Errorf("原文件不存在时应删除新写入文件：%v", fr.cmds)
	}
}

func TestDeployHostWriteFailureCleansTempAndSudoPrefix(t *testing.T) {
	content := "x\n"
	spec := testSpec()
	spec.UseSudo = true
	fr := &fakeRemote{
		handler: func(cmd string, stdin []byte) (string, int, error) {
			if strings.Contains(cmd, "sudo -n tee ") {
				return "disk full", 1, nil
			}
			return "", 0, nil
		},
	}
	res := DeployToHost(context.Background(), fr, spec, []byte(content), testHash(content))
	if res.Status != HostDeployFailed || res.Stage != StageWrite {
		t.Fatalf("结果=%+v", res)
	}
	for _, c := range fr.cmds {
		if !strings.HasPrefix(c, "sudo -n ") {
			t.Errorf("use_sudo 时所有命令应带 sudo -n 前缀：%s", c)
		}
	}
	foundCleanup := false
	for _, c := range fr.cmds {
		if strings.Contains(c, "rm -f '") && strings.Contains(c, ".ops-go-tmp-") {
			foundCleanup = true
		}
	}
	if !foundCleanup {
		t.Errorf("写入失败应清理临时文件：%v", fr.cmds)
	}
}

func TestDeployHostOutputTruncated(t *testing.T) {
	content := "x\n"
	fr := &fakeRemote{
		handler: func(cmd string, stdin []byte) (string, int, error) {
			return strings.Repeat("o", HostOutputLimit*2), 0, nil
		},
	}
	res := DeployToHost(context.Background(), fr, testSpec(), []byte(content), testHash(content))
	if res.Status != HostDeploySuccess {
		t.Fatalf("结果=%+v", res)
	}
	if len(res.Output) > HostOutputLimit {
		t.Fatalf("输出长度=%d 超过上限 %d", len(res.Output), HostOutputLimit)
	}
}

func TestDeployHostCancelPath(t *testing.T) {
	content := "x\n"
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fr := &fakeRemote{}
	res := DeployToHost(ctx, fr, testSpec(), []byte(content), testHash(content))
	if res.Status != HostDeployFailed || res.Stage != StageConnect {
		t.Fatalf("取消后应失败且停在 connect：%+v", res)
	}
	if !strings.Contains(res.Error, "取消") && !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatalf("错误信息应可读：%+v", res)
	}
}
