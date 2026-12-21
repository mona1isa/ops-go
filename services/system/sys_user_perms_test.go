package system

import (
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/zhany/ops-go/models"
)

// TestGetUserPermsIncludesPageAndButtonMenus 守住权限点来源语义：
// GetUserPerms 只返回「启用角色」关联的「未删除」C 页面与 F 按钮菜单上的 perms；
// M 目录、停用角色、已删除菜单的权限点不返回。
// 需要数据库；DB_AUTOINIT=off 或数据库不可达时跳过（与 sys_user_role_query_test.go 相同模式）。
// 用例在事务内写入临时角色/菜单/关联并回滚，不污染库中数据，不在生产库留下写入。
func TestGetUserPermsIncludesPageAndButtonMenus(t *testing.T) {
	if os.Getenv("DB_AUTOINIT") == "off" {
		t.Skip("DB_AUTOINIT=off，跳过需要数据库的测试")
	}
	for _, p := range []string{".env", "../../.env"} {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			break
		}
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("未配置 DB_DSN，跳过")
	}
	db, err := models.Open(dsn)
	if err != nil {
		t.Skipf("数据库不可达，跳过：%v", err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Skipf("开启事务失败，跳过：%v", tx.Error)
	}
	defer tx.Rollback()

	now := time.Now().UnixNano()
	suffix := strconv.FormatInt(now, 36)
	userId := 900000000 + int(now%1000000)

	enabledRole := models.SysRole{Name: "权限点测试启用角色-" + suffix, Status: "1"}
	enabledRole.DelFlag = "0"
	disabledRole := models.SysRole{Name: "权限点测试停用角色-" + suffix, Status: "0"}
	disabledRole.DelFlag = "0"
	for i, role := range []*models.SysRole{&enabledRole, &disabledRole} {
		if err := tx.Create(role).Error; err != nil {
			t.Fatalf("创建测试角色(%d)失败：%v", i, err)
		}
	}

	menus := []models.SysMenu{
		{Name: "权限点测试C-" + suffix, Type: "C", Perms: "test:page:perm_" + suffix, Status: true},
		{Name: "权限点测试F-" + suffix, Type: "F", Perms: "test:btn:perm_" + suffix, Status: true},
		{Name: "权限点测试M-" + suffix, Type: "M", Perms: "test:dir:perm_" + suffix, Status: true},
		{Name: "权限点测试已删菜单-" + suffix, Type: "C", Perms: "test:deleted:perm_" + suffix, Status: true},
		{Name: "权限点测试停用角色菜单-" + suffix, Type: "C", Perms: "test:disabledrole:perm_" + suffix, Status: true},
	}
	for i := range menus {
		menus[i].DelFlag = "0"
		if i == 3 {
			menus[i].DelFlag = "1" // 已删除菜单
		}
		if err := tx.Create(&menus[i]).Error; err != nil {
			t.Fatalf("创建测试菜单失败：%v", err)
		}
	}

	links := []models.SysRoleMenu{
		{RoleId: enabledRole.ID, MenuId: menus[0].ID},  // 启用角色 + 启用 C 页面
		{RoleId: enabledRole.ID, MenuId: menus[1].ID},  // 启用角色 + 启用 F 按钮
		{RoleId: enabledRole.ID, MenuId: menus[2].ID},  // 启用角色 + M 目录（不返回）
		{RoleId: enabledRole.ID, MenuId: menus[3].ID},  // 启用角色 + 已删菜单（不返回）
		{RoleId: disabledRole.ID, MenuId: menus[4].ID}, // 停用角色 + 启用菜单（不返回）
	}
	for i := range links {
		if err := tx.Create(&links[i]).Error; err != nil {
			t.Fatalf("创建测试角色菜单关联失败：%v", err)
		}
	}
	userLinks := []models.SysUserRole{
		{UserId: userId, RoleId: enabledRole.ID},
		{UserId: userId, RoleId: disabledRole.ID},
	}
	for i := range userLinks {
		if err := tx.Create(&userLinks[i]).Error; err != nil {
			t.Fatalf("创建测试用户角色关联失败：%v", err)
		}
	}

	oldDB := models.DB
	models.DB = tx
	defer func() { models.DB = oldDB }()

	got := map[string]bool{}
	for _, perm := range GetUserPerms(strconv.Itoa(userId)) {
		got[perm] = true
	}
	if !got[menus[0].Perms] {
		t.Errorf("GetUserPerms 应返回 C 页面权限点 %q，实际 %v", menus[0].Perms, got)
	}
	if !got[menus[1].Perms] {
		t.Errorf("GetUserPerms 应返回 F 按钮权限点 %q，实际 %v", menus[1].Perms, got)
	}
	if got[menus[2].Perms] {
		t.Errorf("GetUserPerms 不应返回 M 目录权限点 %q", menus[2].Perms)
	}
	if got[menus[3].Perms] {
		t.Errorf("GetUserPerms 不应返回已删除菜单的权限点 %q", menus[3].Perms)
	}
	if got[menus[4].Perms] {
		t.Errorf("GetUserPerms 不应返回停用角色的权限点 %q", menus[4].Perms)
	}
	if len(got) != 2 {
		t.Errorf("GetUserPerms 应只返回启用角色的 2 个有效权限点，实际 %v", got)
	}
}
