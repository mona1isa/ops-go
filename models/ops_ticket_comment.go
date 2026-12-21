package models

// OpsTicketComment 工单评论（软删除 del_flag='1'）。
type OpsTicketComment struct {
	TicketId int    `gorm:"column:ticket_id;type:int(11);not null;comment:工单ID" json:"ticketId"`
	UserId   int    `gorm:"column:user_id;type:int(11);not null;comment:评论人ID" json:"userId"`
	UserName string `gorm:"column:user_name;type:varchar(32);not null;comment:评论人用户名" json:"userName"`
	Content  string `gorm:"column:content;type:varchar(2000);not null;comment:内容" json:"content"`
	Base
}

const TableOpsTicketComment = "ops_ticket_comment"

func (OpsTicketComment) TableName() string {
	return TableOpsTicketComment
}
