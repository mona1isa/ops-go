package ticket

import (
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// CommentService 工单评论（与详情相同的 canView 数据范围）
type CommentService struct{}

// Add 发表评论：能查看该工单的用户均可评论（含终态）
func (s *CommentService) Add(actor *Actor, ticketId int, content string) (int, error) {
	if ticketId <= 0 {
		return 0, badRequest("参数不合法：缺少工单ID")
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return 0, badRequest("评论内容不能为空")
	}
	if utf8.RuneCountInString(content) > 2000 {
		return 0, badRequest("评论内容不能超过 2000 个字符")
	}
	ticketSvc := &TicketService{}
	ticket, err := ticketSvc.loadTicket(ticketId)
	if err != nil {
		log.Println("查询工单失败：", err)
		return 0, errors.New("查询工单失败")
	}
	if ticket == nil {
		return 0, forbidden("工单不存在或无权查看")
	}
	nodes, err := ticketSvc.loadTicketNodes(ticket.ID)
	if err != nil {
		log.Println("查询工单审批节点失败：", err)
		return 0, errors.New("查询工单失败")
	}
	handled, err := ticketSvc.loadHandledFlag(actor.UserId, ticket.ID)
	if err != nil {
		log.Println("查询经手记录失败：", err)
		return 0, errors.New("查询工单失败")
	}
	if !CanViewTicket(actor, ticket, nodes, handled) {
		return 0, forbidden("工单不存在或无权查看")
	}
	comment := models.OpsTicketComment{
		TicketId: ticket.ID,
		UserId:   actor.UserId,
		UserName: actor.UserName,
		Content:  content,
	}
	comment.CreateBy = actor.UserName
	comment.DelFlag = "0"
	if err := models.DB.Create(&comment).Error; err != nil {
		log.Println("发表评论失败：", err)
		return 0, errors.New("发表评论失败")
	}
	return comment.ID, nil
}

// Delete 删除评论：仅作者本人或工单管理员；软删
func (s *CommentService) Delete(actor *Actor, commentId int) error {
	if commentId <= 0 {
		return badRequest("参数不合法：缺少评论ID")
	}
	var comment models.OpsTicketComment
	if err := models.DB.Where("id = ? AND del_flag = ?", commentId, "0").First(&comment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return badRequest("评论不存在或已删除")
		}
		log.Println("查询评论失败：", err)
		return errors.New("查询评论失败")
	}
	if comment.UserId != actor.UserId && !actor.IsTicketAdmin {
		return forbidden("仅评论作者或工单管理员可删除评论")
	}
	res := models.DB.Model(&models.OpsTicketComment{}).
		Where("id = ? AND del_flag = ?", comment.ID, "0").
		Updates(map[string]any{"del_flag": "1", "update_by": actor.UserName})
	if res.Error != nil {
		log.Println("删除评论失败：", res.Error)
		return errors.New("删除评论失败")
	}
	if res.RowsAffected == 0 {
		return badRequest("评论不存在或已删除")
	}
	return nil
}
