package system

import (
	"log"

	"github.com/zhany/ops-go/models"
)

// baseApiPermissionSeed 页面加载必需但曾未登记在 sys_menu 中的基础接口。
// Casbin 策略只由 sys_menu 的 request_url/request_method 生成，缺失会导致
// 用户即使被授予页面菜单，点击页面时仍收到 403「无权限访问」。
type baseApiPermissionSeed struct {
	Name          string
	ParentName    string
	OrderNum      int
	Perms         string
	RequestUrl    string
	RequestMethod string
}

var baseApiPermissionSeeds = []baseApiPermissionSeed{
	{Name: "主机分页列表", ParentName: "主机管理", OrderNum: 30, Perms: "instance:page", RequestUrl: "/api/instance/page", RequestMethod: "POST"},
	{Name: "凭证分页列表", ParentName: "登录凭证", OrderNum: 30, Perms: "keys:page", RequestUrl: "/api/keys/page", RequestMethod: "POST"},
	{Name: "按系统类型查询可用凭证", ParentName: "登录凭证", OrderNum: 31, Perms: "keys:available:osType", RequestUrl: "/api/keys/available/listBy/osType", RequestMethod: "POST"},
	{Name: "主机分组树", ParentName: "主机分组", OrderNum: 30, Perms: "group:tree", RequestUrl: "/api/group/tree", RequestMethod: "GET"},
	{Name: "分组主机分页", ParentName: "主机分组", OrderNum: 31, Perms: "group:instance:page", RequestUrl: "/api/group/instances/page", RequestMethod: "POST"},
	{Name: "分组可用主机", ParentName: "主机分组", OrderNum: 32, Perms: "group:instance:available", RequestUrl: "/api/group/instances/available", RequestMethod: "POST"},
	{Name: "分组主机操作", ParentName: "主机分组", OrderNum: 33, Perms: "group:instance:ops", RequestUrl: "/api/group/instance/ops", RequestMethod: "POST"},
	{Name: "新增分组", ParentName: "主机分组", OrderNum: 34, Perms: "group:add", RequestUrl: "/api/group/add", RequestMethod: "POST"},
	{Name: "编辑分组", ParentName: "主机分组", OrderNum: 35, Perms: "group:edit", RequestUrl: "/api/group/edit", RequestMethod: "POST"},
	{Name: "删除分组", ParentName: "主机分组", OrderNum: 36, Perms: "group:rm", RequestUrl: "/api/group/rm/:id", RequestMethod: "DELETE"},
	{Name: "扫描网段主机", ParentName: "主机分组", OrderNum: 37, Perms: "group:sync:scan", RequestUrl: "/api/group/sync/scan", RequestMethod: "POST"},
	{Name: "保存扫描主机", ParentName: "主机分组", OrderNum: 38, Perms: "group:sync:save", RequestUrl: "/api/group/sync/save", RequestMethod: "POST"},
	{Name: "用户主机授权分页", ParentName: "资产授权", OrderNum: 30, Perms: "asset:auth:page", RequestUrl: "/api/user/instance/auth/pageUserInstances", RequestMethod: "POST"},
	{Name: "MFA状态查询", ParentName: "个人中心", OrderNum: 30, Perms: "mfa:status", RequestUrl: "/api/user/mfa/status", RequestMethod: "GET"},
}

// InitBaseApiMenus 修正首页统计接口 URL，并补齐基础接口权限菜单及其对内置角色的授权。
// 必须在 SyncRolePolicies 之前调用；按名称/接口幂等，重复执行安全。
func InitBaseApiMenus() {
	// 首页统计接口菜单历史上漏了前导斜杠，导致 Casbin keyMatch2 无法匹配 /api/dashboard/stats
	if err := models.DB.Model(&models.SysMenu{}).
		Where("request_url = ? AND del_flag = ?", "api/dashboard/stats", "0").
		Update("request_url", "/api/dashboard/stats").Error; err != nil {
		log.Printf("修正首页统计接口 URL 失败: %v", err)
	}

	// 已存在的「告警事件」页面菜单是监控告警页加载必需的接口权限，补齐给 opsAdmin
	grantMenuByNameToRole("告警事件", 2)

	for _, seed := range baseApiPermissionSeeds {
		var menu models.SysMenu
		err := models.DB.Where("request_url = ? AND request_method = ? AND del_flag = ?",
			seed.RequestUrl, seed.RequestMethod, "0").First(&menu).Error
		if err != nil {
			parentId := findMenuIdByName(seed.ParentName)
			menu = models.SysMenu{
				Name:          seed.Name,
				ParentId:      parentId,
				OrderNum:      seed.OrderNum,
				Type:          "F",
				Status:        true,
				Perms:         seed.Perms,
				RequestUrl:    seed.RequestUrl,
				RequestMethod: seed.RequestMethod,
			}
			if err := models.DB.Create(&menu).Error; err != nil {
				log.Printf("初始化基础接口权限菜单失败 [%s]: %v", seed.Name, err)
				continue
			}
		}
		for _, roleId := range []int{models.AdminUserId, 2} {
			grantMenuToRole(menu.ID, roleId)
		}
	}
}

func findMenuIdByName(name string) int {
	var menu models.SysMenu
	if err := models.DB.Where("name = ? AND del_flag = ?", name, "0").First(&menu).Error; err != nil {
		return 0
	}
	return menu.ID
}

func grantMenuByNameToRole(name string, roleId int) {
	id := findMenuIdByName(name)
	if id > 0 {
		grantMenuToRole(id, roleId)
	}
}

func grantMenuToRole(menuId, roleId int) {
	if menuId <= 0 {
		return
	}
	var count int64
	if err := models.DB.Model(&models.SysRoleMenu{}).
		Where("role_id = ? AND menu_id = ?", roleId, menuId).Count(&count).Error; err != nil {
		log.Printf("查询角色菜单授权失败 [%d,%d]: %v", roleId, menuId, err)
		return
	}
	if count > 0 {
		return
	}
	if err := models.DB.Create(&models.SysRoleMenu{RoleId: roleId, MenuId: menuId}).Error; err != nil {
		log.Printf("授权基础接口菜单失败 [%d,%d]: %v", roleId, menuId, err)
	}
}
