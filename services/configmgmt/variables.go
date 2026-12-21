package configmgmt

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// VariableDef 模板变量定义（保存在版本行 variable_defs）。
type VariableDef struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Required     bool   `json:"required"`
	Sensitive    bool   `json:"sensitive"`
	DefaultValue string `json:"defaultValue"`
	Description  string `json:"description"`
}

// VarSetItem 变量集中的一项；敏感项的 Value 在库内为密文。
type VarSetItem struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Sensitive bool   `json:"sensitive"`
}

// VarSetViewItem 变量集接口出参项（敏感值恒为 ******）。
type VarSetViewItem struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Sensitive bool   `json:"sensitive"`
	HasValue  bool   `json:"hasValue"`
}

// VarSourceResult 变量解析结果（敏感值已掩码，不落明文）。
type VarSourceResult struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Required     bool   `json:"required"`
	Sensitive    bool   `json:"sensitive"`
	Source       string `json:"source"`
	Value        string `json:"value"`
	DefaultValue string `json:"defaultValue"`
	Used         bool   `json:"used"`
}

// ParseVariableDefs 解析 variable_defs JSON 文本（空串视为空数组）。
func ParseVariableDefs(raw string) ([]VariableDef, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return []VariableDef{}, nil
	}
	var defs []VariableDef
	if err := json.Unmarshal([]byte(trimmed), &defs); err != nil {
		return nil, fmt.Errorf("变量定义 JSON 格式不合法")
	}
	if defs == nil {
		defs = []VariableDef{}
	}
	return defs, nil
}

// NormalizeVariableValue 按变量类型规范化值（bool 的 1/0 规范为 true/false）。
func NormalizeVariableValue(typ, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	switch typ {
	case VarTypeString:
		return value, nil
	case VarTypeNumber:
		trimmed := strings.TrimSpace(value)
		if _, err := strconv.ParseFloat(trimmed, 64); err != nil {
			return "", fmt.Errorf("期望数字")
		}
		return trimmed, nil
	case VarTypeBool:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "true", "1":
			return "true", nil
		case "false", "0":
			return "false", nil
		default:
			return "", fmt.Errorf("期望 true/false/1/0")
		}
	default:
		return "", fmt.Errorf("不支持的变量类型 %q", typ)
	}
}

// NormalizeVariableDefs 校验并规范化变量定义：名称正则/重名/类型/默认值类型/敏感与默认值互斥。
func NormalizeVariableDefs(defs []VariableDef) ([]VariableDef, error) {
	if len(defs) > MaxVarDefs {
		return nil, fmt.Errorf("变量定义数量不能超过 %d", MaxVarDefs)
	}
	out := make([]VariableDef, 0, len(defs))
	seen := map[string]bool{}
	for i, d := range defs {
		name := strings.TrimSpace(d.Name)
		if !varNamePattern.MatchString(name) {
			return nil, fmt.Errorf("第 %d 个变量名不合法：%q（需字母/下划线开头，仅含字母数字下划线，≤64 字符，不允许点号）", i+1, d.Name)
		}
		if seen[name] {
			return nil, fmt.Errorf("变量定义重名：%s", name)
		}
		seen[name] = true
		typ := strings.TrimSpace(d.Type)
		if typ != VarTypeString && typ != VarTypeNumber && typ != VarTypeBool {
			return nil, fmt.Errorf("变量 %s 的类型不合法：%q（仅支持 string/number/bool）", name, d.Type)
		}
		if len(d.DefaultValue) > MaxVarValueBytes {
			return nil, fmt.Errorf("变量 %s 的默认值不能超过 %d 字节", name, MaxVarValueBytes)
		}
		if d.Sensitive && d.DefaultValue != "" {
			return nil, fmt.Errorf("敏感变量 %s 不能设置默认值，请通过变量集提供", name)
		}
		dv := d.DefaultValue
		if dv != "" {
			nv, err := NormalizeVariableValue(typ, dv)
			if err != nil {
				return nil, fmt.Errorf("变量 %s 的默认值不合法：%s", name, err.Error())
			}
			dv = nv
		}
		d.Name = name
		d.Type = typ
		d.DefaultValue = dv
		out = append(out, d)
	}
	return out, nil
}

// ValidateTemplateVariableRefs 校验模板引用的变量：host.* 仅内建四个；其余必须在 variable_defs 中声明。
func ValidateTemplateVariableRefs(refs []TemplateVarRef, defs []VariableDef) error {
	declared := map[string]bool{}
	for _, d := range defs {
		declared[d.Name] = true
	}
	msgs := make([]string, 0)
	for _, ref := range refs {
		if strings.HasPrefix(ref.Name, "host.") {
			switch ref.Name {
			case "host.id", "host.name", "host.ip", "host.os":
			default:
				msgs = append(msgs, fmt.Sprintf("模板第 %d 行：不支持的变量 %s（仅支持 host.id、host.name、host.ip、host.os）", ref.Line, ref.Name))
			}
			continue
		}
		if !declared[ref.Name] {
			msgs = append(msgs, fmt.Sprintf("模板第 %d 行：变量 %s 未在变量定义中声明", ref.Line, ref.Name))
		}
	}
	if len(msgs) > 0 {
		return errors.New(strings.Join(msgs, "；"))
	}
	return nil
}

// ValidateTemplateContentAndDefs 保存版本/渲染前的模板统一校验。
func ValidateTemplateContentAndDefs(content, defsRaw string) ([]VariableDef, *ParsedTemplate, error) {
	parsed, err := ParseTemplate(content)
	if err != nil {
		return nil, nil, err
	}
	defs, err := ParseVariableDefs(defsRaw)
	if err != nil {
		return nil, nil, err
	}
	norm, err := NormalizeVariableDefs(defs)
	if err != nil {
		return nil, nil, err
	}
	if err := ValidateTemplateVariableRefs(parsed.Vars(), norm); err != nil {
		return nil, nil, err
	}
	return norm, parsed, nil
}

// ValidateVarSetItems 校验变量集变量：名称正则、不可重名、数量/单值长度限制。
func ValidateVarSetItems(items []VarSetItem) error {
	if len(items) > MaxVarDefs {
		return fmt.Errorf("变量数量不能超过 %d", MaxVarDefs)
	}
	seen := map[string]bool{}
	for i, item := range items {
		name := strings.TrimSpace(item.Name)
		if !varNamePattern.MatchString(name) {
			return fmt.Errorf("第 %d 个变量名不合法：%q（需字母/下划线开头，仅含字母数字下划线，≤64 字符，不允许点号）", i+1, item.Name)
		}
		if seen[name] {
			return fmt.Errorf("变量重名：%s", name)
		}
		seen[name] = true
		if len(item.Value) > MaxVarValueBytes {
			return fmt.Errorf("变量 %s 的值不能超过 %d 字节", name, MaxVarValueBytes)
		}
	}
	return nil
}

// ValidateOverridesMap 校验请求覆盖变量：数量 ≤100、单值 ≤4KB、总大小 ≤64KB。
func ValidateOverridesMap(overrides map[string]string) error {
	if len(overrides) > MaxOverrides {
		return fmt.Errorf("覆盖变量数量不能超过 %d", MaxOverrides)
	}
	total := 0
	for k, v := range overrides {
		if len(v) > MaxVarValueBytes {
			return fmt.Errorf("覆盖变量 %s 的值不能超过 %d 字节", k, MaxVarValueBytes)
		}
		total += len(k) + len(v)
	}
	if total > MaxOverridesBytes {
		return fmt.Errorf("覆盖变量总大小不能超过 %dKB", MaxOverridesBytes/1024)
	}
	return nil
}

// MaskSensitive 把非空 secret 按长度降序替换为 ******（只影响展示/审计文本）。
func MaskSensitive(text string, secrets []string) string {
	filtered := make([]string, 0, len(secrets))
	seen := map[string]bool{}
	for _, s := range secrets {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		filtered = append(filtered, s)
	}
	sort.Slice(filtered, func(i, j int) bool {
		if len(filtered[i]) != len(filtered[j]) {
			return len(filtered[i]) > len(filtered[j])
		}
		return filtered[i] < filtered[j]
	})
	out := text
	for _, s := range filtered {
		out = strings.ReplaceAll(out, s, "******")
	}
	return out
}

// MaskSensitiveText 与 MaskSensitive 等价（供 Ansible 输出掩码使用）。
func MaskSensitiveText(text string, secrets []string) string {
	return MaskSensitive(text, secrets)
}

// MaskVarSetItems 将变量集项转为接口视图：敏感值恒为 ******。
func MaskVarSetItems(items []VarSetItem) []VarSetViewItem {
	out := make([]VarSetViewItem, 0, len(items))
	for _, item := range items {
		hasValue := item.Value != ""
		val := item.Value
		if item.Sensitive {
			if hasValue {
				val = "******"
			} else {
				val = ""
			}
		}
		out = append(out, VarSetViewItem{Name: item.Name, Value: val, Sensitive: item.Sensitive, HasValue: hasValue})
	}
	return out
}

// ResolveInput 变量解析输入；VarSet 的存在性决定是否覆盖默认值。
type ResolveInput struct {
	Defs            []VariableDef
	Used            []string
	VarSet          map[string]string
	VarSetSensitive map[string]bool
	Overrides       map[string]string
	Host            map[string]string
}

// ResolveVariables 按 default < varset < override < host 优先级解析变量。
// 返回：展示用结果（敏感值 ******）、真实值映射（供渲染，调用方不得落库/记录）、敏感值列表（供掩码）。
func ResolveVariables(in ResolveInput) (results []VarSourceResult, values map[string]string, secrets []string, err error) {
	defs, err := NormalizeVariableDefs(in.Defs)
	if err != nil {
		return nil, nil, nil, err
	}
	defMap := make(map[string]VariableDef, len(defs))
	for _, d := range defs {
		defMap[d.Name] = d
	}
	usedSet := map[string]bool{}
	usedOrder := make([]string, 0, len(in.Used))
	for _, u := range in.Used {
		if u == "" || usedSet[u] {
			continue
		}
		usedSet[u] = true
		usedOrder = append(usedOrder, u)
	}

	if len(in.Overrides) > 0 {
		if err := ValidateOverridesMap(in.Overrides); err != nil {
			return nil, nil, nil, err
		}
	}
	for name, val := range in.Overrides {
		if strings.HasPrefix(name, "host.") {
			return nil, nil, nil, fmt.Errorf("内建变量 %s 不可覆盖", name)
		}
		def, ok := defMap[name]
		if !ok {
			return nil, nil, nil, fmt.Errorf("覆盖变量 %s 未在变量定义中声明", name)
		}
		if def.Sensitive || in.VarSetSensitive[name] {
			return nil, nil, nil, fmt.Errorf("敏感变量 %s 不能通过请求覆盖，请保存到变量集", name)
		}
		if _, e := NormalizeVariableValue(def.Type, val); e != nil {
			return nil, nil, nil, fmt.Errorf("变量 %s 的值不合法：%s", name, e.Error())
		}
	}

	hostResults := make([]VarSourceResult, 0)
	for _, u := range usedOrder {
		if strings.HasPrefix(u, "host.") {
			switch u {
			case "host.id", "host.name", "host.ip", "host.os":
			default:
				return nil, nil, nil, fmt.Errorf("不支持的变量 %s（仅支持 host.id、host.name、host.ip、host.os）", u)
			}
			if in.Host == nil {
				return nil, nil, nil, fmt.Errorf("该模板引用了 host.* 变量，请选择一台示例主机后再预览")
			}
			hv, ok := in.Host[u]
			if !ok {
				return nil, nil, nil, fmt.Errorf("主机变量 %s 无法解析", u)
			}
			typ := VarTypeString
			if u == "host.id" {
				typ = VarTypeNumber
			}
			hostResults = append(hostResults, VarSourceResult{Name: u, Type: typ, Source: VarSourceHost, Value: hv, Used: true})
			continue
		}
		if _, ok := defMap[u]; !ok {
			return nil, nil, nil, fmt.Errorf("变量 %s 未在变量定义中声明", u)
		}
	}

	values = make(map[string]string, len(defs)+len(hostResults))
	results = make([]VarSourceResult, 0, len(defs)+len(hostResults))
	secretSeen := map[string]bool{}
	var missingRequired, typeErrors []string
	for _, def := range defs {
		value, source := "", VarSourceUnset
		if def.DefaultValue != "" {
			value = def.DefaultValue
			source = VarSourceDefault
		}
		if in.VarSet != nil {
			if v, ok := in.VarSet[def.Name]; ok {
				value = v
				source = VarSourceVarSet
			}
		}
		if in.Overrides != nil {
			if v, ok := in.Overrides[def.Name]; ok {
				value = v
				source = VarSourceOverride
			}
		}
		if value != "" {
			nv, e := NormalizeVariableValue(def.Type, value)
			if e != nil {
				typeErrors = append(typeErrors, fmt.Sprintf("变量 %s 的值不合法：%s", def.Name, e.Error()))
			} else {
				value = nv
			}
		}
		if def.Required && value == "" {
			missingRequired = append(missingRequired, def.Name)
		}
		values[def.Name] = value
		sensitive := def.Sensitive || in.VarSetSensitive[def.Name]
		shown := value
		if sensitive && value != "" {
			shown = "******"
			if !secretSeen[value] {
				secretSeen[value] = true
				secrets = append(secrets, value)
			}
		}
		results = append(results, VarSourceResult{
			Name: def.Name, Type: def.Type, Required: def.Required, Sensitive: sensitive,
			Source: source, Value: shown, DefaultValue: def.DefaultValue, Used: usedSet[def.Name],
		})
	}
	for _, hr := range hostResults {
		values[hr.Name] = hr.Value
		results = append(results, hr)
	}
	var errMsgs []string
	if len(missingRequired) > 0 {
		errMsgs = append(errMsgs, "缺少必填变量："+strings.Join(missingRequired, "、"))
	}
	if len(typeErrors) > 0 {
		errMsgs = append(errMsgs, typeErrors...)
	}
	if len(errMsgs) > 0 {
		return nil, nil, nil, errors.New(strings.Join(errMsgs, "；"))
	}
	return results, values, secrets, nil
}
