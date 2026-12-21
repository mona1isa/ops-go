package configmgmt

import (
	"strings"
	"testing"
)

func TestConfigMenuSeeds(t *testing.T) {
	if len(configMenuSeeds) != 48 {
		t.Fatalf("菜单种子条数=%d，期望 48（1 目录 + 5 页面 + 42 按钮）", len(configMenuSeeds))
	}
	names := map[string]bool{}
	keys := map[string]bool{}
	perms := map[string]bool{}
	urls := map[string]bool{}
	dirCount, pageCount, btnCount := 0, 0, 0
	for _, seed := range configMenuSeeds {
		if names[seed.Name] {
			t.Errorf("菜单名称重复：%s", seed.Name)
		}
		names[seed.Name] = true
		if seed.Key != "" {
			if keys[seed.Key] {
				t.Errorf("菜单 Key 重复：%s", seed.Key)
			}
			keys[seed.Key] = true
		}
		switch seed.Type {
		case "M":
			dirCount++
			if seed.ParentKey != "" {
				t.Errorf("目录 %s 不应有父级", seed.Name)
			}
			if seed.Path == "" || seed.Component == "" {
				t.Errorf("目录 %s 必须配置 Path 与 Component", seed.Name)
			}
		case "C":
			pageCount++
			if seed.Path == "" || seed.Component == "" {
				t.Errorf("页面 %s 必须配置 Path 与 Component", seed.Name)
			}
		case "F":
			btnCount++
			if seed.Path != "" || seed.Component != "" {
				t.Errorf("按钮 %s 的 Path/Component 应留空", seed.Name)
			}
		default:
			t.Errorf("未知菜单类型 %s: %s", seed.Name, seed.Type)
		}
		if seed.Type != "M" {
			if seed.Perms == "" {
				t.Errorf("菜单 %s 缺少 perms", seed.Name)
			} else if perms[seed.Perms] {
				t.Errorf("perms 重复：%s", seed.Perms)
			}
			perms[seed.Perms] = true
		}
		if seed.RequestUrl != "" {
			if !strings.HasPrefix(seed.RequestUrl, "/api/config/") {
				t.Errorf("接口 %s 未以 /api/config/ 开头", seed.RequestUrl)
			}
			if seed.RequestMethod != "POST" {
				t.Errorf("接口 %s 方法应为 POST", seed.RequestUrl)
			}
			if urls[seed.RequestUrl] {
				t.Errorf("request_url 重复：%s", seed.RequestUrl)
			}
			urls[seed.RequestUrl] = true
		} else if seed.Type != "M" {
			t.Errorf("菜单 %s 缺少 request_url", seed.Name)
		}
		if seed.ParentKey != "" && !keys[seed.ParentKey] {
			t.Errorf("菜单 %s 的父级 Key %s 未出现在前面", seed.Name, seed.ParentKey)
		}
	}
	if dirCount != 1 || pageCount != 5 || btnCount != 42 {
		t.Errorf("目录/页面/按钮 = %d/%d/%d，期望 1/5/42", dirCount, pageCount, btnCount)
	}
	if len(urls) != 47 {
		t.Errorf("接口数量=%d，期望 47", len(urls))
	}
	expectedUrls := []string{
		"/api/config/target/options", "/api/config/ansible/status",
		"/api/config/template/page", "/api/config/template/detail", "/api/config/template/add",
		"/api/config/template/edit", "/api/config/template/delete", "/api/config/template/version/save",
		"/api/config/template/version/list", "/api/config/template/version/detail", "/api/config/template/version/diff",
		"/api/config/template/publish", "/api/config/template/render-preview", "/api/config/template/options",
		"/api/config/varset/page", "/api/config/varset/detail", "/api/config/varset/add",
		"/api/config/varset/edit", "/api/config/varset/delete", "/api/config/varset/toggle", "/api/config/varset/options",
		"/api/config/binding/page", "/api/config/binding/detail", "/api/config/binding/add",
		"/api/config/binding/edit", "/api/config/binding/delete", "/api/config/binding/toggle",
		"/api/config/deploy/preview", "/api/config/deploy/confirm", "/api/config/deploy/page",
		"/api/config/deploy/detail", "/api/config/deploy/rollback",
		"/api/config/ansible/page", "/api/config/ansible/detail", "/api/config/ansible/add",
		"/api/config/ansible/edit", "/api/config/ansible/delete", "/api/config/ansible/version/save",
		"/api/config/ansible/version/list", "/api/config/ansible/version/detail", "/api/config/ansible/version/diff",
		"/api/config/ansible/publish", "/api/config/ansible/execute-preview", "/api/config/ansible/execute",
		"/api/config/ansible/run/page", "/api/config/ansible/run/detail", "/api/config/ansible/run/cancel",
	}
	for _, url := range expectedUrls {
		if !urls[url] {
			t.Errorf("菜单种子缺少接口 %s", url)
		}
	}
}
