package system

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

func TestInitBaseApiMenusFixesHomeURLAndGrantsPolicies(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.SysMenu{}, &models.SysRoleMenu{}); err != nil {
		t.Fatal(err)
	}
	oldDB := models.DB
	models.DB = db
	defer func() { models.DB = oldDB }()

	// 首页、父菜单与历史错误 URL
	for _, m := range []models.SysMenu{
		{Name: "首页", Type: "C", Status: true},
		{Name: "首页统计接口", ParentId: 1, Type: "F", Status: true, RequestUrl: "api/dashboard/stats", RequestMethod: "GET"},
		{Name: "主机管理", Type: "M", Status: true},
		{Name: "登录凭证", Type: "M", Status: true},
		{Name: "主机分组", Type: "M", Status: true},
		{Name: "资产授权", Type: "M", Status: true},
		{Name: "个人中心", Type: "M", Status: true},
		{Name: "告警事件", Type: "C", Status: true, RequestUrl: "/api/monitor/event/page", RequestMethod: "POST"},
	} {
		if err := db.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}

	InitBaseApiMenus()
	// 重复执行验证幂等
	InitBaseApiMenus()

	var home models.SysMenu
	if err := db.Where("name = ?", "首页统计接口").First(&home).Error; err != nil {
		t.Fatal(err)
	}
	if home.RequestUrl != "/api/dashboard/stats" {
		t.Fatalf("首页统计接口 URL 未修正: %q", home.RequestUrl)
	}

	var menuCount, grantCount int64
	db.Model(&models.SysMenu{}).Where("type = ?", "F").Count(&menuCount)
	if want := int64(len(baseApiPermissionSeeds) + 1); menuCount != want {
		t.Fatalf("F 类型菜单数量不符: got %d, want %d", menuCount, want)
	}
	db.Model(&models.SysRoleMenu{}).Where("role_id = ?", 2).Count(&grantCount)
	if want := int64(len(baseApiPermissionSeeds) + 1); grantCount != want {
		t.Fatalf("opsAdmin 授权数量不符: got %d, want %d", grantCount, want)
	}

	// 每个种子接口都应产生一条策略
	var menus []models.SysMenu
	db.Where("type = ?", "F").Find(&menus)
	policies := policiesOfMenus("role_2", menus)
	if len(policies) != int(menuCount) {
		t.Fatalf("生成策略数量不符: got %d, want %d", len(policies), menuCount)
	}
}
