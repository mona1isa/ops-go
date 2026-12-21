package middleware

import (
	"strings"
	"testing"
)

func TestMaskConfigVarSetParams(t *testing.T) {
	body := `{"name":"prod","vars":[{"name":"pwd","value":"topsecret","sensitive":true},{"name":"port","value":"80","sensitive":false}]}`
	masked := maskConfigVarSetParams([]byte(body))
	if strings.Contains(masked, "topsecret") {
		t.Fatalf("敏感值未脱敏：%s", masked)
	}
	if !strings.Contains(masked, `"value":"******"`) || !strings.Contains(masked, `"value":"80"`) || !strings.Contains(masked, `"name":"prod"`) {
		t.Fatalf("脱敏后内容异常：%s", masked)
	}
	if got := maskConfigVarSetParams([]byte("not-json")); strings.Contains(got, "not-json") {
		t.Fatalf("解析失败时不应保留原始请求体：%s", got)
	}
	if got := maskConfigVarSetParams([]byte(`{"pageNum":1}`)); got != `{"pageNum":1}` {
		t.Fatalf("无 vars 字段应保持原样：%s", got)
	}
	if got := maskConfigVarSetParams(nil); got != "" {
		t.Fatalf("空请求体应返回空串：%q", got)
	}
}
