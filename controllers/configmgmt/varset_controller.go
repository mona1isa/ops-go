package configmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	configService "github.com/zhany/ops-go/services/configmgmt"
)

// VarSetController 变量集
type VarSetController struct {
	controllers.BaseController
}

// PageHandler 变量集分页
func (c *VarSetController) PageHandler(ctx *gin.Context) {
	req := api.VarSetPageRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.VarSetService{}
	result, err := svc.Page(req.PageNum, req.PageSize, req.Keyword, req.Enabled)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// DetailHandler 变量集详情
func (c *VarSetController) DetailHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.VarSetService{}
	resp, err := svc.Detail(req.Id)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// AddHandler 新增变量集
func (c *VarSetController) AddHandler(ctx *gin.Context) {
	req := api.VarSetAddRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.VarSetService{}
	id, err := svc.Add(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, gin.H{"id": id})
}

// EditHandler 编辑变量集
func (c *VarSetController) EditHandler(ctx *gin.Context) {
	req := api.VarSetEditRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.VarSetService{}
	if err := svc.Edit(&req, actor); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除变量集
func (c *VarSetController) DeleteHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.VarSetService{}
	if err := svc.Delete(req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// ToggleHandler 启停变量集
func (c *VarSetController) ToggleHandler(ctx *gin.Context) {
	req := api.VarSetToggleRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.VarSetService{}
	if err := svc.Toggle(req.Id, req.Enabled); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// OptionsHandler 变量集下拉
func (c *VarSetController) OptionsHandler(ctx *gin.Context) {
	var req struct{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	svc := configService.VarSetService{}
	list, err := svc.Options()
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, list)
}
