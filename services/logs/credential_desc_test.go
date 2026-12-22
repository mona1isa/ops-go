package logs

import (
	"strings"
	"testing"
)

func TestDescribeCredential(t *testing.T) {
	cases := []struct {
		name       string
		input      string
		wantLength int
		wantFlags  string
	}{
		{"纯 ASCII 口令", "Abc12345", 8, ""},
		{"中间空格属合法字符", "Abc 12345", 9, ""},
		{"首尾多余空格", " Abc12345 ", 10, "首尾含空格"},
		{"输入法全角", "Ａｂｃ12345", 8, "含全角字符"},
		{"复制带入零宽字符", "Abc​12345", 9, "含不可见字符"},
		{"中文口令", "运维密码1", 5, "含中文字符"},		{"回车未剥离", "Abc12345\r\n", 10, "首尾含空格、含不可见字符"},
		{"空输入", "", 0, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			length, flags := DescribeCredential(c.input)
			if length != c.wantLength {
				t.Errorf("长度 = %d, 期望 %d", length, c.wantLength)
			}
			if flags != c.wantFlags {
				t.Errorf("特征 = %q, 期望 %q", flags, c.wantFlags)
			}
		})
	}
}

// TestDescribeCredentialNoLeak 特征只能是固定文案，不得含输入的任意连续片段
func TestDescribeCredentialNoLeak(t *testing.T) {
	secret := "s3cr3t-超级口令-Ｐａｓｓ　 　"
	_, flags := DescribeCredential(secret)
	if flags == "" {
		t.Fatal("期望识别出特征，实际为空")
	}
	runes := []rune(secret)
	for size := 2; size <= len(runes); size++ {
		for i := 0; i+size <= len(runes); i++ {
			if frag := string(runes[i : i+size]); strings.Contains(flags, frag) {
				t.Fatalf("特征 %q 泄露了输入片段 %q", flags, frag)
			}
		}
	}
}
