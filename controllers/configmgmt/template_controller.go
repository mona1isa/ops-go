package configmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	configService "github.com/zhany/ops-go/services/configmgmt"
)

// TemplateController 配置模板/版本/发布/渲染预览
type TemplateController struct {
	controllers.BaseController
}

// PageHandler 配置模板分页
func (c *TemplateController) PageHandler(ctx *gin.Context) {
	req := api.TemplatePageRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.TemplateService{}
	result, err := svc.Page(req.PageNum, req.PageSize, req.Keyword, req.Category, req.Enabled)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// DetailHandler 模板详情
func (c *TemplateController) DetailHandler(ctx *gin.Context) {
	req := api.TemplateDetailRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.TemplateService{}
	resp, err := svc.Detail(req.Id, req.VersionId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// AddHandler 新增配置模板
func (c *TemplateController) AddHandler(ctx *gin.Context) {
	req := api.TemplateAddRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.TemplateService{}
	resp, err := svc.Add(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// EditHandler 编辑模板元数据
func (c *TemplateController) EditHandler(ctx *gin.Context) {
	req := api.TemplateEditRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.TemplateService{}
	if err := svc.Edit(&req, actor); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除模板
func (c *TemplateController) DeleteHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.TemplateService{}
	if err := svc.Delete(req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// VersionSaveHandler 保存模板新版本
func (c *TemplateController) VersionSaveHandler(ctx *gin.Context) {
	req := api.TemplateVersionSaveRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.TemplateService{}
	resp, err := svc.SaveVersion(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// VersionListHandler 模板版本列表
func (c *TemplateController) VersionListHandler(ctx *gin.Context) {
	req := api.TemplateVersionListRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.TemplateService{}
	list, err := svc.VersionList(req.TemplateId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, list)
}

// VersionDetailHandler 模板版本详情
func (c *TemplateController) VersionDetailHandler(ctx *gin.Context) {
	req := api.TemplateVersionDetailRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.TemplateService{}
	resp, err := svc.VersionDetail(req.TemplateId, req.VersionId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// VersionDiffHandler 模板版本对比
func (c *TemplateController) VersionDiffHandler(ctx *gin.Context) {
	req := api.TemplateVersionDiffRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.TemplateService{}
	resp, err := svc.VersionDiff(req.TemplateId, req.FromVersionId, req.ToVersionId)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// PublishHandler 发布/回滚模板版本
func (c *TemplateController) PublishHandler(ctx *gin.Context) {
	req := api.TemplatePublishRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.TemplateService{}
	resp, err := svc.Publish(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// RenderPreviewHandler 模板渲染预览
func (c *TemplateController) RenderPreviewHandler(ctx *gin.Context) {
	req := api.TemplateRenderPreviewRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.TemplateService{}
	resp, err := svc.RenderPreview(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// OptionsHandler 模板下拉
func (c *TemplateController) OptionsHandler(ctx *gin.Context) {
	var req struct{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.TemplateService{}
	list, err := svc.Options()
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, list)
}
