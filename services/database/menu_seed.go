package database

import (
	"log"

	"github.com/zhany/ops-go/models"
)

// databaseMenuSeed 数据库运维模块的菜单与权限种子。
// RequestUrl/RequestMethod 是 Casbin 策略来源，必须填写，否则非超管角色无法被授予接口权限。
type databaseMenuSeed struct {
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

var databaseMenuSeeds = []databaseMenuSeed{
	{Name: "数据库运维", Key: "database", OrderNum: 9, Path: "/database", Component: "layout/routerView/parent", Type: "M", Icon: "ele-Coordinate"},

	{Name: "数据库实例", Key: "dbInstance", ParentKey: "database", OrderNum: 1, Path: "/database/instance", Component: "database/instance/index", Type: "C", Icon: "ele-Histogram", Perms: "database:instance:list", RequestUrl: "/api/database/instance/page", RequestMethod: "POST"},
	{Name: "新增数据库实例", ParentKey: "dbInstance", OrderNum: 1, Type: "F", Perms: "database:instance:add", RequestUrl: "/api/database/instance/add", RequestMethod: "POST"},
	{Name: "编辑数据库实例", ParentKey: "dbInstance", OrderNum: 2, Type: "F", Perms: "database:instance:edit", RequestUrl: "/api/database/instance/edit", RequestMethod: "POST"},
	{Name: "删除数据库实例", ParentKey: "dbInstance", OrderNum: 3, Type: "F", Perms: "database:instance:delete", RequestUrl: "/api/database/instance/delete", RequestMethod: "POST"},
	{Name: "启停数据库实例", ParentKey: "dbInstance", OrderNum: 4, Type: "F", Perms: "database:instance:toggle", RequestUrl: "/api/database/instance/toggle", RequestMethod: "POST"},
	{Name: "测试数据库连接", ParentKey: "dbInstance", OrderNum: 5, Type: "F", Perms: "database:instance:test", RequestUrl: "/api/database/instance/test", RequestMethod: "POST"},
	{Name: "数据库实例下拉列表", ParentKey: "dbInstance", OrderNum: 6, Type: "F", Perms: "database:instance:options", RequestUrl: "/api/database/instance/options", RequestMethod: "POST"},

	{Name: "SQL 查询", Key: "dbQuery", ParentKey: "database", OrderNum: 2, Path: "/database/query", Component: "database/query/index", Type: "C", Icon: "ele-Tickets", Perms: "database:query:list", RequestUrl: "/api/database/query/log-page", RequestMethod: "POST"},
	{Name: "执行 SQL 查询", ParentKey: "dbQuery", OrderNum: 1, Type: "F", Perms: "database:query:execute", RequestUrl: "/api/database/query/execute", RequestMethod: "POST"},
	{Name: "允许写操作", ParentKey: "dbQuery", OrderNum: 2, Type: "F", Perms: "database:query:write", RequestUrl: "/api/database/query/execute", RequestMethod: "POST"},
	{Name: "查询执行历史", ParentKey: "dbQuery", OrderNum: 3, Type: "F", Perms: "database:query:log", RequestUrl: "/api/database/query/log-page", RequestMethod: "POST"},

	{Name: "备份恢复", Key: "dbBackup", ParentKey: "database", OrderNum: 3, Path: "/database/backup", Component: "database/backup/index", Type: "C", Icon: "ele-FolderChecked", Perms: "database:backup:list", RequestUrl: "/api/database/backup/record-page", RequestMethod: "POST"},
	{Name: "新增备份策略", ParentKey: "dbBackup", OrderNum: 1, Type: "F", Perms: "database:backup:policy-add", RequestUrl: "/api/database/backup/policy-add", RequestMethod: "POST"},
	{Name: "编辑备份策略", ParentKey: "dbBackup", OrderNum: 2, Type: "F", Perms: "database:backup:policy-edit", RequestUrl: "/api/database/backup/policy-edit", RequestMethod: "POST"},
	{Name: "删除备份策略", ParentKey: "dbBackup", OrderNum: 3, Type: "F", Perms: "database:backup:policy-delete", RequestUrl: "/api/database/backup/policy-delete", RequestMethod: "POST"},
	{Name: "启停备份策略", ParentKey: "dbBackup", OrderNum: 4, Type: "F", Perms: "database:backup:policy-toggle", RequestUrl: "/api/database/backup/policy-toggle", RequestMethod: "POST"},
	{Name: "立即备份", ParentKey: "dbBackup", OrderNum: 5, Type: "F", Perms: "database:backup:run", RequestUrl: "/api/database/backup/run", RequestMethod: "POST"},
	{Name: "删除备份记录", ParentKey: "dbBackup", OrderNum: 6, Type: "F", Perms: "database:backup:record-delete", RequestUrl: "/api/database/backup/record-delete", RequestMethod: "POST"},
	{Name: "下载备份", ParentKey: "dbBackup", OrderNum: 7, Type: "F", Perms: "database:backup:download", RequestUrl: "/api/database/backup/download", RequestMethod: "POST"},
	{Name: "恢复预览", ParentKey: "dbBackup", OrderNum: 8, Type: "F", Perms: "database:backup:restore-preview", RequestUrl: "/api/database/backup/restore-preview", RequestMethod: "POST"},

	{Name: "数据库监控", Key: "dbMonitor", ParentKey: "database", OrderNum: 4, Path: "/database/monitor", Component: "database/monitor/index", Type: "C", Icon: "ele-DataLine", Perms: "database:monitor:view", RequestUrl: "/api/database/monitor/current", RequestMethod: "POST"},
	{Name: "监控历史趋势", ParentKey: "dbMonitor", OrderNum: 1, Type: "F", Perms: "database:monitor:history", RequestUrl: "/api/database/monitor/history", RequestMethod: "POST"},
}

// InitDatabaseMenu 初始化数据库运维菜单并授权给管理员角色。
// 逐条按名称检查：已存在的回填接口地址（兼容存量部署）、缺失的补齐，重复调用安全。
func InitDatabaseMenu() {
	var adminRole models.SysRole
	hasAdmin := models.DB.Where("id = ?", models.AdminUserId).First(&adminRole).Error == nil
	idByKey := map[string]int{}
	createdAny := false

	for _, seed := range databaseMenuSeeds {
		key := seed.Key
		if key == "" {
			key = seed.Name
		}
		var menu models.SysMenu
		err := models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&menu).Error
		if err == nil {
			// 存量菜单回填接口地址与图标，SyncRolePolicies 才能生成策略，图标也能在升级后生效
			updates := map[string]interface{}{}
			if menu.RequestUrl != seed.RequestUrl || menu.RequestMethod != seed.RequestMethod {
				updates["request_url"] = seed.RequestUrl
				updates["request_method"] = seed.RequestMethod
			}
			if menu.Icon != seed.Icon && seed.Icon != "" {
				updates["icon"] = seed.Icon
			}
			if len(updates) > 0 {
				if updateErr := models.DB.Model(&models.SysMenu{}).Where("id = ?", menu.ID).Updates(updates).Error; updateErr != nil {
					log.Printf("回填数据库运维菜单信息失败 [%s]: %v", seed.Name, updateErr)
				}
			}
			if hasAdmin {
				grantDatabaseMenuToAdmin(adminRole.ID, menu.ID)
			}
			idByKey[key] = menu.ID
			continue
		}

		parentId := 0
		if seed.ParentKey != "" {
			parentId = idByKey[seed.ParentKey]
			if parentId == 0 {
				log.Printf("跳过数据库运维菜单 [%s]：父菜单 %s 未创建", seed.Name, seed.ParentKey)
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
		if err := models.DB.Create(&menu).Error; err != nil {
			log.Printf("初始化数据库运维菜单失败 [%s]: %v", seed.Name, err)
			continue
		}
		if menu.ID == 0 {
			var existing models.SysMenu
			if err := models.DB.Where("name = ? AND del_flag = ?", seed.Name, "0").First(&existing).Error; err == nil {
				menu.ID = existing.ID
			}
		}
		createdAny = true
		idByKey[key] = menu.ID
		if hasAdmin {
			grantDatabaseMenuToAdmin(adminRole.ID, menu.ID)
		}
	}
	if createdAny {
		log.Println("数据库运维菜单初始化完成")
	}
}

func grantDatabaseMenuToAdmin(roleId, menuId int) {
	if menuId == 0 {
		return
	}
	var count int64
	if err := models.DB.Model(&models.SysRoleMenu{}).Where("role_id = ? AND menu_id = ?", roleId, menuId).Count(&count).Error; err != nil {
		log.Printf("检查数据库运维菜单授权失败: %v", err)
		return
	}
	if count > 0 {
		return
	}
	if err := models.DB.Create(&models.SysRoleMenu{RoleId: roleId, MenuId: menuId}).Error; err != nil {
		log.Printf("数据库运维菜单授权失败: %v", err)
	}
}
