package routers

import (
	"github.com/gin-gonic/gin"
	ticket "github.com/zhany/ops-go/controllers/ticket"
)

// TicketRouter 工单/审批流程模块路由。全部为静态 POST 路径，
// 因为 Casbin 的策略匹配是精确相等，带路径参数的路由无法授权给非超管角色。
type TicketRouter struct{}

// Setup 注册工单模块 32 个静态 POST 接口
func (*TicketRouter) Setup(r *gin.RouterGroup) {
	typeCtl := ticket.TicketTypeController{}
	flowCtl := ticket.TicketFlowController{}
	ticketCtl := ticket.TicketController{}
	statsCtl := ticket.TicketStatsController{}

	group := r.Group("/ticket")
	{
		// 工单类型（6）
		group.POST("/type/page", typeCtl.PageHandler)
		group.POST("/type/add", typeCtl.AddHandler)
		group.POST("/type/edit", typeCtl.EditHandler)
		group.POST("/type/delete", typeCtl.DeleteHandler)
		group.POST("/type/toggle", typeCtl.ToggleHandler)
		group.POST("/type/options", typeCtl.OptionsHandler)

		// 审批流程（6）
		group.POST("/flow/page", flowCtl.PageHandler)
		group.POST("/flow/add", flowCtl.AddHandler)
		group.POST("/flow/edit", flowCtl.EditHandler)
		group.POST("/flow/delete", flowCtl.DeleteHandler)
		group.POST("/flow/toggle", flowCtl.ToggleHandler)
		group.POST("/flow/options", flowCtl.OptionsHandler)

		// 工单列表 / CRUD / 状态动作 / 详情（16）
		group.POST("/mine/page", ticketCtl.MinePageHandler)
		group.POST("/todo/page", ticketCtl.TodoPageHandler)
		group.POST("/handled/page", ticketCtl.HandledPageHandler)
		group.POST("/all/page", ticketCtl.AllPageHandler)
		group.POST("/add", ticketCtl.AddHandler)
		group.POST("/edit", ticketCtl.EditHandler)
		group.POST("/delete", ticketCtl.DeleteHandler)
		group.POST("/submit", ticketCtl.SubmitHandler)
		group.POST("/withdraw", ticketCtl.WithdrawHandler)
		group.POST("/cancel", ticketCtl.CancelHandler)
		group.POST("/start-execute", ticketCtl.StartExecuteHandler)
		group.POST("/complete", ticketCtl.CompleteHandler)
		group.POST("/close", ticketCtl.CloseHandler)
		group.POST("/approve", ticketCtl.ApproveHandler)
		group.POST("/reject", ticketCtl.RejectHandler)
		group.POST("/detail", ticketCtl.DetailHandler)

		// 评论（2）
		group.POST("/comment/add", ticketCtl.CommentAddHandler)
		group.POST("/comment/delete", ticketCtl.CommentDeleteHandler)

		// 统计（2）
		group.POST("/stats/overview", statsCtl.OverviewHandler)
		group.POST("/stats/trend", statsCtl.TrendHandler)
	}
}
