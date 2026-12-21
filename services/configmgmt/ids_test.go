package configmgmt

import (
	"reflect"
	"testing"
)

func TestIDs(t *testing.T) {
	if got := CanonicalIDs([]int{5, 1, 5, 0, -2, 11}); got != ",1,5,11," {
		t.Fatalf("CanonicalIDs 去重排序失败：%q", got)
	}
	if got := CanonicalIDs(nil); got != "" {
		t.Fatalf("CanonicalIDs(空)=%q，期望空串", got)
	}
	if got := ParseIDs(",11,5,"); !reflect.DeepEqual(got, []int{5, 11}) {
		t.Fatalf("ParseIDs=%v，期望 [5 11]", got)
	}
	if got := ParseIDs(""); len(got) != 0 {
		t.Fatalf("ParseIDs(空)=%v，期望空", got)
	}
	if !ContainsID(",1,5,11,", 5) {
		t.Fatal("ContainsID 应匹配 5")
	}
	if ContainsID(",15,", 5) || ContainsID(",51,", 5) {
		t.Fatal("ContainsID 不应被 15/51 误匹配")
	}
	if ContainsID("", 1) || ContainsID(",1,", 0) {
		t.Fatal("ContainsID 空串/非正 ID 应返回 false")
	}
}
