package ticket

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zhany/ops-go/controllers"
	api "github.com/zhany/ops-go/controllers/ticket/api"
	ticketService "github.com/zhany/ops-go/services/ticket"
)

// TicketController 工单接口、评论、审批动作
type TicketController struct {
	controllers.BaseController
}

// loadActor 从 gin.Context 的 userId/userName 构造操作人身份（忽略请求体身份字段）
func loadActor(ctx *gin.Context) (*ticketService.Actor, error) {
	base := controllers.BaseController{}
	userId, err := strconv.Atoi(base.GetUserId(ctx))
	if err != nil || userId <= 0 {
		return nil, &ticketService.BizError{Code: http.StatusUnauthorized, Msg: "无法识别当前用户，请重新登录"}
	}
	actor, err := ticketService.LoadActor(userId, base.GetUserName(ctx))
	if err != nil {
		log.Println("加载工单操作人身份失败：", err)
		return nil, &ticketService.BizError{Code: http.StatusInternalServerError, Msg: "加载当前用户权限失败"}
	}
	return actor, nil
}

// writeErr 按服务层业务错误映射 HTTP 状态码（400/403/409/500）与中文提示
func writeErr(ctx *gin.Context, base *controllers.BaseController, err error) {
	code, msg := ticketService.StatusOf(err)
	base.Failure(ctx, code, msg)
}

// MinePageHandler 我的工单
func (c *TicketController) MinePageHandler(ctx *gin.Context) {
	req := api.TicketMinePageRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	result, err := svc.MinePage(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// TodoPageHandler 待我审批
func (c *TicketController) TodoPageHandler(ctx *gin.Context) {
	req := api.TicketTodoPageRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	result, err := svc.TodoPage(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// HandledPageHandler 经手工单
func (c *TicketController) HandledPageHandler(ctx *gin.Context) {
	req := api.TicketHandledPageRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	result, err := svc.HandledPage(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// AllPageHandler 全部工单（仅工单管理员）
func (c *TicketController) AllPageHandler(ctx *gin.Context) {
	req := api.TicketAllPageRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法："+err.Error())
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	result, err := svc.AllPage(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.PageSuccess(ctx, result.Data, result.Total, result.TotalPage, result.PageNum, result.PageSize)
}

// AddHandler 新建工单草稿
func (c *TicketController) AddHandler(ctx *gin.Context) {
	req := api.TicketAddRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：工单类型与标题不能为空")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	id, ticketNo, err := svc.Add(actor, &req)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, gin.H{"id": id, "ticketNo": ticketNo})
}

// EditHandler 编辑工单草稿
func (c *TicketController) EditHandler(ctx *gin.Context) {
	req := api.TicketEditRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：工单ID、类型与标题不能为空")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	if err := svc.Edit(actor, &req); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DeleteHandler 删除工单草稿
func (c *TicketController) DeleteHandler(ctx *gin.Context) {
	req := api.TicketIdRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	if err := svc.Delete(actor, req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// SubmitHandler 提交审批
func (c *TicketController) SubmitHandler(ctx *gin.Context) {
	req := api.TicketIdRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	if err := svc.Submit(actor, req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// WithdrawHandler 撤回
func (c *TicketController) WithdrawHandler(ctx *gin.Context) {
	req := api.TicketActionRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.ApprovalService{}
	if err := svc.Withdraw(actor, req.Id, req.Comment); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// CancelHandler 取消
func (c *TicketController) CancelHandler(ctx *gin.Context) {
	req := api.TicketActionRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.ApprovalService{}
	if err := svc.Cancel(actor, req.Id, req.Comment); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// StartExecuteHandler 开始执行
func (c *TicketController) StartExecuteHandler(ctx *gin.Context) {
	req := api.TicketIdRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.ApprovalService{}
	if err := svc.StartExecute(actor, req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// CompleteHandler 完成
func (c *TicketController) CompleteHandler(ctx *gin.Context) {
	req := api.TicketActionRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.ApprovalService{}
	if err := svc.Complete(actor, req.Id, req.Result); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// CloseHandler 关闭
func (c *TicketController) CloseHandler(ctx *gin.Context) {
	req := api.TicketActionRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.ApprovalService{}
	if err := svc.Close(actor, req.Id, req.Comment); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// ApproveHandler 同意审批
func (c *TicketController) ApproveHandler(ctx *gin.Context) {
	req := api.TicketActionRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.ApprovalService{}
	if err := svc.Approve(actor, req.Id, req.Comment); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// RejectHandler 驳回审批
func (c *TicketController) RejectHandler(ctx *gin.Context) {
	req := api.TicketActionRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.ApprovalService{}
	if err := svc.Reject(actor, req.Id, req.Comment); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}

// DetailHandler 工单详情
func (c *TicketController) DetailHandler(ctx *gin.Context) {
	req := api.TicketIdRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少工单ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.TicketService{}
	detail, err := svc.Detail(actor, req.Id)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, detail)
}

// CommentAddHandler 发表评论
func (c *TicketController) CommentAddHandler(ctx *gin.Context) {
	req := api.TicketCommentAddRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.TicketId <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：工单ID与评论内容不能为空")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.CommentService{}
	id, err := svc.Add(actor, req.TicketId, req.Content)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.Success(ctx, gin.H{"id": id})
}

// CommentDeleteHandler 删除评论
func (c *TicketController) CommentDeleteHandler(ctx *gin.Context) {
	req := api.TicketCommentDeleteRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Id <= 0 {
		c.Failure(ctx, http.StatusBadRequest, "参数不合法：缺少评论ID")
		return
	}
	actor, err := loadActor(ctx)
	if err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	svc := ticketService.CommentService{}
	if err := svc.Delete(actor, req.Id); err != nil {
		writeErr(ctx, &c.BaseController, err)
		return
	}
	c.JustSuccess(ctx)
}
