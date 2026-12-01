package instance

import (
	"log"

	"github.com/zhany/ops-go/models"
)

// taskMenuSeed 任务编排模块的菜单与按钮权限种子。
// RequestUrl/RequestMethod 是 Casbin 策略来源，必须填写，否则非超管角色无法获得接口权限。
type taskMenuSeed struct {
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

var taskMenuSeeds = []taskMenuSeed{
	{Name: "任务编排", Key: "taskOrchestration", OrderNum: 5, Path: "/taskOrchestration", Component: "layout/routerView/parent", Type: "M", Icon: "ele-SetUp"},

	{Name: "任务模板", Key: "taskTemplate", ParentKey: "taskOrchestration", OrderNum: 1, Path: "/taskOrchestration/taskTemplate", Component: "taskTemplate/index", Type: "C", Icon: "ele-Document", Perms: "task:template:list", RequestUrl: "/api/task-template/page", RequestMethod: "POST"},
	{Name: "查询任务模板", ParentKey: "taskTemplate", OrderNum: 1, Type: "F", Perms: "task:template:page", RequestUrl: "/api/task-template/page", RequestMethod: "POST"},
	{Name: "新增任务模板", ParentKey: "taskTemplate", OrderNum: 2, Type: "F", Perms: "task:template:add", RequestUrl: "/api/task-template/add", RequestMethod: "POST"},
	{Name: "编辑任务模板", ParentKey: "taskTemplate", OrderNum: 3, Type: "F", Perms: "task:template:edit", RequestUrl: "/api/task-template/edit", RequestMethod: "POST"},
	{Name: "删除任务模板", ParentKey: "taskTemplate", OrderNum: 4, Type: "F", Perms: "task:template:delete", RequestUrl: "/api/task-template/rm/:id", RequestMethod: "DELETE"},
	{Name: "任务模板详情", ParentKey: "taskTemplate", OrderNum: 5, Type: "F", Perms: "task:template:detail", RequestUrl: "/api/task-template/detail", RequestMethod: "POST"},

	{Name: "任务编排管理", Key: "taskPipeline", ParentKey: "taskOrchestration", OrderNum: 2, Path: "/taskOrchestration/taskPipeline", Component: "taskPipeline/index", Type: "C", Icon: "ele-Connection", Perms: "task:pipeline:list", RequestUrl: "/api/task-pipeline/page", RequestMethod: "POST"},
	{Name: "查询任务编排", ParentKey: "taskPipeline", OrderNum: 1, Type: "F", Perms: "task:pipeline:page", RequestUrl: "/api/task-pipeline/page", RequestMethod: "POST"},
	{Name: "新增任务编排", ParentKey: "taskPipeline", OrderNum: 2, Type: "F", Perms: "task:pipeline:add", RequestUrl: "/api/task-pipeline/add", RequestMethod: "POST"},
	{Name: "编辑任务编排", ParentKey: "taskPipeline", OrderNum: 3, Type: "F", Perms: "task:pipeline:edit", RequestUrl: "/api/task-pipeline/edit", RequestMethod: "POST"},
	{Name: "删除任务编排", ParentKey: "taskPipeline", OrderNum: 4, Type: "F", Perms: "task:pipeline:delete", RequestUrl: "/api/task-pipeline/rm/:id", RequestMethod: "DELETE"},
	{Name: "任务编排详情", ParentKey: "taskPipeline", OrderNum: 5, Type: "F", Perms: "task:pipeline:detail", RequestUrl: "/api/task-pipeline/detail", RequestMethod: "POST"},

	{Name: "任务执行", Key: "taskExecution", ParentKey: "taskOrchestration", OrderNum: 3, Path: "/taskOrchestration/taskExecution", Component: "taskExecution/index", Type: "C", Icon: "ele-VideoPlay", Perms: "task:execution:list", RequestUrl: "/api/task-execution/page", RequestMethod: "POST"},
	{Name: "查询执行记录", ParentKey: "taskExecution", OrderNum: 1, Type: "F", Perms: "task:execution:page", RequestUrl: "/api/task-execution/page", RequestMethod: "POST"},
	{Name: "快速执行", ParentKey: "taskExecution", OrderNum: 2, Type: "F", Perms: "task:execution:execute", RequestUrl: "/api/task-execution/execute", RequestMethod: "POST"},
	{Name: "按模板执行", ParentKey: "taskExecution", OrderNum: 3, Type: "F", Perms: "task:execution:execute-template", RequestUrl: "/api/task-execution/execute-template", RequestMethod: "POST"},
	{Name: "按编排执行", ParentKey: "taskExecution", OrderNum: 4, Type: "F", Perms: "task:execution:execute-pipeline", RequestUrl: "/api/task-execution/execute-pipeline", RequestMethod: "POST"},
	{Name: "取消执行", ParentKey: "taskExecution", OrderNum: 5, Type: "F", Perms: "task:execution:cancel", RequestUrl: "/api/task-execution/cancel", RequestMethod: "POST"},
	{Name: "执行详情", ParentKey: "taskExecution", OrderNum: 6, Type: "F", Perms: "task:execution:detail", RequestUrl: "/api/task-execution/detail", RequestMethod: "POST"},
	{Name: "主机执行结果", ParentKey: "taskExecution", OrderNum: 7, Type: "F", Perms: "task:execution:host-result", RequestUrl: "/api/task-execution/host-result", RequestMethod: "POST"},

	{Name: "脚本管理", Key: "taskScript", ParentKey: "taskOrchestration", OrderNum: 4, Path: "/taskOrchestration/script", Component: "script/index", Type: "C", Icon: "ele-DocumentCopy", Perms: "task:script:list", RequestUrl: "/api/script/page", RequestMethod: "POST"},
	{Name: "查询脚本", ParentKey: "taskScript", OrderNum: 1, Type: "F", Perms: "task:script:page", RequestUrl: "/api/script/page", RequestMethod: "POST"},
	{Name: "新增脚本", ParentKey: "taskScript", OrderNum: 2, Type: "F", Perms: "task:script:add", RequestUrl: "/api/script/add", RequestMethod: "POST"},
	{Name: "编辑脚本", ParentKey: "taskScript", OrderNum: 3, Type: "F", Perms: "task:script:edit", RequestUrl: "/api/script/edit", RequestMethod: "POST"},
	{Name: "删除脚本", ParentKey: "taskScript", OrderNum: 4, Type: "F", Perms: "task:script:delete", RequestUrl: "/api/script/rm/:id", RequestMethod: "DELETE"},
	{Name: "脚本详情", ParentKey: "taskScript", OrderNum: 5, Type: "F", Perms: "task:script:detail", RequestUrl: "/api/script/info/:id", RequestMethod: "GET"},
}

// initTaskMenus 初始化任务编排目录、页面与按钮权限，并授权给管理员角色。
// 逐条按名称检查：存量菜单缺失 request_url/request_method 时回填，缺失的补建；重复调用安全。
func initTaskMenus() {
	var adminRole models.SysRole
	hasAdmin := models.DB.Where("id = ?", models.AdminUserId).First(&adminRole).Error == nil
	if !hasAdmin {
		log.Println("未找到管理员角色，跳过任务编排菜单授权")
	}

	idByKey := map[string]int{}
	for _, seed := range taskMenuSeeds {
		key := seed.Key
		if key == "" {
			key = seed.Name
		}

		var menu models.SysMenu
		err := models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&menu).Error
		if err == nil {
			// 老库菜单最初只有 Perms，没有接口地址，这里回填后才能生成 Casbin 策略
			if menu.RequestUrl != seed.RequestUrl || menu.RequestMethod != seed.RequestMethod {
				updateErr := models.DB.Model(&models.SysMenu{}).Where("id = ?", menu.ID).Updates(map[string]interface{}{
					"request_url":    seed.RequestUrl,
					"request_method": seed.RequestMethod,
				}).Error
				if updateErr != nil {
					log.Printf("回填任务编排菜单接口地址失败 [%s]: %v", seed.Name, updateErr)
				}
			}
			idByKey[key] = menu.ID
			grantTaskMenuToAdmin(hasAdmin, adminRole.ID, menu.ID)
			continue
		}

		parentId := 0
		if seed.ParentKey != "" {
			parentId = idByKey[seed.ParentKey]
			if parentId == 0 {
				log.Printf("跳过任务编排菜单 [%s]：父菜单 %s 未就绪", seed.Name, seed.ParentKey)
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
		if createErr := models.DB.Create(&menu).Error; createErr != nil {
			log.Printf("初始化任务编排菜单失败 [%s]: %v", seed.Name, createErr)
			continue
		}
		if menu.ID == 0 {
			var existing models.SysMenu
			if models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&existing).Error == nil {
				menu.ID = existing.ID
			}
		}
		idByKey[key] = menu.ID
		grantTaskMenuToAdmin(hasAdmin, adminRole.ID, menu.ID)
	}
	log.Println("任务编排菜单初始化完成")
}

// grantTaskMenuToAdmin 去重授权管理员角色，使角色权限界面能勾选并生成 Casbin 策略
func grantTaskMenuToAdmin(hasAdmin bool, roleId, menuId int) {
	if !hasAdmin || menuId == 0 {
		return
	}
	var count int64
	if err := models.DB.Model(&models.SysRoleMenu{}).Where("role_id = ? AND menu_id = ?", roleId, menuId).Count(&count).Error; err != nil {
		log.Printf("检查任务编排菜单授权失败 menu=%d: %v", menuId, err)
		return
	}
	if count > 0 {
		return
	}
	if err := models.DB.Create(&models.SysRoleMenu{RoleId: roleId, MenuId: menuId}).Error; err != nil {
		log.Printf("任务编排菜单授权失败 menu=%d: %v", menuId, err)
	}
}
