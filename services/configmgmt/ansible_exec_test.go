package configmgmt

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestBuildAnsibleArgs(t *testing.T) {
	args := BuildAnsibleArgs("/tmp/inv.yml", "/tmp/vars.json", "/tmp/pb.yml", false)
	want := []string{"-i", "/tmp/inv.yml", "-e", "@/tmp/vars.json", "/tmp/pb.yml"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("args=%v，期望 %v", args, want)
	}
	checkArgs := BuildAnsibleArgs("/tmp/inv.yml", "/tmp/vars.json", "/tmp/pb.yml", true)
	wantCheck := []string{"-i", "/tmp/inv.yml", "-e", "@/tmp/vars.json", "--check", "/tmp/pb.yml"}
	if !reflect.DeepEqual(checkArgs, wantCheck) {
		t.Fatalf("check args=%v，期望 %v", checkArgs, wantCheck)
	}
}

func TestBuildInventoryYAML(t *testing.T) {
	hosts := []AnsibleTarget{
		{InstanceId: 1, Alias: "host_1", Ip: "10.0.0.1", Port: 22, User: "root", AuthType: "password", Password: "p@ss'\"word\n#x"},
		{InstanceId: 2, Alias: "host_2", Ip: "10.0.0.2", Port: 2222, User: "deploy", AuthType: "key", KeyFile: "/tmp/ops-ansible-xxx/key_host_2"},
	}
	data, err := BuildInventoryYAML(hosts)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("生成的 inventory 不是合法 YAML：%v\n%s", err, string(data))
	}
	all, ok := doc["all"].(map[string]any)
	if !ok {
		t.Fatalf("缺少 all 节点：%v", doc)
	}
	vars, _ := all["vars"].(map[string]any)
	if vars["ansible_ssh_common_args"] != "-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR" {
		t.Fatalf("缺少 client common args：%v", vars)
	}
	hm, _ := all["hosts"].(map[string]any)
	h1, _ := hm["host_1"].(map[string]any)
	if h1["ansible_password"] != "p@ss'\"word\n#x" {
		t.Fatalf("密码未安全序列化：%#v", h1["ansible_password"])
	}
	h2, _ := hm["host_2"].(map[string]any)
	if h2["ansible_ssh_private_key_file"] != "/tmp/ops-ansible-xxx/key_host_2" {
		t.Fatalf("密钥路径异常：%v", h2)
	}
	if _, ok := h2["ansible_password"]; ok {
		t.Fatal("密钥认证不应写 password")
	}
	if _, err := BuildInventoryYAML(nil); err == nil {
		t.Fatal("空目标应报错")
	}
	if _, err := BuildInventoryYAML([]AnsibleTarget{{Alias: "a", AuthType: "key"}}); err == nil {
		t.Fatal("密钥认证缺少 KeyFile 应报错")
	}
}

func TestMinimalAnsibleEnv(t *testing.T) {
	env := MinimalAnsibleEnv("/tmp/ops-ansible-x")
	joined := strings.Join(env, "\n")
	for _, need := range []string{"PATH=", "HOME=/tmp/ops-ansible-x", "TMPDIR=/tmp/ops-ansible-x", "ANSIBLE_CONFIG=/tmp/ops-ansible-x/ansible.cfg", "ANSIBLE_HOST_KEY_CHECKING=False", "ANSIBLE_FORCE_COLOR=0"} {
		if !strings.Contains(joined, need) {
			t.Errorf("环境变量缺少 %q", need)
		}
	}
	for _, forbidden := range []string{"DB_DSN", "JWT_SECRET", "RSA_PRIVATE_KEY"} {
		if strings.Contains(joined, forbidden) {
			t.Errorf("环境变量不应包含 %q", forbidden)
		}
	}
}

func TestValidatePlaybookYAML(t *testing.T) {
	valid := "- name: deploy\n  hosts: all\n  gather_facts: false\n  tasks:\n    - name: ping\n      raw: echo ok\n"
	if err := ValidatePlaybookYAML(valid); err != nil {
		t.Fatalf("合法 Playbook 校验失败：%v", err)
	}
	bad := []string{
		"",
		"name: not-a-list\nhosts: all\n",
		"- name: no-hosts\n",
		"- name: empty-hosts\n  hosts: \"   \"\n",
		"- hosts: 123\n",
		"- name: broken\n  hosts: [unclosed\n",
	}
	for i, content := range bad {
		if err := ValidatePlaybookYAML(content); err == nil {
			t.Errorf("第 %d 个非法 Playbook 应报错：%q", i, content)
		}
	}
}

func TestParseDefaultVarsAndValidateExtraVars(t *testing.T) {
	m, err := ParseDefaultVars(`{"port":80,"enabled":true,"tags":["a","b"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if m["port"] != float64(80) {
		t.Fatalf("解析结果=%v", m)
	}
	if empty, err := ParseDefaultVars(""); err != nil || len(empty) != 0 {
		t.Fatalf("空默认变量应得空 map：%v %v", empty, err)
	}
	if _, err := ParseDefaultVars("[]"); err == nil {
		t.Fatal("非对象默认变量应报错")
	}
	if _, err := ParseDefaultVars(`{"x":{"y":1}}`); err != nil {
		t.Fatalf("嵌套对象应允许：%v", err)
	}
	if err := ValidateExtraVars(map[string]any{"a": "1", "b": []any{"x", "y"}}, map[string]bool{"pwd": true}); err != nil {
		t.Fatalf("合法 extraVars 校验失败：%v", err)
	}
	if err := ValidateExtraVars(map[string]any{"pwd": "x"}, map[string]bool{"pwd": true}); err == nil || !strings.Contains(err.Error(), "敏感变量") {
		t.Fatalf("覆盖敏感变量应报错：%v", err)
	}
	if err := ValidateExtraVars(map[string]any{"x": []any{map[string]any{"a": 1}}}, nil); err == nil {
		t.Fatal("数组嵌套对象应报错")
	}
	many := map[string]any{}
	for i := 0; i < MaxExtraVars+1; i++ {
		many[string(rune('a'+i%26))+strings.Repeat("x", i)] = "v"
	}
	if err := ValidateExtraVars(many, nil); err == nil {
		t.Fatal("超过键数限制应报错")
	}
	if err := ValidateExtraVars(map[string]any{"big": strings.Repeat("x", MaxExtraVarsBytes+1)}, nil); err == nil {
		t.Fatal("超过总大小限制应报错")
	}
}

func TestParsePlayRecap(t *testing.T) {
	output := `PLAY [deploy] ***
TASK [ping] ***
ok: [web-01]
PLAY RECAP *********************************************************************
web-01                     : ok=5    changed=2    unreachable=0    failed=0    skipped=1    rescued=0    ignored=0
web-02                     : ok=3    changed=0    unreachable=1    failed=1    skipped=0    rescued=0    ignored=0
`
	recap := ParsePlayRecap(output)
	if len(recap) != 2 {
		t.Fatalf("recap 条数=%d，期望 2：%+v", len(recap), recap)
	}
	if recap[0].Host != "web-01" || recap[0].Ok != 5 || recap[0].Changed != 2 || recap[0].Skipped != 1 {
		t.Fatalf("第一条解析异常：%+v", recap[0])
	}
	if recap[1].Host != "web-02" || recap[1].Unreachable != 1 || recap[1].Failed != 1 {
		t.Fatalf("第二条解析异常：%+v", recap[1])
	}
	if got := ParsePlayRecap("no recap here"); len(got) != 0 {
		t.Fatalf("无 recap 应返回空：%+v", got)
	}
}

func TestMaskOutput(t *testing.T) {
	out := "password=topsecret token=abc and abc again"
	masked := MaskOutput(out, []string{"abc", "topsecret"})
	if strings.Contains(masked, "topsecret") || strings.Contains(masked, "abc") {
		t.Fatalf("敏感值未完全掩码：%q", masked)
	}
	if !strings.Contains(masked, "******") {
		t.Fatalf("应包含掩码标记：%q", masked)
	}
}

func TestLimitedBuffer(t *testing.T) {
	b := NewLimitedBuffer(5)
	if _, err := b.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	if b.Truncated() {
		t.Fatal("未超限不应标记截断")
	}
	if _, err := b.Write([]byte("defgh")); err != nil {
		t.Fatal(err)
	}
	if !b.Truncated() || b.String() != "abcde" {
		t.Fatalf("截断异常：truncated=%v str=%q", b.Truncated(), b.String())
	}
}

type fakeRunner struct {
	fn func(ctx context.Context, bin string, args, env []string, dir string) ([]byte, int, bool, error)
}

func (f fakeRunner) Run(ctx context.Context, bin string, args, env []string, dir string) ([]byte, int, bool, error) {
	return f.fn(ctx, bin, args, env, dir)
}

func TestRunAnsibleCommand(t *testing.T) {
	ok := RunAnsibleCommand(context.Background(), fakeRunner{fn: func(ctx context.Context, bin string, args, env []string, dir string) ([]byte, int, bool, error) {
		return []byte("ok output"), 0, false, nil
	}}, "ansible-playbook", []string{"x"}, nil, "/tmp")
	if ok.Err != nil || ok.ExitCode != 0 || ok.Output != "ok output" || ok.TimedOut || ok.Cancelled {
		t.Fatalf("成功结果异常：%+v", ok)
	}

	failed := RunAnsibleCommand(context.Background(), fakeRunner{fn: func(ctx context.Context, bin string, args, env []string, dir string) ([]byte, int, bool, error) {
		return []byte("boom"), 2, false, nil
	}}, "ansible-playbook", []string{"x"}, nil, "/tmp")
	if failed.ExitCode != 2 || failed.Output != "boom" || failed.Err != nil {
		t.Fatalf("退出码结果异常：%+v", failed)
	}

	big := RunAnsibleCommand(context.Background(), fakeRunner{fn: func(ctx context.Context, bin string, args, env []string, dir string) ([]byte, int, bool, error) {
		return []byte(strings.Repeat("z", AnsibleOutputLimit+10)), 0, false, nil
	}}, "ansible-playbook", []string{"x"}, nil, "/tmp")
	if !big.Truncated || len(big.Output) > AnsibleOutputLimit {
		t.Fatalf("超长输出截断异常：truncated=%v len=%d", big.Truncated, len(big.Output))
	}

	ctxTimeout, cancelT := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancelT()
	timedOut := RunAnsibleCommand(ctxTimeout, fakeRunner{fn: func(ctx context.Context, bin string, args, env []string, dir string) ([]byte, int, bool, error) {
		<-ctx.Done()
		return []byte("partial"), -1, true, ctx.Err()
	}}, "ansible-playbook", []string{"x"}, nil, "/tmp")
	if !timedOut.TimedOut || timedOut.Cancelled || timedOut.Err != nil {
		t.Fatalf("超时结果异常：%+v", timedOut)
	}

	ctxCancel, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled := RunAnsibleCommand(ctxCancel, fakeRunner{fn: func(ctx context.Context, bin string, args, env []string, dir string) ([]byte, int, bool, error) {
		return nil, -1, false, ctx.Err()
	}}, "ansible-playbook", []string{"x"}, nil, "/tmp")
	if !cancelled.Cancelled || cancelled.TimedOut {
		t.Fatalf("取消结果异常：%+v", cancelled)
	}

	if res := RunAnsibleCommand(context.Background(), nil, "bin", nil, nil, ""); res.Err == nil {
		t.Fatal("runner 为空应返回错误")
	}
}

// TestRunAnsibleCommandRealRunnerTruncated 用真实 execRunner 验证输出超限时
// truncated 能正确回传（修复 LimitedBuffer 上限恰为 limit 导致截断标记恒为 0 的缺陷）。
func TestRunAnsibleCommandRealRunnerTruncated(t *testing.T) {
	res := RunAnsibleCommand(context.Background(), execRunner{}, "sh",
		[]string{"-c", "yes a | head -c 300000"}, MinimalAnsibleEnv("/tmp"), "/tmp")
	if res.Err != nil {
		t.Fatalf("真实 runner 执行失败：%v", res.Err)
	}
	if !res.Truncated {
		t.Fatalf("输出超过 %d 字节应标记 truncated", AnsibleOutputLimit)
	}
	if len(res.Output) != AnsibleOutputLimit {
		t.Fatalf("输出应被截断到 %d 字节，实际 %d", AnsibleOutputLimit, len(res.Output))
	}
}

func TestPlayRecapJSONRoundTrip(t *testing.T) {
	b, err := json.Marshal(ParsePlayRecap("web-01 : ok=1 changed=0 unreachable=0 failed=0 skipped=0"))
	if err != nil {
		t.Fatal(err)
	}
	var hosts []PlayRecapHost
	if err := json.Unmarshal(b, &hosts); err != nil || len(hosts) != 1 || hosts[0].Host != "web-01" {
		t.Fatalf("recap JSON 往返异常：%s %v", string(b), err)
	}
}
