package configmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	configService "github.com/zhany/ops-go/services/configmgmt"
)

// AnsibleController Ansible Playbook/版本/发布/执行
type AnsibleController struct {
	controllers.BaseController
}

// StatusHandler Ansible 环境状态
func (c *AnsibleController) StatusHandler(ctx *gin.Context) {
	var req struct{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.AnsibleService{}
	c.Success(ctx, svc.Status())
}

// PageHandler Playbook 分页
func (c *AnsibleController) PageHandler(ctx *gin.Context) {
	req := api.AnsiblePageRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.AnsibleService{}
	result, err := svc.Page(req.PageNum, req.PageSize, req.Keyword, req.Enabled)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// DetailHandler Playbook 详情
func (c *AnsibleController) DetailHandler(ctx *gin.Context) {
	req := api.AnsibleDetailRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.Detail(req.Id, req.VersionId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// AddHandler 新增 Playbook
func (c *AnsibleController) AddHandler(ctx *gin.Context) {
	req := api.AnsibleAddRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.Add(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// EditHandler 编辑 Playbook 元数据
func (c *AnsibleController) EditHandler(ctx *gin.Context) {
	req := api.AnsibleEditRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	if err := svc.Edit(&req, actor); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除 Playbook
func (c *AnsibleController) DeleteHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.AnsibleService{}
	if err := svc.Delete(req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// VersionSaveHandler 保存 Playbook 新版本
func (c *AnsibleController) VersionSaveHandler(ctx *gin.Context) {
	req := api.AnsibleVersionSaveRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.SaveVersion(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// VersionListHandler Playbook 版本列表
func (c *AnsibleController) VersionListHandler(ctx *gin.Context) {
	req := api.AnsibleVersionListRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.AnsibleService{}
	list, err := svc.VersionList(req.PlaybookId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, list)
}

// VersionDetailHandler Playbook 版本详情
func (c *AnsibleController) VersionDetailHandler(ctx *gin.Context) {
	req := api.AnsibleVersionDetailRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.VersionDetail(req.PlaybookId, req.VersionId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// VersionDiffHandler Playbook 版本对比
func (c *AnsibleController) VersionDiffHandler(ctx *gin.Context) {
	req := api.AnsibleVersionDiffRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.VersionDiff(req.PlaybookId, req.FromVersionId, req.ToVersionId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// PublishHandler 发布/回滚 Playbook 版本
func (c *AnsibleController) PublishHandler(ctx *gin.Context) {
	req := api.AnsiblePublishRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.Publish(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// ExecutePreviewHandler Ansible 执行预览
func (c *AnsibleController) ExecutePreviewHandler(ctx *gin.Context) {
	req := api.AnsibleExecuteRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.ExecutePreview(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// ExecuteHandler 执行 Playbook
func (c *AnsibleController) ExecuteHandler(ctx *gin.Context) {
	req := api.AnsibleExecuteRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.Execute(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// RunPageHandler Ansible 执行记录分页
func (c *AnsibleController) RunPageHandler(ctx *gin.Context) {
	req := api.AnsibleRunPageRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	result, err := svc.RunPage(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// RunDetailHandler Ansible 执行详情
func (c *AnsibleController) RunDetailHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	resp, err := svc.RunDetail(actor, req.Id)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// RunCancelHandler 取消 Ansible 执行
func (c *AnsibleController) RunCancelHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.AnsibleService{}
	if err := svc.RunCancel(actor, req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}
