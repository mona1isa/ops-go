package routers

import (
	"github.com/gin-gonic/gin"
	config "github.com/zhany/ops-go/controllers/configmgmt"
)

// ConfigRouter 配置管理模块路由。全部为静态 POST 路径，
// 因为 Casbin 的策略匹配是精确相等，带路径参数的路由无法授权给非超管角色。
type ConfigRouter struct{}

// Setup 注册配置管理模块 47 个静态 POST 接口
func (*ConfigRouter) Setup(r *gin.RouterGroup) {
	targetCtl := config.TargetController{}
	templateCtl := config.TemplateController{}
	varSetCtl := config.VarSetController{}
	bindingCtl := config.BindingController{}
	deployCtl := config.DeployController{}
	ansibleCtl := config.AnsibleController{}

	group := r.Group("/config")
	{
		// 通用辅助（2）
		group.POST("/target/options", targetCtl.OptionsHandler)
		group.POST("/ansible/status", ansibleCtl.StatusHandler)

		// 配置模板（12）
		group.POST("/template/page", templateCtl.PageHandler)
		group.POST("/template/detail", templateCtl.DetailHandler)
		group.POST("/template/add", templateCtl.AddHandler)
		group.POST("/template/edit", templateCtl.EditHandler)
		group.POST("/template/delete", templateCtl.DeleteHandler)
		group.POST("/template/version/save", templateCtl.VersionSaveHandler)
		group.POST("/template/version/list", templateCtl.VersionListHandler)
		group.POST("/template/version/detail", templateCtl.VersionDetailHandler)
		group.POST("/template/version/diff", templateCtl.VersionDiffHandler)
		group.POST("/template/publish", templateCtl.PublishHandler)
		group.POST("/template/render-preview", templateCtl.RenderPreviewHandler)
		group.POST("/template/options", templateCtl.OptionsHandler)

		// 变量集（7）
		group.POST("/varset/page", varSetCtl.PageHandler)
		group.POST("/varset/detail", varSetCtl.DetailHandler)
		group.POST("/varset/add", varSetCtl.AddHandler)
		group.POST("/varset/edit", varSetCtl.EditHandler)
		group.POST("/varset/delete", varSetCtl.DeleteHandler)
		group.POST("/varset/toggle", varSetCtl.ToggleHandler)
		group.POST("/varset/options", varSetCtl.OptionsHandler)

		// 配置项（6）
		group.POST("/binding/page", bindingCtl.PageHandler)
		group.POST("/binding/detail", bindingCtl.DetailHandler)
		group.POST("/binding/add", bindingCtl.AddHandler)
		group.POST("/binding/edit", bindingCtl.EditHandler)
		group.POST("/binding/delete", bindingCtl.DeleteHandler)
		group.POST("/binding/toggle", bindingCtl.ToggleHandler)

		// 下发与回滚（5）
		group.POST("/deploy/preview", deployCtl.PreviewHandler)
		group.POST("/deploy/confirm", deployCtl.ConfirmHandler)
		group.POST("/deploy/page", deployCtl.PageHandler)
		group.POST("/deploy/detail", deployCtl.DetailHandler)
		group.POST("/deploy/rollback", deployCtl.RollbackHandler)

		// Ansible Playbook（15，另有 /ansible/status 在上方）
		group.POST("/ansible/page", ansibleCtl.PageHandler)
		group.POST("/ansible/detail", ansibleCtl.DetailHandler)
		group.POST("/ansible/add", ansibleCtl.AddHandler)
		group.POST("/ansible/edit", ansibleCtl.EditHandler)
		group.POST("/ansible/delete", ansibleCtl.DeleteHandler)
		group.POST("/ansible/version/save", ansibleCtl.VersionSaveHandler)
		group.POST("/ansible/version/list", ansibleCtl.VersionListHandler)
		group.POST("/ansible/version/detail", ansibleCtl.VersionDetailHandler)
		group.POST("/ansible/version/diff", ansibleCtl.VersionDiffHandler)
		group.POST("/ansible/publish", ansibleCtl.PublishHandler)
		group.POST("/ansible/execute-preview", ansibleCtl.ExecutePreviewHandler)
		group.POST("/ansible/execute", ansibleCtl.ExecuteHandler)
		group.POST("/ansible/run/page", ansibleCtl.RunPageHandler)
		group.POST("/ansible/run/detail", ansibleCtl.RunDetailHandler)
		group.POST("/ansible/run/cancel", ansibleCtl.RunCancelHandler)
	}
}
