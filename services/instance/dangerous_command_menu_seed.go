package instance

import (
	"log"

	"github.com/zhany/ops-go/models"
)

// dangerousCommandMenuSeed 高危指令管理模块的菜单与按钮权限种子。
// RequestUrl/RequestMethod 是 Casbin 策略来源，必须填写，否则非超管角色无法获得接口权限。
type dangerousCommandMenuSeed struct {
	Name          string
	ParentKey     string
	Key           string
	OrderNum      int
	Path          string
	Component     string
	Type          string
	Icon          string
	Perms         string
	RequestUrl    string
	RequestMethod string
}

var dangerousCommandMenuSeeds = []dangerousCommandMenuSeed{
	{Name: "高危指令管理", Key: "dangerousCommand", OrderNum: 999, Path: "/system/dangerousCommand", Component: "dangerousCommand/index", Type: "C", Icon: "ele-WarningFilled", Perms: "system:dangerousCommand:list", RequestUrl: "/api/dangerousCommand/list", RequestMethod: "POST"},
	{Name: "新增高危指令", ParentKey: "dangerousCommand", OrderNum: 1, Type: "F", Perms: "system:dangerousCommand:add", RequestUrl: "/api/dangerousCommand/add", RequestMethod: "POST"},
	{Name: "编辑高危指令", ParentKey: "dangerousCommand", OrderNum: 2, Type: "F", Perms: "system:dangerousCommand:edit", RequestUrl: "/api/dangerousCommand/edit", RequestMethod: "POST"},
	{Name: "删除高危指令", ParentKey: "dangerousCommand", OrderNum: 3, Type: "F", Perms: "system:dangerousCommand:delete", RequestUrl: "/api/dangerousCommand/rm/:id", RequestMethod: "DELETE"},
	{Name: "启停高危指令", ParentKey: "dangerousCommand", OrderNum: 4, Type: "F", Perms: "system:dangerousCommand:toggle", RequestUrl: "/api/dangerousCommand/changeStatus", RequestMethod: "POST"},
	{Name: "高危指令拦截记录", ParentKey: "dangerousCommand", OrderNum: 5, Type: "F", Perms: "system:dangerousCommand:blockLog", RequestUrl: "/api/dangerousCommand/blockLog/list", RequestMethod: "POST"},
}

// InitDangerousCommandMenu 初始化高危指令管理菜单、按钮权限并授权给管理员角色。
// 逐条按名称检查：已存在的菜单回填缺失的 request_url/request_method（存量库字段为空），
// 缺失的补建；重复调用安全。
func InitDangerousCommandMenu() {
	parentId := findDangerousCommandParentId()
	if parentId == 0 {
		log.Println("未找到任何菜单目录，跳过初始化高危指令菜单")
		return
	}

	var adminRole models.SysRole
	hasAdmin := models.DB.Where("id = ?", models.AdminUserId).First(&adminRole).Error == nil
	if !hasAdmin {
		log.Println("未找到管理员角色，跳过高危指令菜单授权")
	}

	idByKey := map[string]int{}
	for _, seed := range dangerousCommandMenuSeeds {
		key := seed.Key
		if key == "" {
			key = seed.Name
		}

		var menu models.SysMenu
		err := models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&menu).Error
		if err == nil {
			// 存量菜单最初没有填接口地址，这里回填，SyncRolePolicies 才能生成策略
			if menu.RequestUrl != seed.RequestUrl || menu.RequestMethod != seed.RequestMethod {
				updateErr := models.DB.Model(&models.SysMenu{}).Where("id = ?", menu.ID).Updates(map[string]interface{}{
					"request_url":    seed.RequestUrl,
					"request_method": seed.RequestMethod,
				}).Error
				if updateErr != nil {
					log.Printf("回填高危指令菜单接口地址失败 [%s]: %v", seed.Name, updateErr)
				}
			}
			idByKey[key] = menu.ID
			grantDangerousMenuToAdmin(hasAdmin, adminRole.ID, menu.ID)
			continue
		}

		pid := parentId
		if seed.ParentKey != "" {
			pid = idByKey[seed.ParentKey]
			if pid == 0 {
				log.Printf("跳过高危指令菜单 [%s]：父菜单 %s 未就绪", seed.Name, seed.ParentKey)
				continue
			}
		}

		menu = models.SysMenu{
			Name:          seed.Name,
			ParentId:      pid,
			OrderNum:      seed.OrderNum,
			Path:          seed.Path,
			Component:     seed.Component,
			Type:          seed.Type,
			Status:        true,
			KeepAlive:     seed.Type == "C",
			Icon:          seed.Icon,
			Perms:         seed.Perms,
			RequestUrl:    seed.RequestUrl,
			RequestMethod: seed.RequestMethod,
		}
		if createErr := models.DB.Create(&menu).Error; createErr != nil {
			log.Printf("初始化高危指令菜单失败 [%s]: %v", seed.Name, createErr)
			continue
		}
		// name 上有唯一索引，并发创建时按已存在的记录取 ID
		if menu.ID == 0 {
			var existing models.SysMenu
			if models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&existing).Error == nil {
				menu.ID = existing.ID
			}
		}
		idByKey[key] = menu.ID
		grantDangerousMenuToAdmin(hasAdmin, adminRole.ID, menu.ID)
	}
	log.Println("高危指令管理菜单初始化完成")
}

// findDangerousCommandParentId 沿用存量菜单的父级，避免重复初始化时改变菜单位置
func findDangerousCommandParentId() int {
	var menu models.SysMenu
	if err := models.DB.Where("name = ? AND del_flag = ?", "高危指令管理", "0").First(&menu).Error; err == nil && menu.ParentId > 0 {
		return menu.ParentId
	}
	if err := models.DB.Where("type = ? AND del_flag = ? AND status = ?", "M", "0", "1").Order("id asc").First(&menu).Error; err == nil {
		return menu.ID
	}
	return 0
}

// grantDangerousMenuToAdmin 去重授权管理员角色，使角色权限界面能勾选并生成 Casbin 策略
func grantDangerousMenuToAdmin(hasAdmin bool, roleId, menuId int) {
	if !hasAdmin || menuId == 0 {
		return
	}
	var count int64
	if err := models.DB.Model(&models.SysRoleMenu{}).Where("role_id = ? AND menu_id = ?", roleId, menuId).Count(&count).Error; err != nil {
		log.Printf("检查高危指令菜单授权失败 menu=%d: %v", menuId, err)
		return
	}
	if count > 0 {
		return
	}
	if err := models.DB.Create(&models.SysRoleMenu{RoleId: roleId, MenuId: menuId}).Error; err != nil {
		log.Printf("高危指令菜单授权失败 menu=%d: %v", menuId, err)
	}
}
