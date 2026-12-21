package ticket

import (
	"strconv"

	"github.com/zhany/ops-go/models"
	systemService "github.com/zhany/ops-go/services/system"
)

// Actor 请求操作人身份：由 gin.Context 的 userId/userName 构造，绝不信任请求体里的操作人字段。
type Actor struct {
	UserId        int
	UserName      string
	RoleIds       []int           // 仅启用中的角色（sys_role.status='1'）
	IsSuperAdmin  bool            // UserId == 1
	IsTicketAdmin bool            // IsSuperAdmin || 拥有权限点 ticket:all:list
	Perms         map[string]bool // 权限点集合（用于 actions 计算 ticket:execute 等）
}

// HasPerm 是否拥有权限点；超管直接放行
func (a *Actor) HasPerm(perm string) bool {
	if a == nil {
		return false
	}
	if a.IsSuperAdmin {
		return true
	}
	if a.Perms == nil {
		return false
	}
	return a.Perms[perm]
}

// LoadActor 加载操作人身份：启用角色、权限点、管理员数据范围判定。
func LoadActor(userId int, userName string) (*Actor, error) {
	actor := &Actor{
		UserId:       userId,
		UserName:     userName,
		RoleIds:      []int{},
		IsSuperAdmin: userId == models.AdminUserId,
		Perms:        map[string]bool{},
	}

	var roleIds []int
	if err := models.DB.Table(models.TableSysUserRole+" AS ur").
		Joins("JOIN "+models.TableSysRole+" AS r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.status = ? AND r.del_flag = ?", userId, "1", "0").
		Pluck("r.id", &roleIds).Error; err != nil {
		return nil, err
	}
	if roleIds != nil {
		actor.RoleIds = roleIds
	}

	perms := systemService.GetUserPerms(strconv.Itoa(userId))
	for _, perm := range perms {
		if perm != "" {
			actor.Perms[perm] = true
		}
	}
	actor.IsTicketAdmin = actor.IsSuperAdmin || actor.Perms[PermTicketAllList]
	return actor, nil
}
