package configmgmt

import (
	"strings"
	"testing"
	"time"
)

func TestValidateRemotePath(t *testing.T) {
	valid := []string{"/etc/nginx/conf.d/app.conf", "/opt/app/config.yml", "/tmp/a_b-1@2+3,4.conf"}
	for _, p := range valid {
		if err := ValidateRemotePath(p); err != nil {
			t.Errorf("路径 %q 应合法：%v", p, err)
		}
	}
	invalid := []string{
		"", "etc/nginx/app.conf", "/", "/etc/../shadow", "/etc/x/", "/etc//x",
		"/etc/nginx/app.conf ", "/etc/nginx/app.conf\n", "/etc/nginx/app;rm",
		"/" + strings.Repeat("a", 401),
		"/etc/shadow", "/etc/gshadow", "/etc/sudoers", "/etc/sudoers.d/x",
		"/etc/ssh/authorized_keys", "/etc/ssh/authorized_keys2", "/root/.ssh/id_rsa",
		"/proc/self/environ", "/sys/kernel/x", "/dev/null",
	}
	for _, p := range invalid {
		if err := ValidateRemotePath(p); err == nil {
			t.Errorf("路径 %q 应被拒绝", p)
		}
	}
}

func TestValidateFileModeOwnerAndCommands(t *testing.T) {
	for _, m := range []string{"0644", "0600", "0755", "0000"} {
		if err := ValidateFileMode(m); err != nil {
			t.Errorf("权限 %q 应合法：%v", m, err)
		}
	}
	for _, m := range []string{"644", "0999", "07777", "0844", ""} {
		if err := ValidateFileMode(m); err == nil {
			t.Errorf("权限 %q 应被拒绝", m)
		}
	}
	for _, o := range []string{"", "root", "www-data", "_svc"} {
		if err := ValidateOwnerName(o); err != nil {
			t.Errorf("属主 %q 应合法：%v", o, err)
		}
	}
	for _, o := range []string{"Root", "1abc", "a b", strings.Repeat("a", 33)} {
		if err := ValidateOwnerName(o); err == nil {
			t.Errorf("属主 %q 应被拒绝", o)
		}
	}
	for _, c := range []string{"", "nginx -t", "nginx -t -c /etc/nginx/nginx.conf", "httpd -t", "true", "bash -n /etc/x", "sh -n /tmp/a", "python3 -m py_compile /tmp/x.py", "jq empty /tmp/a.json"} {
		if err := ValidateValidateCmd(c); err != nil {
			t.Errorf("校验命令 %q 应合法：%v", c, err)
		}
	}
	for _, c := range []string{"nginx -t; rm -rf /", "sudo nginx -t", "nginx -t && id", "nginx -t | cat", "echo $(id)"} {
		if err := ValidateValidateCmd(c); err == nil {
			t.Errorf("校验命令 %q 应被拒绝", c)
		}
	}
	for _, c := range []string{"", "nginx -s reload", "nginx -s reopen", "systemctl reload nginx", "systemctl restart nginx.service", "apache2ctl graceful", "httpd -k restart", "supervisorctl update", "supervisorctl update all", "true"} {
		if err := ValidateReloadCmd(c); err != nil {
			t.Errorf("重载命令 %q 应合法：%v", c, err)
		}
	}
	for _, c := range []string{"sudo systemctl restart nginx", "systemctl restart x && id", "nginx -s reload; id", "echo $HOME", "cat /etc/passwd > /tmp/x"} {
		if err := ValidateReloadCmd(c); err == nil {
			t.Errorf("重载命令 %q 应被拒绝", c)
		}
	}
}

func TestShellQuoteAndBuildSteps(t *testing.T) {
	if got := ShellQuote("a'b"); got != `'a'"'"'b'` {
		t.Fatalf("ShellQuote=%q", got)
	}
	if SudoPrefix(true) != "sudo -n " || SudoPrefix(false) != "" {
		t.Fatal("SudoPrefix 异常")
	}
	spec := HostSpec{
		RemotePath: "/etc/nginx/app.conf", FileMode: "0640", FileOwner: "root", FileGroup: "nginx",
		UseSudo: true, BackupEnabled: true, BackupKeep: 3, ValidateCmd: "nginx -t", ReloadCmd: "nginx -s reload", Timeout: 30,
	}
	norm, err := NormalizeHostSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	if norm.FileMode != "0640" || norm.BackupKeep != 3 || norm.Timeout != 30 {
		t.Fatalf("normalize=%+v", norm)
	}
	steps, err := BuildSteps(spec)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 9 {
		t.Fatalf("步骤数=%d，期望 9", len(steps))
	}
	order := []string{StageBackup, StageBackup, StageWrite, StageWrite, StageWrite, StageReplace, StageValidate, StageReload, StageDone}
	for i, st := range steps {
		if st.Step != order[i] {
			t.Errorf("第 %d 步=%s，期望 %s", i, st.Step, order[i])
		}
		if !strings.HasPrefix(st.Command, "sudo -n ") {
			t.Errorf("第 %d 步缺少 sudo 前缀：%s", i, st.Command)
		}
	}
	if !strings.Contains(steps[0].Command, "test -e '/etc/nginx/app.conf'") {
		t.Fatalf("探测命令异常：%s", steps[0].Command)
	}
	if !strings.Contains(steps[1].Command, "cp -a '/etc/nginx/app.conf'") || !strings.Contains(steps[2].Command, "<tmp>") {
		t.Fatalf("备份/临时文件命令异常：%s / %s", steps[1].Command, steps[2].Command)
	}
	if !strings.Contains(steps[4].Command, "chown 'root:nginx'") {
		t.Fatalf("chown 命令异常：%s", steps[4].Command)
	}

	def := HostSpec{RemotePath: "/etc/app.conf"}
	normDef, err := NormalizeHostSpec(def)
	if err != nil {
		t.Fatal(err)
	}
	if normDef.FileMode != "0644" || normDef.BackupKeep != 5 || normDef.Timeout != 120 {
		t.Fatalf("默认值异常：%+v", normDef)
	}
	if _, err := NormalizeHostSpec(HostSpec{RemotePath: "/etc/app.conf", BackupKeep: 21}); err == nil {
		t.Fatal("backupKeep 超范围应报错")
	}
	if _, err := NormalizeHostSpec(HostSpec{RemotePath: "/etc/app.conf", Timeout: 4}); err == nil {
		t.Fatal("timeout 超范围应报错")
	}
}

func TestPathHelpers(t *testing.T) {
	if got := TempPath("/etc/nginx/app.conf", "abcd1234"); got != "/etc/nginx/.app.conf.ops-go-tmp-abcd1234" {
		t.Fatalf("TempPath=%q", got)
	}
	if got := BackupPath("/etc/nginx/app.conf", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)); got != "/etc/nginx/app.conf.ops-go-bak-20260102030405" {
		t.Fatalf("BackupPath=%q", got)
	}
	if got := BackupPrefix("/etc/nginx/app.conf"); got != "app.conf.ops-go-bak-" {
		t.Fatalf("BackupPrefix=%q", got)
	}
}
