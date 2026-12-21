package ticket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/ticket/api"
	ticketService "github.com/zhany/ops-go/services/ticket"
)

// TicketFlowController 审批流程管理
type TicketFlowController struct {
	controllers.BaseController
}

// PageHandler 审批流程分页
func (c *TicketFlowController) PageHandler(ctx *gin.Context) {
	req := api.TicketFlowPageRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	svc := ticketService.TicketFlowService{}
	result, err := svc.Page(req.PageNum, req.PageSize, req.Keyword, req.Enabled)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// AddHandler 新增审批流程
func (c *TicketFlowController) AddHandler(ctx *gin.Context) {
	req := api.TicketFlowRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：流程名称不能为空或 JSON 格式错误")
		return
	}
	svc := ticketService.TicketFlowService{}
	id, err := svc.Add(&req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, gin.H{"id": id})
}

// EditHandler 编辑审批流程
func (c *TicketFlowController) EditHandler(ctx *gin.Context) {
	req := api.TicketFlowRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：流程名称不能为空或 JSON 格式错误")
		return
	}
	if req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少流程ID")
		return
	}
	svc := ticketService.TicketFlowService{}
	if err := svc.Edit(&req); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除审批流程
func (c *TicketFlowController) DeleteHandler(ctx *gin.Context) {
	req := api.TicketIdRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少流程ID")
		return
	}
	svc := ticketService.TicketFlowService{}
	if err := svc.Delete(req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// ToggleHandler 启停审批流程
func (c *TicketFlowController) ToggleHandler(ctx *gin.Context) {
	req := api.TicketFlowToggleRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少流程ID")
		return
	}
	svc := ticketService.TicketFlowService{}
	if err := svc.Toggle(req.Id, req.Enabled); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// OptionsHandler 启用中的审批流程下拉
func (c *TicketFlowController) OptionsHandler(ctx *gin.Context) {
	svc := ticketService.TicketFlowService{}
	options, err := svc.Options()
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, options)
}
