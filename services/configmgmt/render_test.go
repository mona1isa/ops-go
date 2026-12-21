package configmgmt

import (
	"reflect"
	"strings"
	"testing"
)

func TestRenderBasicAndFilters(t *testing.T) {
	cases := []struct {
		name   string
		tpl    string
		values map[string]string
		want   string
	}{
		{name: "plain vars", tpl: "listen {{ port }};\nserver_name {{ server_name }};", values: map[string]string{"port": "80", "server_name": "example.com"}, want: "listen 80;\nserver_name example.com;"},
		{name: "host builtin", tpl: "{{ host.name }} {{ host.ip }}", values: map[string]string{"host.name": "web-01", "host.ip": "10.0.0.5"}, want: "web-01 10.0.0.5"},
		{name: "trim space", tpl: "a \n {{- name -}} \nb", values: map[string]string{"name": "x"}, want: "axb"},
		{name: "escape", tpl: `\{{ literal }}`, values: map[string]string{}, want: "{{ literal }}"},
		{name: "upper", tpl: "{{ v | upper }}", values: map[string]string{"v": "ab"}, want: "AB"},
		{name: "lower", tpl: "{{ v | lower }}", values: map[string]string{"v": "AB"}, want: "ab"},
		{name: "trim", tpl: "{{ v | trim }}", values: map[string]string{"v": "  ab  "}, want: "ab"},
		{name: "quote", tpl: "{{ v | quote }}", values: map[string]string{"v": "a'b"}, want: `'a'"'"'b'`},
		{name: "json", tpl: "{{ v | json }}", values: map[string]string{"v": `a"b`}, want: `"a\"b"`},
		{name: "default unset", tpl: "{{ v | default(\"80\") }}", values: map[string]string{}, want: "80"},
		{name: "default empty", tpl: "{{ v | default(\"80\") }}", values: map[string]string{"v": ""}, want: "80"},
		{name: "default set", tpl: "{{ v | default(\"80\") }}", values: map[string]string{"v": "8080"}, want: "8080"},
		{name: "filter chain", tpl: "{{ v | trim | upper }}", values: map[string]string{"v": " ab "}, want: "AB"},
		{name: "control syntax kept", tpl: "{% if x %}hi{% endif %}", values: map[string]string{}, want: "{% if x %}hi{% endif %}"},
		{name: "default escaped quote", tpl: `{{ v | default("a\"b") }}`, values: map[string]string{}, want: `a"b`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := RenderTemplate(tc.tpl, tc.values)
			if err != nil {
				t.Fatalf("渲染失败：%v", err)
			}
			if got != tc.want {
				t.Fatalf("渲染结果=%q，期望 %q", got, tc.want)
			}
		})
	}
}

func TestRenderUsedOrderAndExtract(t *testing.T) {
	_, used, err := RenderTemplate("{{ b }} {{ a }} {{ b }}", map[string]string{"a": "1", "b": "2"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(used, []string{"b", "a"}) {
		t.Fatalf("used=%v，期望 [b a]", used)
	}
	refs, err := ExtractVariables("{{ a }}\n{{ host.ip }} {{ a }}")
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 2 || refs[0].Name != "a" || refs[0].Line != 1 || refs[1].Name != "host.ip" || refs[1].Line != 2 {
		t.Fatalf("refs=%+v", refs)
	}
}

func TestRenderErrors(t *testing.T) {
	cases := []struct {
		name string
		tpl  string
		want string
	}{
		{name: "unclosed", tpl: "line1\n{{ name", want: "模板第 2 行"},
		{name: "bad path", tpl: "{{ a-b }}", want: "非法变量路径"},
		{name: "unknown filter", tpl: "{{ name | nope }}", want: "未知过滤器"},
		{name: "default bad arg", tpl: "{{ name | default(80) }}", want: "default"},
		{name: "empty var", tpl: "{{ }}", want: "变量名为空"},
		{name: "filter arg not allowed", tpl: "{{ name | upper(\"x\") }}", want: "不支持参数"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseTemplate(tc.tpl)
			if err == nil {
				t.Fatalf("期望解析失败，得到 nil")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误=%q，期望包含 %q", err.Error(), tc.want)
			}
		})
	}
}

func TestRenderContentLimit(t *testing.T) {
	large := strings.Repeat("a", MaxTemplateContentBytes+1)
	if _, err := ParseTemplate(large); err == nil {
		t.Fatal("超长模板应报错")
	}
}
