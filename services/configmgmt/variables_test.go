package configmgmt

import (
	"strings"
	"testing"
)

func TestNormalizeVariableDefs(t *testing.T) {
	defs := []VariableDef{
		{Name: "port", Type: VarTypeNumber, DefaultValue: "80"},
		{Name: "on", Type: VarTypeBool, DefaultValue: "1"},
		{Name: "name", Type: VarTypeString},
	}
	norm, err := NormalizeVariableDefs(defs)
	if err != nil {
		t.Fatalf("合法定义校验失败：%v", err)
	}
	if norm[1].DefaultValue != "true" {
		t.Fatalf("bool 1 应规范为 true，得到 %q", norm[1].DefaultValue)
	}
	badCases := [][]VariableDef{
		{{Name: "1bad", Type: VarTypeString}},
		{{Name: "a", Type: VarTypeString}, {Name: "a", Type: VarTypeString}},
		{{Name: "a", Type: "list"}},
		{{Name: "a", Type: VarTypeString, Sensitive: true, DefaultValue: "secret"}},
		{{Name: "a", Type: VarTypeNumber, DefaultValue: "abc"}},
		{{Name: "a.b", Type: VarTypeString}},
	}
	for i, defs := range badCases {
		if _, err := NormalizeVariableDefs(defs); err == nil {
			t.Errorf("第 %d 组非法定义应报错", i)
		}
	}
}

func TestValidateTemplateContentAndDefs(t *testing.T) {
	if _, _, err := ValidateTemplateContentAndDefs("{{ missing }}", "[]"); err == nil || !strings.Contains(err.Error(), "未在变量定义中声明") {
		t.Fatalf("未声明变量应报错，得到 %v", err)
	}
	if _, _, err := ValidateTemplateContentAndDefs("{{ x }}", `[{"name":"x","type":"string","sensitive":true,"defaultValue":"v"}]`); err == nil {
		t.Fatal("敏感变量默认值应报错")
	}
	defs, parsed, err := ValidateTemplateContentAndDefs("{{ x }} {{ host.ip }}", `[{"name":"x","type":"string"},{"name":"unused","type":"string"}]`)
	if err != nil {
		t.Fatalf("合法模板校验失败：%v", err)
	}
	if len(defs) != 2 || len(parsed.Vars()) != 2 {
		t.Fatalf("defs=%d vars=%d", len(defs), len(parsed.Vars()))
	}
}

func TestResolveVariablesPriorityAndMask(t *testing.T) {
	defs := []VariableDef{
		{Name: "a", Type: VarTypeString, DefaultValue: "d"},
		{Name: "b", Type: VarTypeString, DefaultValue: "bd"},
		{Name: "c", Type: VarTypeString},
		{Name: "pwd", Type: VarTypeString, Sensitive: true, Required: true},
	}
	results, values, secrets, err := ResolveVariables(ResolveInput{
		Defs:            defs,
		Used:            []string{"a", "b", "c", "host.ip"},
		VarSet:          map[string]string{"a": "v", "b": "v", "pwd": "s3cr3t"},
		VarSetSensitive: map[string]bool{"pwd": true},
		Overrides:       map[string]string{"b": "o"},
		Host:            map[string]string{"host.ip": "10.0.0.9"},
	})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	byName := map[string]VarSourceResult{}
	for _, r := range results {
		byName[r.Name] = r
	}
	if byName["a"].Source != VarSourceVarSet || byName["a"].Value != "v" {
		t.Fatalf("a=%+v", byName["a"])
	}
	if byName["b"].Source != VarSourceOverride || byName["b"].Value != "o" {
		t.Fatalf("b=%+v", byName["b"])
	}
	if byName["c"].Source != VarSourceUnset || byName["c"].Value != "" {
		t.Fatalf("c=%+v", byName["c"])
	}
	if byName["pwd"].Value != "******" || !byName["pwd"].Sensitive {
		t.Fatalf("敏感变量应掩码：%+v", byName["pwd"])
	}
	if byName["host.ip"].Source != VarSourceHost || values["host.ip"] != "10.0.0.9" {
		t.Fatalf("host=%+v values=%v", byName["host.ip"], values)
	}
	if len(secrets) != 1 || secrets[0] != "s3cr3t" {
		t.Fatalf("secrets=%v", secrets)
	}
}

func TestResolveVariablesErrors(t *testing.T) {
	base := []VariableDef{
		{Name: "req", Type: VarTypeString, Required: true},
		{Name: "num", Type: VarTypeNumber},
		{Name: "pwd", Type: VarTypeString, Sensitive: true},
	}
	cases := []struct {
		name string
		in   ResolveInput
		want string
	}{
		{name: "missing required", in: ResolveInput{Defs: base}, want: "缺少必填变量"},
		{name: "type error", in: ResolveInput{Defs: base, VarSet: map[string]string{"req": "x", "num": "abc"}}, want: "值不合法"},
		{name: "override sensitive", in: ResolveInput{Defs: base, VarSet: map[string]string{"req": "x", "pwd": "s"}, VarSetSensitive: map[string]bool{"pwd": true}, Overrides: map[string]string{"pwd": "x"}}, want: "敏感变量"},
		{name: "undeclared override", in: ResolveInput{Defs: base, VarSet: map[string]string{"req": "x"}, Overrides: map[string]string{"nope": "x"}}, want: "未在变量定义中声明"},
		{name: "host var without host", in: ResolveInput{Defs: base, Used: []string{"host.name"}, VarSet: map[string]string{"req": "x"}}, want: "示例主机"},
		{name: "unknown host var", in: ResolveInput{Defs: base, Used: []string{"host.disk"}, VarSet: map[string]string{"req": "x"}, Host: map[string]string{}}, want: "不支持的变量"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := ResolveVariables(tc.in)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误=%v，期望包含 %q", err, tc.want)
			}
		})
	}
}

func TestMaskSensitive(t *testing.T) {
	got := MaskSensitive("xabcdef y abc z", []string{"abc", "abcdef", "", "abc"})
	if got != "x****** y ****** z" {
		t.Fatalf("掩码结果=%q", got)
	}
	if MaskSensitive("hello", nil) != "hello" {
		t.Fatal("无敏感值不应改动文本")
	}
}

func TestValidateVarSetItemsAndOverrides(t *testing.T) {
	if err := ValidateVarSetItems([]VarSetItem{{Name: "a", Value: "1"}, {Name: "b", Sensitive: true}}); err != nil {
		t.Fatalf("合法变量集校验失败：%v", err)
	}
	if err := ValidateVarSetItems([]VarSetItem{{Name: "a"}, {Name: "a"}}); err == nil {
		t.Fatal("重名应报错")
	}
	if err := ValidateVarSetItems([]VarSetItem{{Name: "a.b"}}); err == nil {
		t.Fatal("点号变量名应报错")
	}
	if err := ValidateOverridesMap(map[string]string{"a": "x"}); err != nil {
		t.Fatalf("合法覆盖校验失败：%v", err)
	}
	if err := ValidateOverridesMap(map[string]string{"a": strings.Repeat("x", MaxVarValueBytes+1)}); err == nil {
		t.Fatal("超长覆盖值应报错")
	}
}
