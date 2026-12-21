package configmgmt

import (
	"strings"
	"testing"
)

func TestUnifiedDiffBasic(t *testing.T) {
	res, err := UnifiedDiff("v2", "v3", "listen 80;\nserver_name old;\nroot /var/www;\n", "listen 80;\nserver_name new;\nroot /var/www;\n")
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 1 || res.Removed != 1 || res.Changed != 1 {
		t.Fatalf("统计 added=%d removed=%d changed=%d", res.Added, res.Removed, res.Changed)
	}
	if !strings.Contains(res.Unified, "--- v2\n+++ v3\n") ||
		!strings.Contains(res.Unified, "-server_name old;\n") ||
		!strings.Contains(res.Unified, "+server_name new;\n") {
		t.Fatalf("unified 内容异常：\n%s", res.Unified)
	}
}

func TestUnifiedDiffSameAndAddRemove(t *testing.T) {
	same, err := UnifiedDiff("a", "b", "a\nb\n", "a\nb\n")
	if err != nil {
		t.Fatal(err)
	}
	if same.Added != 0 || same.Removed != 0 || same.Changed != 0 {
		t.Fatalf("相同内容不应有差异：%+v", same)
	}
	add, err := UnifiedDiff("a", "b", "a\nb\n", "a\nb\nc\n")
	if err != nil {
		t.Fatal(err)
	}
	if add.Added != 1 || add.Removed != 0 || add.Changed != 0 {
		t.Fatalf("纯新增统计错误：%+v", add)
	}
	del, err := UnifiedDiff("a", "b", "a\nb\nc\n", "a\nb\n")
	if err != nil {
		t.Fatal(err)
	}
	if del.Added != 0 || del.Removed != 1 || del.Changed != 0 {
		t.Fatalf("纯删除统计错误：%+v", del)
	}
}

func TestUnifiedDiffNoTrailingNewline(t *testing.T) {
	res, err := UnifiedDiff("a", "b", "old", "new")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Unified, `\ No newline at end of file`) {
		t.Fatalf("缺少无结尾换行标记：\n%s", res.Unified)
	}
}

func TestUnifiedDiffLineLimit(t *testing.T) {
	large := strings.Repeat("x\n", MaxDiffLines+1)
	if _, err := UnifiedDiff("a", "b", large, "y\n"); err == nil {
		t.Fatal("超过行数上限应报错")
	}
}

func TestDiffVariableDefs(t *testing.T) {
	a := VariableDef{Name: "a", Type: VarTypeString, Description: "old"}
	b := VariableDef{Name: "b", Type: VarTypeString}
	c := VariableDef{Name: "c", Type: VarTypeString}
	if diffs := DiffVariableDefs([]VariableDef{a, b, c}, []VariableDef{c, b, a}); len(diffs) != 0 {
		t.Fatalf("顺序变化不应算变更：%+v", diffs)
	}
	changedA := a
	changedA.Sensitive = true
	added := VariableDef{Name: "new", Type: VarTypeNumber, Required: true}
	diffs := DiffVariableDefs([]VariableDef{a, b}, []VariableDef{changedA, added})
	got := map[string]string{}
	for _, d := range diffs {
		got[d.Name] = d.Change
	}
	if got["a"] != "changed" || got["b"] != "removed" || got["new"] != "added" {
		t.Fatalf("变量 diff=%v", got)
	}
}

func TestDiffDefaultVars(t *testing.T) {
	diffs := DiffDefaultVars(map[string]any{"a": "1", "b": float64(2)}, map[string]any{"a": "2", "c": true})
	got := map[string]string{}
	for _, d := range diffs {
		got[d.Name] = d.Change
	}
	if got["a"] != "changed" || got["b"] != "removed" || got["c"] != "added" {
		t.Fatalf("键级 diff=%v", got)
	}
}
