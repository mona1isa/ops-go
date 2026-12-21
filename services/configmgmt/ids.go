package configmgmt

import (
	"sort"
	"strconv"
	"strings"
)

// CanonicalIDs 把 ID 数组规范化为 ",1,5,9,"（过滤非正数、去重、升序）；空输入返回 ""。
func CanonicalIDs(ids []int) string {
	seen := make(map[int]struct{}, len(ids))
	clean := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		clean = append(clean, id)
	}
	if len(clean) == 0 {
		return ""
	}
	sort.Ints(clean)
	parts := make([]string, 0, len(clean))
	for _, id := range clean {
		parts = append(parts, strconv.Itoa(id))
	}
	return "," + strings.Join(parts, ",") + ","
}

// ParseIDs 解析规范化 ID 串为升序去重数组。
func ParseIDs(canonical string) []int {
	if canonical == "" {
		return []int{}
	}
	seen := make(map[int]struct{})
	out := make([]int, 0)
	for _, part := range strings.Split(canonical, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	sort.Ints(out)
	return out
}

// ContainsID 判断规范化 ID 串是否包含指定 ID（边界安全：5 不匹配 15/51）。
func ContainsID(canonical string, id int) bool {
	if id <= 0 || canonical == "" {
		return false
	}
	return strings.Contains(canonical, ","+strconv.Itoa(id)+",")
}
