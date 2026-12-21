package configmgmt

import (
	"log"

	"github.com/zhany/ops-go/models"
)

// configMenuSeed 配置管理模块菜单与权限种子（1 目录 + 5 页面 + 42 按钮 = 48 条）。
// RequestUrl/RequestMethod 是 Casbin 策略来源，必须与 routers/config_router.go 逐字一致。
type configMenuSeed struct {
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

var configMenuSeeds = []configMenuSeed{
	{Name: "配置管理", Key: "config", OrderNum: 12, Path: "/config", Component: "layout/routerView/parent", Type: "M", Icon: "ele-Notebook"},

	{Name: "配置模板", Key: "template", ParentKey: "config", OrderNum: 1, Path: "/config/template", Component: "config/template/index", Type: "C", Icon: "ele-Document", Perms: "config:template:list", RequestUrl: "/api/config/template/page", RequestMethod: "POST"},
	{Name: "配置模板详情", ParentKey: "template", OrderNum: 1, Type: "F", Perms: "config:template:detail", RequestUrl: "/api/config/template/detail", RequestMethod: "POST"},
	{Name: "新增配置模板", ParentKey: "template", OrderNum: 2, Type: "F", Perms: "config:template:add", RequestUrl: "/api/config/template/add", RequestMethod: "POST"},
	{Name: "编辑配置模板", ParentKey: "template", OrderNum: 3, Type: "F", Perms: "config:template:edit", RequestUrl: "/api/config/template/edit", RequestMethod: "POST"},
	{Name: "删除配置模板", ParentKey: "template", OrderNum: 4, Type: "F", Perms: "config:template:delete", RequestUrl: "/api/config/template/delete", RequestMethod: "POST"},
	{Name: "保存配置模板版本", ParentKey: "template", OrderNum: 5, Type: "F", Perms: "config:template:version-save", RequestUrl: "/api/config/template/version/save", RequestMethod: "POST"},
	{Name: "配置模板版本列表", ParentKey: "template", OrderNum: 6, Type: "F", Perms: "config:template:version-list", RequestUrl: "/api/config/template/version/list", RequestMethod: "POST"},
	{Name: "配置模板版本详情", ParentKey: "template", OrderNum: 7, Type: "F", Perms: "config:template:version-detail", RequestUrl: "/api/config/template/version/detail", RequestMethod: "POST"},
	{Name: "配置模板版本对比", ParentKey: "template", OrderNum: 8, Type: "F", Perms: "config:template:diff", RequestUrl: "/api/config/template/version/diff", RequestMethod: "POST"},
	{Name: "发布配置模板版本", ParentKey: "template", OrderNum: 9, Type: "F", Perms: "config:template:publish", RequestUrl: "/api/config/template/publish", RequestMethod: "POST"},
	{Name: "渲染配置模板预览", ParentKey: "template", OrderNum: 10, Type: "F", Perms: "config:template:preview", RequestUrl: "/api/config/template/render-preview", RequestMethod: "POST"},
	{Name: "配置模板下拉", ParentKey: "template", OrderNum: 11, Type: "F", Perms: "config:template:options", RequestUrl: "/api/config/template/options", RequestMethod: "POST"},

	{Name: "变量集", Key: "variable", ParentKey: "config", OrderNum: 2, Path: "/config/variable", Component: "config/variable/index", Type: "C", Icon: "ele-Key", Perms: "config:var:list", RequestUrl: "/api/config/varset/page", RequestMethod: "POST"},
	{Name: "变量集详情", ParentKey: "variable", OrderNum: 1, Type: "F", Perms: "config:var:detail", RequestUrl: "/api/config/varset/detail", RequestMethod: "POST"},
	{Name: "新增变量集", ParentKey: "variable", OrderNum: 2, Type: "F", Perms: "config:var:add", RequestUrl: "/api/config/varset/add", RequestMethod: "POST"},
	{Name: "编辑变量集", ParentKey: "variable", OrderNum: 3, Type: "F", Perms: "config:var:edit", RequestUrl: "/api/config/varset/edit", RequestMethod: "POST"},
	{Name: "删除变量集", ParentKey: "variable", OrderNum: 4, Type: "F", Perms: "config:var:delete", RequestUrl: "/api/config/varset/delete", RequestMethod: "POST"},
	{Name: "启停变量集", ParentKey: "variable", OrderNum: 5, Type: "F", Perms: "config:var:toggle", RequestUrl: "/api/config/varset/toggle", RequestMethod: "POST"},
	{Name: "变量集下拉", ParentKey: "variable", OrderNum: 6, Type: "F", Perms: "config:var:options", RequestUrl: "/api/config/varset/options", RequestMethod: "POST"},

	{Name: "配置项", Key: "binding", ParentKey: "config", OrderNum: 3, Path: "/config/binding", Component: "config/binding/index", Type: "C", Icon: "ele-Files", Perms: "config:binding:list", RequestUrl: "/api/config/binding/page", RequestMethod: "POST"},
	{Name: "配置项详情", ParentKey: "binding", OrderNum: 1, Type: "F", Perms: "config:binding:detail", RequestUrl: "/api/config/binding/detail", RequestMethod: "POST"},
	{Name: "新增配置项", ParentKey: "binding", OrderNum: 2, Type: "F", Perms: "config:binding:add", RequestUrl: "/api/config/binding/add", RequestMethod: "POST"},
	{Name: "编辑配置项", ParentKey: "binding", OrderNum: 3, Type: "F", Perms: "config:binding:edit", RequestUrl: "/api/config/binding/edit", RequestMethod: "POST"},
	{Name: "删除配置项", ParentKey: "binding", OrderNum: 4, Type: "F", Perms: "config:binding:delete", RequestUrl: "/api/config/binding/delete", RequestMethod: "POST"},
	{Name: "启停配置项", ParentKey: "binding", OrderNum: 5, Type: "F", Perms: "config:binding:toggle", RequestUrl: "/api/config/binding/toggle", RequestMethod: "POST"},
	{Name: "目标主机下拉", ParentKey: "binding", OrderNum: 6, Type: "F", Perms: "config:target:options", RequestUrl: "/api/config/target/options", RequestMethod: "POST"},
	{Name: "配置下发预览", ParentKey: "binding", OrderNum: 7, Type: "F", Perms: "config:deploy:preview", RequestUrl: "/api/config/deploy/preview", RequestMethod: "POST"},

	{Name: "下发记录", Key: "deploy", ParentKey: "config", OrderNum: 4, Path: "/config/deploy", Component: "config/deploy/index", Type: "C", Icon: "ele-Promotion", Perms: "config:deploy:list", RequestUrl: "/api/config/deploy/page", RequestMethod: "POST"},
	{Name: "下发任务详情", ParentKey: "deploy", OrderNum: 1, Type: "F", Perms: "config:deploy:detail", RequestUrl: "/api/config/deploy/detail", RequestMethod: "POST"},
	{Name: "确认配置下发", ParentKey: "deploy", OrderNum: 2, Type: "F", Perms: "config:deploy:confirm", RequestUrl: "/api/config/deploy/confirm", RequestMethod: "POST"},
	{Name: "回滚配置下发", ParentKey: "deploy", OrderNum: 3, Type: "F", Perms: "config:deploy:rollback", RequestUrl: "/api/config/deploy/rollback", RequestMethod: "POST"},

	{Name: "Ansible Playbook", Key: "ansible", ParentKey: "config", OrderNum: 5, Path: "/config/ansible", Component: "config/ansible/index", Type: "C", Icon: "ele-SetUp", Perms: "config:ansible:list", RequestUrl: "/api/config/ansible/page", RequestMethod: "POST"},
	{Name: "Ansible 环境状态", ParentKey: "ansible", OrderNum: 1, Type: "F", Perms: "config:ansible:status", RequestUrl: "/api/config/ansible/status", RequestMethod: "POST"},
	{Name: "Playbook 详情", ParentKey: "ansible", OrderNum: 2, Type: "F", Perms: "config:ansible:detail", RequestUrl: "/api/config/ansible/detail", RequestMethod: "POST"},
	{Name: "新增 Playbook", ParentKey: "ansible", OrderNum: 3, Type: "F", Perms: "config:ansible:add", RequestUrl: "/api/config/ansible/add", RequestMethod: "POST"},
	{Name: "编辑 Playbook", ParentKey: "ansible", OrderNum: 4, Type: "F", Perms: "config:ansible:edit", RequestUrl: "/api/config/ansible/edit", RequestMethod: "POST"},
	{Name: "删除 Playbook", ParentKey: "ansible", OrderNum: 5, Type: "F", Perms: "config:ansible:delete", RequestUrl: "/api/config/ansible/delete", RequestMethod: "POST"},
	{Name: "保存 Playbook 版本", ParentKey: "ansible", OrderNum: 6, Type: "F", Perms: "config:ansible:version-save", RequestUrl: "/api/config/ansible/version/save", RequestMethod: "POST"},
	{Name: "Playbook 版本列表", ParentKey: "ansible", OrderNum: 7, Type: "F", Perms: "config:ansible:version-list", RequestUrl: "/api/config/ansible/version/list", RequestMethod: "POST"},
	{Name: "Playbook 版本详情", ParentKey: "ansible", OrderNum: 8, Type: "F", Perms: "config:ansible:version-detail", RequestUrl: "/api/config/ansible/version/detail", RequestMethod: "POST"},
	{Name: "Playbook 版本对比", ParentKey: "ansible", OrderNum: 9, Type: "F", Perms: "config:ansible:diff", RequestUrl: "/api/config/ansible/version/diff", RequestMethod: "POST"},
	{Name: "发布 Playbook 版本", ParentKey: "ansible", OrderNum: 10, Type: "F", Perms: "config:ansible:publish", RequestUrl: "/api/config/ansible/publish", RequestMethod: "POST"},
	{Name: "Ansible 执行预览", ParentKey: "ansible", OrderNum: 11, Type: "F", Perms: "config:ansible:preview", RequestUrl: "/api/config/ansible/execute-preview", RequestMethod: "POST"},
	{Name: "执行 Playbook", ParentKey: "ansible", OrderNum: 12, Type: "F", Perms: "config:ansible:execute", RequestUrl: "/api/config/ansible/execute", RequestMethod: "POST"},
	{Name: "Ansible 执行记录", ParentKey: "ansible", OrderNum: 13, Type: "F", Perms: "config:ansible:run-list", RequestUrl: "/api/config/ansible/run/page", RequestMethod: "POST"},
	{Name: "Ansible 执行详情", ParentKey: "ansible", OrderNum: 14, Type: "F", Perms: "config:ansible:run-detail", RequestUrl: "/api/config/ansible/run/detail", RequestMethod: "POST"},
	{Name: "取消 Ansible 执行", ParentKey: "ansible", OrderNum: 15, Type: "F", Perms: "config:ansible:cancel", RequestUrl: "/api/config/ansible/run/cancel", RequestMethod: "POST"},
}

// InitConfigMenu 初始化配置管理模块菜单与按钮权限。
// 逐条按名称（del_flag='0'）查重：已存在的回填/校正 request_url/request_method/icon/perms（升级兼容），
// 缺失的补齐；新建菜单授予管理员角色及已拥有其父菜单的角色；重复调用安全。
// 必须在 main.go 中 systemService.SyncRolePolicies() 之前调用。
func InitConfigMenu() {
	if models.DB == nil {
		log.Println("跳过配置管理菜单初始化：数据库未就绪")
		return
	}
	var adminRole models.SysRole
	hasAdmin := models.DB.Where("id = ?", models.AdminUserId).First(&adminRole).Error == nil
	if !hasAdmin {
		log.Println("未找到管理员角色，跳过配置管理菜单的管理员授权")
	}
	idByKey := map[string]int{}
	created := make([]createdConfigMenu, 0)

	for _, seed := range configMenuSeeds {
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
			if seed.Perms != "" && menu.Perms != seed.Perms {
				updates["perms"] = seed.Perms
			}
			if len(updates) > 0 {
				if updateErr := models.DB.Model(&models.SysMenu{}).Where("id = ?", menu.ID).Updates(updates).Error; updateErr != nil {
					log.Printf("回填配置管理菜单信息失败 [%s]: %v", seed.Name, updateErr)
				}
			}
			idByKey[key] = menu.ID
			if hasAdmin {
				grantConfigMenu(adminRole.ID, menu.ID, seed.Name)
			}
			continue
		}

		parentId := 0
		if seed.ParentKey != "" {
			parentId = idByKey[seed.ParentKey]
			if parentId == 0 {
				log.Printf("跳过配置管理菜单初始化 [%s]：父菜单 %s 未创建", seed.Name, seed.ParentKey)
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
			log.Printf("初始化配置管理菜单失败 [%s]: %v", seed.Name, createErr)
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
		created = append(created, createdConfigMenu{menuId: menu.ID, parentId: parentId, name: seed.Name})
		if hasAdmin {
			grantConfigMenu(adminRole.ID, menu.ID, seed.Name)
		}
	}

	if len(created) > 0 {
		grantConfigMenusToParentRoles(created)
		log.Println("配置管理菜单初始化完成")
	}
}

type createdConfigMenu struct {
	menuId   int
	parentId int
	name     string
}

// grantConfigMenusToParentRoles 把新建菜单授予「已拥有其父菜单」的角色。
func grantConfigMenusToParentRoles(created []createdConfigMenu) {
	for _, item := range created {
		if item.parentId <= 0 {
			continue
		}
		var parentRoleIds []int
		if err := models.DB.Model(&models.SysRoleMenu{}).Distinct().
			Where("menu_id = ?", item.parentId).Pluck("role_id", &parentRoleIds).Error; err != nil {
			log.Printf("查询配置管理菜单父级授权角色失败 [%s]: %v", item.name, err)
			continue
		}
		for _, roleId := range parentRoleIds {
			grantConfigMenu(roleId, item.menuId, item.name)
		}
	}
}

func grantConfigMenu(roleId, menuId int, name string) {
	if roleId <= 0 || menuId <= 0 {
		return
	}
	var count int64
	if err := models.DB.Model(&models.SysRoleMenu{}).
		Where("role_id = ? AND menu_id = ?", roleId, menuId).Count(&count).Error; err != nil {
		log.Printf("检查配置管理菜单授权失败 [%s]: %v", name, err)
		return
	}
	if count > 0 {
		return
	}
	if err := models.DB.Create(&models.SysRoleMenu{RoleId: roleId, MenuId: menuId}).Error; err != nil {
		log.Printf("配置管理菜单授权失败 [%s]: %v", name, err)
	}
}
