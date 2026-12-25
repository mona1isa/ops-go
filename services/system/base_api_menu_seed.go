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
	{Name: "修改用户启用状态", ParentName: "用户管理", OrderNum: 50, Perms: "sys:user:changeStatus:toggle", RequestUrl: "/api/user/changeStatus", RequestMethod: "POST"},
	{Name: "扫描网段主机", ParentName: "主机分组", OrderNum: 37, Perms: "group:sync:scan", RequestUrl: "/api/group/sync/scan", RequestMethod: "POST"},
	{Name: "保存扫描主机", ParentName: "主机分组", OrderNum: 38, Perms: "group:sync:save", RequestUrl: "/api/group/sync/save", RequestMethod: "POST"},
	{Name: "删除主机", ParentName: "主机管理", OrderNum: 50, Perms: "instance:rm", RequestUrl: "/api/instance/rm/:id", RequestMethod: "DELETE"},
	{Name: "解绑凭证与主机", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:unbindInstance", RequestUrl: "/api/keys/:keyId/instances/:instanceId", RequestMethod: "DELETE"},
	{Name: "删除凭证", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:rm", RequestUrl: "/api/keys/rm/:id", RequestMethod: "DELETE"},
	{Name: "在线会话列表", ParentName: "会话录像", OrderNum: 50, Perms: "activeSession:list", RequestUrl: "/api/active-sessions/", RequestMethod: "GET"},
	{Name: "主机详情", ParentName: "主机管理", OrderNum: 50, Perms: "instance:info", RequestUrl: "/api/instance/info/:id", RequestMethod: "GET"},
	{Name: "凭证详情", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:detail", RequestUrl: "/api/keys/:id", RequestMethod: "GET"},
	{Name: "凭证可绑定主机", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:availableInstances", RequestUrl: "/api/keys/:id/available-instances", RequestMethod: "GET"},
	{Name: "凭证已绑定主机", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:instances", RequestUrl: "/api/keys/:id/instances", RequestMethod: "GET"},
	{Name: "主机可用凭证列表", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:availableByInstance", RequestUrl: "/api/keys/available/list/:instanceId", RequestMethod: "GET"},
	{Name: "凭证下拉列表", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:list", RequestUrl: "/api/keys/list", RequestMethod: "GET"},
	{Name: "获取公钥", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:publicKey", RequestUrl: "/api/keys/publicKey", RequestMethod: "GET"},
	{Name: "活跃录像列表", ParentName: "会话录像", OrderNum: 50, Perms: "sessionRecord:active", RequestUrl: "/api/session-record/active", RequestMethod: "GET"},
	{Name: "录像回放", ParentName: "会话录像", OrderNum: 50, Perms: "sessionRecord:playback", RequestUrl: "/api/session-record/playback/:id", RequestMethod: "GET"},
	{Name: "录像命令检索", ParentName: "会话录像", OrderNum: 50, Perms: "sessionRecord:searchCommands", RequestUrl: "/api/session-record/search-commands", RequestMethod: "GET"},
	{Name: "录像统计", ParentName: "会话录像", OrderNum: 50, Perms: "sessionRecord:statistics", RequestUrl: "/api/session-record/statistics", RequestMethod: "GET"},
	{Name: "终止在线会话", ParentName: "会话录像", OrderNum: 50, Perms: "activeSession:terminate", RequestUrl: "/api/active-sessions/terminate/:sessionID", RequestMethod: "POST"},
	{Name: "备份策略分页", ParentName: "备份恢复", OrderNum: 50, Perms: "database:backup:policyPage", RequestUrl: "/api/database/backup/policy-page", RequestMethod: "POST"},
	{Name: "部门全量列表", ParentName: "部门管理", OrderNum: 50, Perms: "sys:dept:listAll", RequestUrl: "/api/dept/list", RequestMethod: "POST"},
	{Name: "修改部门状态", ParentName: "部门管理", OrderNum: 50, Perms: "sys:dept:updateStatus", RequestUrl: "/api/dept/updateStatus", RequestMethod: "POST"},
	{Name: "本地文件删除", ParentName: "主机管理", OrderNum: 50, Perms: "file:local:delete", RequestUrl: "/api/file/local/delete", RequestMethod: "POST"},
	{Name: "本地文件列表", ParentName: "主机管理", OrderNum: 50, Perms: "file:local:list", RequestUrl: "/api/file/local/list", RequestMethod: "POST"},
	{Name: "本地文件上传", ParentName: "主机管理", OrderNum: 50, Perms: "file:local:upload", RequestUrl: "/api/file/local/upload", RequestMethod: "POST"},
	{Name: "新增主机", ParentName: "主机管理", OrderNum: 50, Perms: "instance:add", RequestUrl: "/api/instance/add", RequestMethod: "POST"},
	{Name: "批量删除主机", ParentName: "主机管理", OrderNum: 50, Perms: "instance:batchDelete", RequestUrl: "/api/instance/batchDelete", RequestMethod: "POST"},
	{Name: "修改主机状态", ParentName: "主机管理", OrderNum: 50, Perms: "instance:changeStatus", RequestUrl: "/api/instance/changeStatus", RequestMethod: "POST"},
	{Name: "编辑主机", ParentName: "主机管理", OrderNum: 50, Perms: "instance:edit", RequestUrl: "/api/instance/edit", RequestMethod: "POST"},
	{Name: "绑定主机凭证", ParentName: "主机管理", OrderNum: 50, Perms: "instance:keys:binding", RequestUrl: "/api/instance/keys/binding", RequestMethod: "POST"},
	{Name: "测试凭证连通性", ParentName: "主机管理", OrderNum: 50, Perms: "instance:keys:testConnect", RequestUrl: "/api/instance/keys/testConnect", RequestMethod: "POST"},
	{Name: "解绑主机凭证", ParentName: "主机管理", OrderNum: 50, Perms: "instance:keys:unbinding", RequestUrl: "/api/instance/keys/unbinding", RequestMethod: "POST"},
	{Name: "主机下拉列表", ParentName: "主机管理", OrderNum: 50, Perms: "instance:list", RequestUrl: "/api/instance/list", RequestMethod: "POST"},
	{Name: "SFTP下载", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:download", RequestUrl: "/api/instance/sftp/download", RequestMethod: "POST"},
	{Name: "SFTP文件列表", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:list", RequestUrl: "/api/instance/sftp/list", RequestMethod: "POST"},
	{Name: "SFTP创建目录", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:mkdir", RequestUrl: "/api/instance/sftp/mkdir", RequestMethod: "POST"},
	{Name: "SFTP删除", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:remove", RequestUrl: "/api/instance/sftp/remove", RequestMethod: "POST"},
	{Name: "SFTP重命名", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:rename", RequestUrl: "/api/instance/sftp/rename", RequestMethod: "POST"},
	{Name: "SFTP上传", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:upload", RequestUrl: "/api/instance/sftp/upload", RequestMethod: "POST"},
	{Name: "SFTP上传校验", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:upload:check", RequestUrl: "/api/instance/sftp/upload/check", RequestMethod: "POST"},
	{Name: "SFTP分片上传", ParentName: "主机管理", OrderNum: 50, Perms: "sftp:upload:chunk", RequestUrl: "/api/instance/sftp/upload/chunk", RequestMethod: "POST"},
	{Name: "新增凭证", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:add", RequestUrl: "/api/keys/add", RequestMethod: "POST"},
	{Name: "凭证绑定主机", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:bindInstances", RequestUrl: "/api/keys/bind-instances", RequestMethod: "POST"},
	{Name: "修改凭证状态", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:changeStatus", RequestUrl: "/api/keys/changeStatus", RequestMethod: "POST"},
	{Name: "编辑凭证", ParentName: "登录凭证", OrderNum: 50, Perms: "keys:edit", RequestUrl: "/api/keys/edit", RequestMethod: "POST"},
	{Name: "采集源主机凭证", ParentName: "采集源", OrderNum: 50, Perms: "logs:source:instanceKeys", RequestUrl: "/api/logs/source/instance-keys", RequestMethod: "POST"},
	{Name: "监控总览", ParentName: "实时监控面板", OrderNum: 50, Perms: "monitor:dashboard:overview", RequestUrl: "/api/monitor/metrics/overview", RequestMethod: "POST"},
	{Name: "关闭会话录像", ParentName: "会话录像", OrderNum: 50, Perms: "sessionRecord:closeOnUnload", RequestUrl: "/api/session-record/close-on-unload", RequestMethod: "POST"},
	{Name: "终止录像会话", ParentName: "会话录像", OrderNum: 50, Perms: "sessionRecord:terminate", RequestUrl: "/api/session-record/terminate/:sessionID", RequestMethod: "POST"},
	{Name: "新增资产授权", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:add", RequestUrl: "/api/user/instance/auth/add", RequestMethod: "POST"},
	{Name: "可授权主机分组", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:availableGroups", RequestUrl: "/api/user/instance/auth/available/groups", RequestMethod: "POST"},
	{Name: "可授权主机", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:availableInstances", RequestUrl: "/api/user/instance/auth/available/instances", RequestMethod: "POST"},
	{Name: "可授权凭证", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:availableKeys", RequestUrl: "/api/user/instance/auth/available/keys", RequestMethod: "POST"},
	{Name: "删除资产授权", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:delete", RequestUrl: "/api/user/instance/auth/delete", RequestMethod: "POST"},
	{Name: "分组授权凭证", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:groupAuthKey", RequestUrl: "/api/user/instance/auth/group/auth/key", RequestMethod: "POST"},
	{Name: "取消分组凭证授权", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:groupAuthKeyCancel", RequestUrl: "/api/user/instance/auth/group/auth/key/cancel", RequestMethod: "POST"},
	{Name: "批量取消分组凭证授权", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:groupAuthKeyCancelMulti", RequestUrl: "/api/user/instance/auth/group/auth/key/cancel/multi", RequestMethod: "POST"},
	{Name: "分组凭证授权列表", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:groupAuthKeyList", RequestUrl: "/api/user/instance/auth/group/auth/key/list", RequestMethod: "POST"},
	{Name: "分组可用凭证", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:groupAvailableKeys", RequestUrl: "/api/user/instance/auth/group/available/keys", RequestMethod: "POST"},
	{Name: "主机授权凭证", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:instanceKeyAuth", RequestUrl: "/api/user/instance/auth/instance/key/auth", RequestMethod: "POST"},
	{Name: "主机凭证授权列表", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:instanceKeyList", RequestUrl: "/api/user/instance/auth/instance/key/list", RequestMethod: "POST"},
	{Name: "删除主机凭证授权", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:instanceKeyRm", RequestUrl: "/api/user/instance/auth/instance/key/rm", RequestMethod: "POST"},
	{Name: "批量删除主机凭证授权", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:instanceKeyRmMulti", RequestUrl: "/api/user/instance/auth/instance/key/rm/multi", RequestMethod: "POST"},
	{Name: "资产授权列表", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:list", RequestUrl: "/api/user/instance/auth/list", RequestMethod: "POST"},
	{Name: "授权主机列表", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:listInstance", RequestUrl: "/api/user/instance/auth/listInstance", RequestMethod: "POST"},
	{Name: "用户分组授权分页", ParentName: "资产授权", OrderNum: 50, Perms: "asset:auth:pageUserGroups", RequestUrl: "/api/user/instance/auth/pageUserGroups", RequestMethod: "POST"},
	{Name: "用户主机授权分页", ParentName: "资产授权", OrderNum: 30, Perms: "asset:auth:page", RequestUrl: "/api/user/instance/auth/pageUserInstances", RequestMethod: "POST"},
	{Name: "MFA状态查询", ParentName: "个人中心", OrderNum: 30, Perms: "mfa:status", RequestUrl: "/api/user/mfa/status", RequestMethod: "GET"},
}

// InitBaseApiMenus 修正首页统计接口 URL，并补齐基础接口权限菜单及其对内置角色的授权。
// 必须在 SyncRolePolicies 之前调用；按名称/接口幂等，重复执行安全。
func InitBaseApiMenus() {
	// 修正历史上登记错误、与 Gin 实际路由不一致的接口地址（否则 Casbin keyMatch2 永不匹配）
	urlFixes := []struct{ old, new string }{
		{"api/dashboard/stats", "/api/dashboard/stats"},
		{"/api/role/rm/:id", "/api/role/:id"},
		{"/api/menu/rm/:id", "/api/menu/:id"},
		{"/api/dept/rm/:id", "/api/dept/:id"},
	}
	for _, fix := range urlFixes {
		if err := models.DB.Model(&models.SysMenu{}).
			Where("request_url = ? AND del_flag = ?", fix.old, "0").
			Update("request_url", fix.new).Error; err != nil {
			log.Printf("修正菜单接口 URL 失败 [%s -> %s]: %v", fix.old, fix.new, err)
		}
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
			// sys_menu.name 有唯一约束，若名称被其它菜单占用则追加接口路径后缀避免创建失败
			if findMenuIdByName(menu.Name) > 0 {
				menu.Name = seed.Name + "(" + seed.RequestMethod + " " + seed.RequestUrl + ")"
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
