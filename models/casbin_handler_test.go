package models

import (
	"testing"

	"github.com/casbin/casbin/v2"
)

// TestMakeRoleName 测试角色名称生成
func TestMakeRoleName(t *testing.T) {
	tests := []struct {
		roleId   int
		expected string
	}{
		{1, "role_1"},
		{100, "role_100"},
		{0, "role_0"},
		{-1, "role_-1"},
	}

	// 创建一个临时的 handler 来测试
	handler := &CasbinHandler{}

	for _, test := range tests {
		result := handler.MakeRoleName(test.roleId)
		if result != test.expected {
			t.Errorf("MakeRoleName(%d) = %s, expected %s", test.roleId, result, test.expected)
		}
	}
}

// TestAdminUserId 测试管理员 ID 常量
func TestAdminUserId(t *testing.T) {
	if AdminUserId != 1 {
		t.Errorf("AdminUserId = %d, expected 1", AdminUserId)
	}
}

// TestCasbinMatcherKeyMatch2 验证项目 matcher 同时支持精确路径与 :id 路径参数。
// 删除接口注册为 /rm/:id，运行时收到的是 /rm/5，精确匹配会导致非超管恒 403。
func TestCasbinMatcherKeyMatch2(t *testing.T) {
	e, err := casbin.NewEnforcer("../config/casbin_rbac.conf")
	if err != nil {
		t.Fatalf("加载 Casbin 配置失败: %v", err)
	}
	if _, err := e.AddPolicy("role_2", "/api/script/rm/:id", "DELETE"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddPolicy("role_2", "/api/script/page", "POST"); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		sub, obj, act string
		want          bool
	}{
		{"role_2", "/api/script/rm/5", "DELETE", true},
		{"role_2", "/api/script/rm/abc", "DELETE", true},
		{"role_2", "/api/script/rm/5", "POST", false},
		{"role_2", "/api/script/page", "POST", true},
		{"role_2", "/api/script/page/extra", "POST", false},
		{"role_2", "/api/other/page", "POST", false},
	}
	for _, c := range cases {
		got, err := e.Enforce(c.sub, c.obj, c.act)
		if err != nil {
			t.Fatalf("Enforce(%s, %s, %s): %v", c.sub, c.obj, c.act, err)
		}
		if got != c.want {
			t.Errorf("Enforce(%s, %s, %s) = %v, want %v", c.sub, c.obj, c.act, got, c.want)
		}
	}
}
