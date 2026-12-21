package configmgmt

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// DiffResult 行级 unified diff 结果。
type DiffResult struct {
	Unified string `json:"unified"`
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	Changed int    `json:"changed"`
}

type diffOp struct {
	kind byte // ' ' 相同 / '-' 删除 / '+' 新增
	text string
}

// UnifiedDiff 生成带 3 行上下文的行级 unified diff（纯函数，无依赖）。
func UnifiedDiff(fromLabel, toLabel, oldText, newText string) (DiffResult, error) {
	oldNorm := strings.ReplaceAll(oldText, "\r\n", "\n")
	newNorm := strings.ReplaceAll(newText, "\r\n", "\n")
	oldLines, oldTrailing := splitDiffLines(oldNorm)
	newLines, newTrailing := splitDiffLines(newNorm)
	if len(oldLines) > MaxDiffLines || len(newLines) > MaxDiffLines {
		return DiffResult{}, fmt.Errorf("内容行数超过 %d 行，无法对比", MaxDiffLines)
	}
	if fromLabel == "" {
		fromLabel = "a"
	}
	if toLabel == "" {
		toLabel = "b"
	}
	ops := myersDiff(oldLines, newLines)

	added, removed, changed := 0, 0, 0
	for i := 0; i < len(ops); {
		if ops[i].kind == ' ' {
			i++
			continue
		}
		hasAdd, hasDel := false, false
		j := i
		for ; j < len(ops) && ops[j].kind != ' '; j++ {
			switch ops[j].kind {
			case '+':
				hasAdd = true
				added++
			case '-':
				hasDel = true
				removed++
			}
		}
		if hasAdd && hasDel {
			changed++
		}
		i = j
	}

	var b strings.Builder
	fmt.Fprintf(&b, "--- %s\n+++ %s\n", fromLabel, toLabel)
	if added == 0 && removed == 0 {
		return DiffResult{Unified: b.String()}, nil
	}

	type hunkRange struct{ start, end int }
	ranges := make([]hunkRange, 0)
	for i, op := range ops {
		if op.kind == ' ' {
			continue
		}
		s := i - 3
		if s < 0 {
			s = 0
		}
		e := i + 4
		if e > len(ops) {
			e = len(ops)
		}
		if len(ranges) > 0 && s <= ranges[len(ranges)-1].end {
			if e > ranges[len(ranges)-1].end {
				ranges[len(ranges)-1].end = e
			}
		} else {
			ranges = append(ranges, hunkRange{start: s, end: e})
		}
	}

	oldPos := make([]int, len(ops)+1)
	newPos := make([]int, len(ops)+1)
	oldLine, newLine := 1, 1
	for i, op := range ops {
		oldPos[i] = oldLine
		newPos[i] = newLine
		if op.kind != '+' {
			oldLine++
		}
		if op.kind != '-' {
			newLine++
		}
	}
	oldPos[len(ops)] = oldLine
	newPos[len(ops)] = newLine

	for _, r := range ranges {
		oldCount, newCount := 0, 0
		for i := r.start; i < r.end; i++ {
			if ops[i].kind != '+' {
				oldCount++
			}
			if ops[i].kind != '-' {
				newCount++
			}
		}
		oldStart := oldPos[r.start]
		newStart := newPos[r.start]
		if oldCount == 0 {
			oldStart = oldPos[r.start] - 1
			if oldStart < 0 {
				oldStart = 0
			}
		}
		if newCount == 0 {
			newStart = newPos[r.start] - 1
			if newStart < 0 {
				newStart = 0
			}
		}
		fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount)
		for i := r.start; i < r.end; i++ {
			op := ops[i]
			b.WriteByte(op.kind)
			b.WriteString(op.text)
			b.WriteByte('\n')
			needOld := (op.kind == '-' || op.kind == ' ') && !oldTrailing && oldPos[i] == len(oldLines)
			needNew := (op.kind == '+' || op.kind == ' ') && !newTrailing && newPos[i] == len(newLines)
			if needOld || needNew {
				b.WriteString("\\ No newline at end of file\n")
			}
		}
	}
	return DiffResult{Unified: b.String(), Added: added, Removed: removed, Changed: changed}, nil
}

func splitDiffLines(s string) ([]string, bool) {
	if s == "" {
		return []string{}, false
	}
	trailing := strings.HasSuffix(s, "\n")
	body := s
	if trailing {
		body = s[:len(s)-1]
	}
	if body == "" {
		return []string{""}, trailing
	}
	return strings.Split(body, "\n"), trailing
}

// myersDiff 使用 Myers 最短编辑脚本算法求逐行差异。
func myersDiff(a, b []string) []diffOp {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	maxD := n + m
	v := make(map[int]int, 2*maxD+2)
	trace := make([]map[int]int, 0, maxD+1)
	foundD := 0
	found := false
	for d := 0; d <= maxD && !found; d++ {
		snap := make(map[int]int, len(v))
		for k, val := range v {
			snap[k] = val
		}
		trace = append(trace, snap)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[k-1] < v[k+1]) {
				x = v[k+1]
			} else {
				x = v[k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[k] = x
			if x >= n && y >= m {
				found = true
				foundD = d
				break
			}
		}
	}
	rev := make([]diffOp, 0, n+m)
	x, y := n, m
	for d := foundD; d > 0; d-- {
		vv := trace[d]
		k := x - y
		var prevK int
		if k == -d || (k != d && vv[k-1] < vv[k+1]) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := vv[prevK]
		prevY := prevX - prevK
		for x > prevX && y > prevY {
			x--
			y--
			rev = append(rev, diffOp{kind: ' ', text: a[x]})
		}
		if x == prevX {
			y--
			rev = append(rev, diffOp{kind: '+', text: b[y]})
		} else {
			x--
			rev = append(rev, diffOp{kind: '-', text: a[x]})
		}
	}
	for x > 0 && y > 0 {
		x--
		y--
		rev = append(rev, diffOp{kind: ' ', text: a[x]})
	}
	for x > 0 {
		x--
		rev = append(rev, diffOp{kind: '-', text: a[x]})
	}
	for y > 0 {
		y--
		rev = append(rev, diffOp{kind: '+', text: b[y]})
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

// VariableDiff 变量定义差异。
type VariableDiff struct {
	Name   string       `json:"name"`
	Change string       `json:"change"`
	From   *VariableDef `json:"from"`
	To     *VariableDef `json:"to"`
}

// DiffVariableDefs 按 name 键比较变量定义（顺序变化不算变更）。
func DiffVariableDefs(from, to []VariableDef) []VariableDiff {
	fromMap := make(map[string]VariableDef, len(from))
	toMap := make(map[string]VariableDef, len(to))
	nameSet := map[string]bool{}
	for _, d := range from {
		fromMap[d.Name] = d
		nameSet[d.Name] = true
	}
	for _, d := range to {
		toMap[d.Name] = d
		nameSet[d.Name] = true
	}
	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]VariableDiff, 0)
	for _, name := range names {
		f, fok := fromMap[name]
		t, tok := toMap[name]
		switch {
		case !fok && tok:
			tc := t
			out = append(out, VariableDiff{Name: name, Change: "added", From: nil, To: &tc})
		case fok && !tok:
			fc := f
			out = append(out, VariableDiff{Name: name, Change: "removed", From: &fc, To: nil})
		case f != t:
			fc, tc := f, t
			out = append(out, VariableDiff{Name: name, Change: "changed", From: &fc, To: &tc})
		}
	}
	return out
}

// KeyDiff 通用键级差异（Playbook default_vars）。
type KeyDiff struct {
	Name   string `json:"name"`
	Change string `json:"change"`
	From   any    `json:"from"`
	To     any    `json:"to"`
}

// DiffDefaultVars 比较两个 default_vars JSON 对象（按 key，值直接为 JSON 字面量）。
func DiffDefaultVars(from, to map[string]any) []KeyDiff {
	nameSet := map[string]bool{}
	for k := range from {
		nameSet[k] = true
	}
	for k := range to {
		nameSet[k] = true
	}
	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]KeyDiff, 0)
	for _, name := range names {
		f, fok := from[name]
		t, tok := to[name]
		switch {
		case !fok && tok:
			out = append(out, KeyDiff{Name: name, Change: "added", From: nil, To: t})
		case fok && !tok:
			out = append(out, KeyDiff{Name: name, Change: "removed", From: f, To: nil})
		case !reflect.DeepEqual(f, t):
			out = append(out, KeyDiff{Name: name, Change: "changed", From: f, To: t})
		}
	}
	return out
}
