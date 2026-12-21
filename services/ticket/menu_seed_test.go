package ticket

import "testing"

func TestTicketMenuSeeds(t *testing.T) {
	if len(ticketMenuSeeds) != 33 {
		t.Fatalf("菜单种子条数=%d，期望 33（1 目录 + 6 页面 + 26 按钮）", len(ticketMenuSeeds))
	}
	names := map[string]bool{}
	keys := map[string]bool{}
	perms := map[string]bool{}
	urls := map[string]bool{}
	dirCount, pageCount, btnCount := 0, 0, 0
	for _, seed := range ticketMenuSeeds {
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
			if seed.RequestMethod != "POST" {
				t.Errorf("接口 %s 方法应为 POST", seed.RequestUrl)
			}
			if urls[seed.RequestUrl] {
				t.Errorf("request_url 重复：%s", seed.RequestUrl)
			}
			urls[seed.RequestUrl] = true
		}
		if seed.ParentKey != "" && !keys[seed.ParentKey] {
			// 父级必须出现在前面后才能建立 id 映射
			t.Errorf("菜单 %s 的父级 Key %s 未出现在前面", seed.Name, seed.ParentKey)
		}
	}
	if dirCount != 1 || pageCount != 6 || btnCount != 26 {
		t.Errorf("目录/页面/按钮 = %d/%d/%d，期望 1/6/26", dirCount, pageCount, btnCount)
	}
	if len(urls) != 32 {
		t.Errorf("接口数量=%d，期望 32", len(urls))
	}

	// 32 个接口与设计文档 6.2-6.5 清单逐字比对
	expectedUrls := []string{
		"/api/ticket/type/page", "/api/ticket/type/add", "/api/ticket/type/edit",
		"/api/ticket/type/delete", "/api/ticket/type/toggle", "/api/ticket/type/options",
		"/api/ticket/flow/page", "/api/ticket/flow/add", "/api/ticket/flow/edit",
		"/api/ticket/flow/delete", "/api/ticket/flow/toggle", "/api/ticket/flow/options",
		"/api/ticket/mine/page", "/api/ticket/todo/page", "/api/ticket/handled/page",
		"/api/ticket/all/page", "/api/ticket/add", "/api/ticket/edit",
		"/api/ticket/delete", "/api/ticket/submit", "/api/ticket/withdraw",
		"/api/ticket/cancel", "/api/ticket/start-execute", "/api/ticket/complete",
		"/api/ticket/close", "/api/ticket/approve", "/api/ticket/reject",
		"/api/ticket/detail", "/api/ticket/comment/add", "/api/ticket/comment/delete",
		"/api/ticket/stats/overview", "/api/ticket/stats/trend",
	}
	for _, url := range expectedUrls {
		if !urls[url] {
			t.Errorf("菜单种子缺少接口 %s", url)
		}
	}
}
