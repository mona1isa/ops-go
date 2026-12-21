package configmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	configService "github.com/zhany/ops-go/services/configmgmt"
)

// DeployController 配置下发与回滚
type DeployController struct {
	controllers.BaseController
}

// PreviewHandler 下发预览
func (c *DeployController) PreviewHandler(ctx *gin.Context) {
	req := api.DeployPreviewRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.DeployService{}
	resp, err := svc.Preview(&req, actor)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// ConfirmHandler 确认下发
func (c *DeployController) ConfirmHandler(ctx *gin.Context) {
	req := api.DeployConfirmRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.DeployService{}
	if err := svc.Confirm(req.TaskId, actor); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// PageHandler 下发记录分页
func (c *DeployController) PageHandler(ctx *gin.Context) {
	req := api.DeployPageRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.DeployService{}
	result, err := svc.Page(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// DetailHandler 下发任务详情
func (c *DeployController) DetailHandler(ctx *gin.Context) {
	req := api.IdRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.DeployService{}
	resp, err := svc.Detail(actor, req.Id)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, resp)
}

// RollbackHandler 手工回滚
func (c *DeployController) RollbackHandler(ctx *gin.Context) {
	req := api.DeployRollbackRequest{}
	if !bindJSON(ctx, &c.BaseController, &req) {
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := configService.DeployService{}
	rollbackTaskId, err := svc.Rollback(req.TaskId, actor, req.Comment)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, gin.H{"rollbackTaskId": rollbackTaskId})
}
