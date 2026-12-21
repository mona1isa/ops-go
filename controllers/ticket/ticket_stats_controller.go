package ticket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/ticket/api"
	ticketService "github.com/zhany/ops-go/services/ticket"
)

// TicketStatsController 工单统计（仅工单管理员）
type TicketStatsController struct {
	controllers.BaseController
}

// OverviewHandler 统计概览
func (c *TicketStatsController) OverviewHandler(ctx *gin.Context) {
	req := api.TicketStatsRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketStatsService{}
	overview, err := svc.Overview(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, overview)
}

// TrendHandler 按天趋势
func (c *TicketStatsController) TrendHandler(ctx *gin.Context) {
	req := api.TicketStatsRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketStatsService{}
	trend, err := svc.Trend(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, trend)
}
