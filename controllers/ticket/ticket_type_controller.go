package ticket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/ticket/api"
	ticketService "github.com/zhany/ops-go/services/ticket"
)

// TicketTypeController 工单类型管理
type TicketTypeController struct {
	controllers.BaseController
}

// PageHandler 工单类型分页
func (c *TicketTypeController) PageHandler(ctx *gin.Context) {
	req := api.TicketTypePageRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	svc := ticketService.TicketTypeService{}
	result, err := svc.Page(req.PageNum, req.PageSize, req.Keyword, req.Enabled)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// AddHandler 新增工单类型
func (c *TicketTypeController) AddHandler(ctx *gin.Context) {
	req := api.TicketTypeRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：类型名称不能为空")
		return
	}
	svc := ticketService.TicketTypeService{}
	id, err := svc.Add(&req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, gin.H{"id": id})
}

// EditHandler 编辑工单类型
func (c *TicketTypeController) EditHandler(ctx *gin.Context) {
	req := api.TicketTypeRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：类型名称不能为空")
		return
	}
	if req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少类型ID")
		return
	}
	svc := ticketService.TicketTypeService{}
	if err := svc.Edit(&req); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除工单类型
func (c *TicketTypeController) DeleteHandler(ctx *gin.Context) {
	req := api.TicketIdRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少类型ID")
		return
	}
	svc := ticketService.TicketTypeService{}
	if err := svc.Delete(req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// ToggleHandler 启停工单类型
func (c *TicketTypeController) ToggleHandler(ctx *gin.Context) {
	req := api.TicketTypeToggleRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少类型ID")
		return
	}
	svc := ticketService.TicketTypeService{}
	if err := svc.Toggle(req.Id, req.Enabled); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// OptionsHandler 启用中的工单类型下拉
func (c *TicketTypeController) OptionsHandler(ctx *gin.Context) {
	svc := ticketService.TicketTypeService{}
	options, err := svc.Options()
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, options)
}
