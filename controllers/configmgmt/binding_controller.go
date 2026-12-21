package configmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	configService "github.com/zhany/ops-go/services/configmgmt"
)

// BindingController 配置项
type BindingController struct {
	controllers.BaseController
}

// PageHandler 配置项分页
func (c *BindingController) PageHandler(ctx *gin.Context) {
	req := api.BindingPageRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.BindingService{}
	result, err := svc.Page(req.PageNum, req.PageSize, req.Keyword, req.TemplateId, req.Enabled)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// DetailHandler 配置项详情
func (c *BindingController) DetailHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.BindingService{}
	resp, err := svc.Detail(req.Id)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// AddHandler 新增配置项
func (c *BindingController) AddHandler(ctx *gin.Context) {
	req := api.BindingSaveRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.BindingService{}
	id, err := svc.Add(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, gin.H{"id": id})
}

// EditHandler 编辑配置项
func (c *BindingController) EditHandler(ctx *gin.Context) {
	req := api.BindingSaveRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.BindingService{}
	if err := svc.Edit(&req, actor); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除配置项
func (c *BindingController) DeleteHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.BindingService{}
	if err := svc.Delete(req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// ToggleHandler 启停配置项
func (c *BindingController) ToggleHandler(ctx *gin.Context) {
	req := api.BindingToggleRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.BindingService{}
	if err := svc.Toggle(req.Id, req.Enabled); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}
