package configmgmt

import (
	"errors"
	"strings"

	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	"github.com/zhany/ops-go/models"
)

// TargetService 目标主机/分组下拉（按 ops_user_instance_auth 限制）
type TargetService struct{}

// Options 返回当前用户可见的启用主机与分组
func (s *TargetService) Options(req *api.TargetOptionsRequest, actor *Actor) (*api.TargetOptionsResponse, error) {
	kw := strings.ToLower(strings.TrimSpace(req.Keyword))
	resp := &api.TargetOptionsResponse{Hosts: []api.TargetHostItem{}, Groups: []api.TargetGroupItem{}}
	var hostIds []int
	var groupIds []int
	if actor.IsSuperAdmin {
		if err := models.DB.Model(&models.OpsGroup{}).Where("del_flag = ?", "0").Pluck("id", &groupIds).Error; err != nil {
			return nil, errors.New("查询分组失败")
		}
		if err := models.DB.Model(&models.OpsInstance{}).
			Where("status = ? AND del_flag = ?", "1", "0").Pluck("id", &hostIds).Error; err != nil {
			return nil, errors.New("查询主机失败")
		}
	} else {
		gids, err := authorizedGroupIDs(actor)
		if err != nil {
			return nil, errors.New("查询分组授权失败")
		}
		groupIds = gids
		allowed, err := authorizedInstanceIDs(actor)
		if err != nil {
			return nil, errors.New("查询主机授权失败")
		}
		for id := range allowed {
			hostIds = append(hostIds, id)
		}
	}
	// 分组
	groups := make([]models.OpsGroup, 0)
	if len(groupIds) > 0 {
		q := models.DB.Where("id IN ? AND del_flag = ?", groupIds, "0")
		if kw != "" {
			q = q.Where("LOWER(name) LIKE ?", "%"+kw+"%")
		}
		if err := q.Order("id asc").Find(&groups).Error; err != nil {
			return nil, errors.New("查询分组失败")
		}
	}
	for i := range groups {
		resp.Groups = append(resp.Groups, api.TargetGroupItem{Id: groups[i].ID, Name: groups[i].Name, ParentId: groups[i].ParentId})
	}
	// 主机（启用/未删除 + 关键词）
	hosts := make([]models.OpsInstance, 0)
	if len(hostIds) > 0 {
		q := models.DB.Where("id IN ? AND status = ? AND del_flag = ?", ParseIDs(CanonicalIDs(hostIds)), "1", "0")
		if kw != "" {
			q = q.Where("(LOWER(name) LIKE ? OR LOWER(ip) LIKE ?)", "%"+kw+"%", "%"+kw+"%")
		}
		if err := q.Order("id asc").Find(&hosts).Error; err != nil {
			return nil, errors.New("查询主机失败")
		}
	}
	// 主机所属分组
	groupMap := map[int][]int{}
	if len(hosts) > 0 {
		hostIdList := make([]int, 0, len(hosts))
		for i := range hosts {
			hostIdList = append(hostIdList, hosts[i].ID)
		}
		var links []models.OpsInstanceGroup
		if err := models.DB.Where("instance_id IN ?", hostIdList).Find(&links).Error; err != nil {
			return nil, errors.New("查询主机分组失败")
		}
		for _, l := range links {
			groupMap[l.InstanceId] = append(groupMap[l.InstanceId], l.GroupId)
		}
	}
	for i := range hosts {
		h := &hosts[i]
		groupIdsForHost := groupMap[h.ID]
		if groupIdsForHost == nil {
			groupIdsForHost = []int{}
		}
		resp.Hosts = append(resp.Hosts, api.TargetHostItem{
			Id: h.ID, Name: h.Name, Ip: h.Ip, Os: h.Os, GroupIds: groupIdsForHost,
		})
	}
	return resp, nil
}
