package configmgmt

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var (
	varPathPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)
	varNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)
)

// TemplateVarRef 模板中引用的变量及其首次出现行号。
type TemplateVarRef struct {
	Name string
	Line int
}

type templateFilter struct {
	name   string
	arg    string
	hasArg bool
}

type renderToken struct {
	text    string
	isVar   bool
	varName string
	filters []templateFilter
	line    int
}

// ParsedTemplate 解析后的受限模板（纯数据，不执行任何代码）。
type ParsedTemplate struct {
	tokens []renderToken
	refs   []TemplateVarRef
}

// Vars 返回模板引用的变量（按首次出现顺序，含 host.*）。
func (p *ParsedTemplate) Vars() []TemplateVarRef {
	if p == nil {
		return nil
	}
	out := make([]TemplateVarRef, len(p.refs))
	copy(out, p.refs)
	return out
}

func isTrimSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// ParseTemplate 解析模板：{{ 变量 }}、{{- -}} 空白裁剪、\{{ 转义、过滤器链。
// 不支持 {% if %}/{% for %}，原样当普通文本保留。
func ParseTemplate(content string) (*ParsedTemplate, error) {
	if len(content) > MaxTemplateContentBytes {
		return nil, fmt.Errorf("模板内容不能超过 %dKB", MaxTemplateContentBytes/1024)
	}
	p := &ParsedTemplate{}
	seenRef := map[string]bool{}
	var text strings.Builder
	line := 1

	flush := func(trimLeft bool) {
		s := text.String()
		text.Reset()
		if trimLeft {
			s = strings.TrimRightFunc(s, func(r rune) bool {
				return r == ' ' || r == '\t' || r == '\n' || r == '\r'
			})
		}
		if s != "" {
			p.tokens = append(p.tokens, renderToken{text: s})
		}
	}

	i := 0
	for i < len(content) {
		// 转义：\{{ 输出字面量 {{
		if content[i] == '\\' && i+2 < len(content) && content[i+1] == '{' && content[i+2] == '{' {
			text.WriteString("{{")
			i += 3
			continue
		}
		if content[i] == '{' && i+1 < len(content) && content[i+1] == '{' {
			startI := i
			startLine := line
			j := i + 2
			trimLeft := false
			if j < len(content) && content[j] == '-' {
				trimLeft = true
				j++
			}
			bodyStart := j
			inQuote := false
			escaped := false
			closeIdx := -1
			trimRight := false
			bodyEnd := -1
			for ; j < len(content); j++ {
				c := content[j]
				if inQuote {
					if escaped {
						escaped = false
						continue
					}
					if c == '\\' {
						escaped = true
						continue
					}
					if c == '"' {
						inQuote = false
					}
					continue
				}
				if c == '"' {
					inQuote = true
					continue
				}
				if c == '}' && j+1 < len(content) && content[j+1] == '}' {
					closeIdx = j
					bodyEnd = j
					if bodyEnd > bodyStart && content[bodyEnd-1] == '-' {
						trimRight = true
						bodyEnd--
					}
					break
				}
			}
			if closeIdx < 0 {
				return nil, fmt.Errorf("模板第 %d 行：占位符未闭合（缺少 }}）", startLine)
			}
			flush(trimLeft)
			body := content[bodyStart:bodyEnd]
			varName, filters, err := parsePlaceholderBody(body, startLine)
			if err != nil {
				return nil, err
			}
			p.tokens = append(p.tokens, renderToken{isVar: true, varName: varName, filters: filters, line: startLine})
			if !seenRef[varName] {
				seenRef[varName] = true
				p.refs = append(p.refs, TemplateVarRef{Name: varName, Line: startLine})
			}
			line += strings.Count(content[startI:closeIdx+2], "\n")
			i = closeIdx + 2
			if trimRight {
				for i < len(content) && isTrimSpaceByte(content[i]) {
					if content[i] == '\n' {
						line++
					}
					i++
				}
			}
			continue
		}
		if content[i] == '\n' {
			line++
		}
		text.WriteByte(content[i])
		i++
	}
	flush(false)
	return p, nil
}

func parsePlaceholderBody(body string, line int) (string, []templateFilter, error) {
	parts, err := splitTopLevelPipes(body)
	if err != nil {
		return "", nil, fmt.Errorf("模板第 %d 行：%s", line, err.Error())
	}
	if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
		return "", nil, fmt.Errorf("模板第 %d 行：变量名为空", line)
	}
	varName := strings.TrimSpace(parts[0])
	if !varPathPattern.MatchString(varName) {
		return "", nil, fmt.Errorf("模板第 %d 行：非法变量路径 %q", line, varName)
	}
	filters := make([]templateFilter, 0, len(parts)-1)
	for _, raw := range parts[1:] {
		f, err := parseFilter(strings.TrimSpace(raw))
		if err != nil {
			return "", nil, fmt.Errorf("模板第 %d 行：%s", line, err.Error())
		}
		filters = append(filters, f)
	}
	return varName, filters, nil
}

func splitTopLevelPipes(body string) ([]string, error) {
	parts := make([]string, 0, 2)
	var cur strings.Builder
	inQuote := false
	escaped := false
	for i := 0; i < len(body); i++ {
		c := body[i]
		if inQuote {
			cur.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inQuote = false
			}
			continue
		}
		if c == '"' {
			inQuote = true
			cur.WriteByte(c)
			continue
		}
		if c == '|' {
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	if inQuote {
		return nil, fmt.Errorf("过滤器参数引号未闭合")
	}
	parts = append(parts, cur.String())
	return parts, nil
}

func isFilterNameChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

func parseFilter(expr string) (templateFilter, error) {
	if expr == "" {
		return templateFilter{}, fmt.Errorf("过滤器为空")
	}
	idx := 0
	for idx < len(expr) && isFilterNameChar(expr[idx]) {
		idx++
	}
	name := expr[:idx]
	rest := strings.TrimSpace(expr[idx:])
	if name == "" || !(name[0] >= 'a' && name[0] <= 'z' || name[0] >= 'A' && name[0] <= 'Z' || name[0] == '_') {
		return templateFilter{}, fmt.Errorf("过滤器名称不合法：%q", expr)
	}
	switch name {
	case "upper", "lower", "trim", "quote", "json":
		if rest != "" {
			return templateFilter{}, fmt.Errorf("过滤器 %s 不支持参数", name)
		}
		return templateFilter{name: name}, nil
	case "default":
		if rest == "" {
			return templateFilter{}, fmt.Errorf("过滤器 default 需要字符串参数，如 default(\"80\")")
		}
		if !strings.HasPrefix(rest, "(") || !strings.HasSuffix(rest, ")") {
			return templateFilter{}, fmt.Errorf("过滤器 default 参数格式错误")
		}
		arg, err := parseQuotedLiteral(rest[1 : len(rest)-1])
		if err != nil {
			return templateFilter{}, fmt.Errorf("过滤器 default 参数格式错误：%s", err.Error())
		}
		return templateFilter{name: name, arg: arg, hasArg: true}, nil
	default:
		return templateFilter{}, fmt.Errorf("未知过滤器 %q", name)
	}
}

func parseQuotedLiteral(s string) (string, error) {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", fmt.Errorf("参数必须是双引号字符串")
	}
	inner := s[1 : len(s)-1]
	var b strings.Builder
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if c == '\\' {
			if i+1 >= len(inner) {
				return "", fmt.Errorf("转义不完整")
			}
			nxt := inner[i+1]
			if nxt == '"' || nxt == '\\' {
				b.WriteByte(nxt)
			} else {
				b.WriteByte('\\')
				b.WriteByte(nxt)
			}
			i++
			continue
		}
		if c == '"' {
			return "", fmt.Errorf("字符串内存在未转义的引号")
		}
		b.WriteByte(c)
	}
	return b.String(), nil
}

// Render 渲染模板：values 为变量真实值（host.* 与普通变量同名键）。
// 返回渲染结果与按首次出现顺序的已使用变量名。
func (p *ParsedTemplate) Render(values map[string]string) (string, []string, error) {
	if p == nil {
		return "", nil, fmt.Errorf("模板未解析")
	}
	var out strings.Builder
	used := make([]string, 0)
	seen := map[string]bool{}
	for _, tok := range p.tokens {
		if !tok.isVar {
			out.WriteString(tok.text)
			continue
		}
		v := values[tok.varName]
		for _, f := range tok.filters {
			switch f.name {
			case "upper":
				v = strings.ToUpper(v)
			case "lower":
				v = strings.ToLower(v)
			case "trim":
				v = strings.TrimSpace(v)
			case "quote":
				v = shellQuote(v)
			case "json":
				b, err := json.Marshal(v)
				if err != nil {
					return "", nil, err
				}
				v = string(b)
			case "default":
				if v == "" {
					v = f.arg
				}
			}
		}
		out.WriteString(v)
		if !seen[tok.varName] {
			seen[tok.varName] = true
			used = append(used, tok.varName)
		}
	}
	return out.String(), used, nil
}

// RenderTemplate 解析并渲染模板（便捷函数）。
func RenderTemplate(content string, values map[string]string) (string, []string, error) {
	p, err := ParseTemplate(content)
	if err != nil {
		return "", nil, err
	}
	return p.Render(values)
}

// ExtractVariables 解析模板并返回引用的变量（按首次出现顺序）。
func ExtractVariables(content string) ([]TemplateVarRef, error) {
	p, err := ParseTemplate(content)
	if err != nil {
		return nil, err
	}
	return p.Vars(), nil
}
