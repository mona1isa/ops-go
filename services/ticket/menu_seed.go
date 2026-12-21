package ticket

import (
	"log"

	"github.com/zhany/ops-go/models"
)

// ticketMenuSeed 工单模块的菜单与权限种子（1 目录 + 6 页面 + 26 按钮 = 33 条）。
// RequestUrl/RequestMethod 是 Casbin 策略来源，必须与 routers/ticket_router.go 逐字一致。
type ticketMenuSeed struct {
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

var ticketMenuSeeds = []ticketMenuSeed{
	{Name: "工单中心", Key: "ticket", OrderNum: 11, Path: "/ticket", Component: "layout/routerView/parent", Type: "M", Icon: "ele-Ticket"},

	{Name: "我的工单", Key: "mine", ParentKey: "ticket", OrderNum: 1, Path: "/ticket/mine", Component: "ticket/mine/index", Type: "C", Icon: "ele-Document", Perms: "ticket:mine:list", RequestUrl: "/api/ticket/mine/page", RequestMethod: "POST"},
	{Name: "新建工单", ParentKey: "mine", OrderNum: 1, Type: "F", Perms: "ticket:add", RequestUrl: "/api/ticket/add", RequestMethod: "POST"},
	{Name: "编辑工单", ParentKey: "mine", OrderNum: 2, Type: "F", Perms: "ticket:edit", RequestUrl: "/api/ticket/edit", RequestMethod: "POST"},
	{Name: "删除工单", ParentKey: "mine", OrderNum: 3, Type: "F", Perms: "ticket:delete", RequestUrl: "/api/ticket/delete", RequestMethod: "POST"},
	{Name: "提交工单审批", ParentKey: "mine", OrderNum: 4, Type: "F", Perms: "ticket:submit", RequestUrl: "/api/ticket/submit", RequestMethod: "POST"},
	{Name: "工单撤回", ParentKey: "mine", OrderNum: 5, Type: "F", Perms: "ticket:withdraw", RequestUrl: "/api/ticket/withdraw", RequestMethod: "POST"},
	{Name: "工单取消", ParentKey: "mine", OrderNum: 6, Type: "F", Perms: "ticket:cancel", RequestUrl: "/api/ticket/cancel", RequestMethod: "POST"},
	{Name: "工单开始执行", ParentKey: "mine", OrderNum: 7, Type: "F", Perms: "ticket:execute", RequestUrl: "/api/ticket/start-execute", RequestMethod: "POST"},
	{Name: "工单完成", ParentKey: "mine", OrderNum: 8, Type: "F", Perms: "ticket:complete", RequestUrl: "/api/ticket/complete", RequestMethod: "POST"},
	{Name: "工单关闭", ParentKey: "mine", OrderNum: 9, Type: "F", Perms: "ticket:close", RequestUrl: "/api/ticket/close", RequestMethod: "POST"},
	{Name: "工单类型下拉", ParentKey: "mine", OrderNum: 10, Type: "F", Perms: "ticket:type:options", RequestUrl: "/api/ticket/type/options", RequestMethod: "POST"},
	{Name: "工单详情", ParentKey: "mine", OrderNum: 11, Type: "F", Perms: "ticket:detail", RequestUrl: "/api/ticket/detail", RequestMethod: "POST"},
	{Name: "发表工单评论", ParentKey: "mine", OrderNum: 12, Type: "F", Perms: "ticket:comment", RequestUrl: "/api/ticket/comment/add", RequestMethod: "POST"},
	{Name: "删除工单评论", ParentKey: "mine", OrderNum: 13, Type: "F", Perms: "ticket:comment:delete", RequestUrl: "/api/ticket/comment/delete", RequestMethod: "POST"},

	{Name: "待我审批", Key: "todo", ParentKey: "ticket", OrderNum: 2, Path: "/ticket/todo", Component: "ticket/todo/index", Type: "C", Icon: "ele-AlarmClock", Perms: "ticket:todo:list", RequestUrl: "/api/ticket/todo/page", RequestMethod: "POST"},
	{Name: "同意工单审批", ParentKey: "todo", OrderNum: 1, Type: "F", Perms: "ticket:approve", RequestUrl: "/api/ticket/approve", RequestMethod: "POST"},
	{Name: "驳回工单审批", ParentKey: "todo", OrderNum: 2, Type: "F", Perms: "ticket:reject", RequestUrl: "/api/ticket/reject", RequestMethod: "POST"},
	{Name: "经手工单", ParentKey: "todo", OrderNum: 3, Type: "F", Perms: "ticket:handled:list", RequestUrl: "/api/ticket/handled/page", RequestMethod: "POST"},

	{Name: "全部工单", Key: "all", ParentKey: "ticket", OrderNum: 3, Path: "/ticket/all", Component: "ticket/all/index", Type: "C", Icon: "ele-Tickets", Perms: "ticket:all:list", RequestUrl: "/api/ticket/all/page", RequestMethod: "POST"},

	{Name: "工单统计", Key: "stats", ParentKey: "ticket", OrderNum: 4, Path: "/ticket/stats", Component: "ticket/stats/index", Type: "C", Icon: "ele-DataLine", Perms: "ticket:stats:view", RequestUrl: "/api/ticket/stats/overview", RequestMethod: "POST"},
	{Name: "工单趋势统计", ParentKey: "stats", OrderNum: 1, Type: "F", Perms: "ticket:stats:trend", RequestUrl: "/api/ticket/stats/trend", RequestMethod: "POST"},

	{Name: "工单类型", Key: "type", ParentKey: "ticket", OrderNum: 5, Path: "/ticket/type", Component: "ticket/type/index", Type: "C", Icon: "ele-PriceTag", Perms: "ticket:type:list", RequestUrl: "/api/ticket/type/page", RequestMethod: "POST"},
	{Name: "新增工单类型", ParentKey: "type", OrderNum: 1, Type: "F", Perms: "ticket:type:add", RequestUrl: "/api/ticket/type/add", RequestMethod: "POST"},
	{Name: "编辑工单类型", ParentKey: "type", OrderNum: 2, Type: "F", Perms: "ticket:type:edit", RequestUrl: "/api/ticket/type/edit", RequestMethod: "POST"},
	{Name: "删除工单类型", ParentKey: "type", OrderNum: 3, Type: "F", Perms: "ticket:type:delete", RequestUrl: "/api/ticket/type/delete", RequestMethod: "POST"},
	{Name: "启停工单类型", ParentKey: "type", OrderNum: 4, Type: "F", Perms: "ticket:type:toggle", RequestUrl: "/api/ticket/type/toggle", RequestMethod: "POST"},
	{Name: "审批流程下拉", ParentKey: "type", OrderNum: 5, Type: "F", Perms: "ticket:flow:options", RequestUrl: "/api/ticket/flow/options", RequestMethod: "POST"},

	{Name: "审批流程", Key: "flow", ParentKey: "ticket", OrderNum: 6, Path: "/ticket/flow", Component: "ticket/flow/index", Type: "C", Icon: "ele-Share", Perms: "ticket:flow:list", RequestUrl: "/api/ticket/flow/page", RequestMethod: "POST"},
	{Name: "新增审批流程", ParentKey: "flow", OrderNum: 1, Type: "F", Perms: "ticket:flow:add", RequestUrl: "/api/ticket/flow/add", RequestMethod: "POST"},
	{Name: "编辑审批流程", ParentKey: "flow", OrderNum: 2, Type: "F", Perms: "ticket:flow:edit", RequestUrl: "/api/ticket/flow/edit", RequestMethod: "POST"},
	{Name: "删除审批流程", ParentKey: "flow", OrderNum: 3, Type: "F", Perms: "ticket:flow:delete", RequestUrl: "/api/ticket/flow/delete", RequestMethod: "POST"},
	{Name: "启停审批流程", ParentKey: "flow", OrderNum: 4, Type: "F", Perms: "ticket:flow:toggle", RequestUrl: "/api/ticket/flow/toggle", RequestMethod: "POST"},
}

// InitTicketMenu 初始化工单模块菜单与按钮权限。
// 逐条按名称（del_flag='0'）查重：已存在的回填 request_url/request_method/icon（升级兼容并确保 SyncRolePolicies 能生成策略），
// 缺失的补齐；新建菜单授予管理员角色及已拥有其父菜单的角色；重复调用安全。
// 必须在 main.go 中 systemService.SyncRolePolicies() 之前调用。
func InitTicketMenu() {
	if models.DB == nil {
		log.Println("跳过工单菜单初始化：数据库未就绪")
		return
	}
	var adminRole models.SysRole
	hasAdmin := models.DB.Where("id = ?", models.AdminUserId).First(&adminRole).Error == nil
	if !hasAdmin {
		log.Println("未找到管理员角色，跳过工单菜单的管理员授权")
	}
	idByKey := map[string]int{}
	created := make([]createdTicketMenu, 0)

	for _, seed := range ticketMenuSeeds {
		key := seed.Key
		if key == "" {
			key = seed.Name
		}
		var menu models.SysMenu
		err := models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&menu).Error
		if err == nil {
			updates := map[string]any{}
			if menu.RequestUrl != seed.RequestUrl || menu.RequestMethod != seed.RequestMethod {
				updates["request_url"] = seed.RequestUrl
				updates["request_method"] = seed.RequestMethod
			}
			if seed.Icon != "" && menu.Icon != seed.Icon {
				updates["icon"] = seed.Icon
			}
			if len(updates) > 0 {
				if updateErr := models.DB.Model(&models.SysMenu{}).Where("id = ?", menu.ID).Updates(updates).Error; updateErr != nil {
					log.Printf("回填工单菜单信息失败 [%s]: %v", seed.Name, updateErr)
				}
			}
			idByKey[key] = menu.ID
			if hasAdmin {
				grantTicketMenu(adminRole.ID, menu.ID, seed.Name)
			}
			continue
		}

		parentId := 0
		if seed.ParentKey != "" {
			parentId = idByKey[seed.ParentKey]
			if parentId == 0 {
				log.Printf("跳过工单菜单初始化 [%s]：父菜单 %s 未创建", seed.Name, seed.ParentKey)
				continue
			}
		}
		menu = models.SysMenu{
			Name:          seed.Name,
			ParentId:      parentId,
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
		menu.DelFlag = "0"
		if createErr := models.DB.Create(&menu).Error; createErr != nil {
			log.Printf("初始化工单菜单失败 [%s]: %v", seed.Name, createErr)
			continue
		}
		if menu.ID == 0 {
			var existing models.SysMenu
			if queryErr := models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&existing).Error; queryErr == nil {
				menu.ID = existing.ID
			}
		}
		idByKey[key] = menu.ID
		if menu.ID == 0 {
			continue
		}
		created = append(created, createdTicketMenu{menuId: menu.ID, parentId: parentId, name: seed.Name})
		// 新建菜单授予管理员角色
		if hasAdmin {
			grantTicketMenu(adminRole.ID, menu.ID, seed.Name)
		}
	}

	if len(created) > 0 {
		grantTicketMenusToParentRoles(created)
		log.Println("工单中心菜单初始化完成")
	}
}

type createdTicketMenu struct {
	menuId   int
	parentId int
	name     string
}

// grantTicketMenusToParentRoles 把新建菜单授予「已拥有其父菜单」的角色，避免已有模块访问权的角色新增按钮后无入口。
func grantTicketMenusToParentRoles(created []createdTicketMenu) {
	for _, item := range created {
		if item.parentId <= 0 {
			continue
		}
		var parentRoleIds []int
		if err := models.DB.Model(&models.SysRoleMenu{}).Distinct().
			Where("menu_id = ?", item.parentId).Pluck("role_id", &parentRoleIds).Error; err != nil {
			log.Printf("查询工单菜单父级授权角色失败 [%s]: %v", item.name, err)
			continue
		}
		for _, roleId := range parentRoleIds {
			grantTicketMenu(roleId, item.menuId, item.name)
		}
	}
}

func grantTicketMenu(roleId, menuId int, name string) {
	if roleId <= 0 || menuId <= 0 {
		return
	}
	var count int64
	if err := models.DB.Model(&models.SysRoleMenu{}).
		Where("role_id = ? AND menu_id = ?", roleId, menuId).Count(&count).Error; err != nil {
		log.Printf("检查工单菜单授权失败 [%s]: %v", name, err)
		return
	}
	if count > 0 {
		return
	}
	if err := models.DB.Create(&models.SysRoleMenu{RoleId: roleId, MenuId: menuId}).Error; err != nil {
		log.Printf("工单菜单授权失败 [%s]: %v", name, err)
	}
}
