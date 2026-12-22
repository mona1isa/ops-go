package logs

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// DescribeCredential 把一次口令/验证码输入概括成「长度 + 不可还原的特征标记」。
// 登录日志绝对不允许留存口令明文，但这些特征足以解释绝大多数「密码明明没错却登录失败」：
// 中文输入法全角、复制粘贴带进来的不可见字符、首尾多余空格。
func DescribeCredential(input string) (length int, flags string) {
	length = utf8.RuneCountInString(input)
	if length == 0 {
		return
	}
	var list []string
	if input != strings.TrimSpace(input) {
		list = append(list, "首尾含空格")
	}
	for _, r := range input {
		switch {
		case r == 0x200B || r == 0x200C || r == 0x200D || r == 0xFEFF || r == 0x00A0 || unicode.IsControl(r):
			// NBSP 与零宽字符既算空白也算脏字符，按脏字符处理，故排在 IsSpace 之前
			list = append(list, "含不可见字符")
		case r == 0x3000 || (r >= 0xFF01 && r <= 0xFF5E):
			list = append(list, "含全角字符")
		case unicode.IsSpace(r):
			// 口令中间的空格是合法字符，不作标记
		case unicode.Is(unicode.Han, r):
			list = append(list, "含中文字符")
		}
	}
	flags = strings.Join(dedupe(list), "、")
	return
}

func dedupe(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}
