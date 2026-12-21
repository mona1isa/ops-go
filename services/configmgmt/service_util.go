package configmgmt

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	api "github.com/zhany/ops-go/controllers/configmgmt/api"
	"github.com/zhany/ops-go/models"
	instanceService "github.com/zhany/ops-go/services/instance"
	"github.com/zhany/ops-go/utils"
	"gorm.io/gorm"
)

func encryptSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	return utils.EncryptPassword(plain)
}

func decryptSecret(cipher string) (string, error) {
	if cipher == "" {
		return "", nil
	}
	return utils.DecryptKey(cipher)
}

func variableDefsToJSON(defs []VariableDef) string {
	if defs == nil {
		defs = []VariableDef{}
	}
	b, err := jsonMarshal(defs)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// jsonMarshal 由 service_util 统一调用，避免各处重复处理错误。
func jsonMarshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func toVariableSourceItems(results []VarSourceResult) []api.VariableSourceItem {
	out := make([]api.VariableSourceItem, 0, len(results))
	for _, r := range results {
		out = append(out, api.VariableSourceItem{
			Name: r.Name, Type: r.Type, Required: r.Required, Sensitive: r.Sensitive,
			Source: r.Source, Value: r.Value, DefaultValue: r.DefaultValue, Used: r.Used,
		})
	}
	return out
}

func toCommandPreviewItems(steps []CommandStep) []api.CommandPreviewItem {
	out := make([]api.CommandPreviewItem, 0, len(steps))
	for _, st := range steps {
		out = append(out, api.CommandPreviewItem{Step: st.Step, Title: st.Title, Command: st.Command})
	}
	return out
}

func hostSpecFromBinding(b *models.OpsConfigBinding) HostSpec {
	return HostSpec{
		RemotePath:    b.RemotePath,
		FileMode:      b.FileMode,
		FileOwner:     b.FileOwner,
		FileGroup:     b.FileGroup,
		UseSudo:       FlagBool(b.UseSudo),
		BackupEnabled: FlagBool(b.BackupEnabled),
		BackupKeep:    b.BackupKeep,
		ValidateCmd:   b.ValidateCmd,
		ReloadCmd:     b.ReloadCmd,
		Timeout:       b.Timeout,
	}
}

// expandTargetHosts 展开目标为启用的主机（host 直接取；group 经 ops_instance_group 展开），按 id 升序、去重。
func expandTargetHosts(targetType string, targetIds []int) ([]models.OpsInstance, error) {
	ids := ParseIDs(CanonicalIDs(targetIds))
	if len(ids) == 0 {
		return []models.OpsInstance{}, nil
	}
	instanceIds := make([]int, 0, len(ids))
	switch targetType {
	case TargetTypeHost:
		instanceIds = append(instanceIds, ids...)
	case TargetTypeGroup:
		var groupInstances []int
		if err := models.DB.Model(&models.OpsInstanceGroup{}).
			Where("group_id IN ?", ids).Pluck("instance_id", &groupInstances).Error; err != nil {
			return nil, err
		}
		instanceIds = append(instanceIds, groupInstances...)
	default:
		return nil, fmt.Errorf("目标类型不合法，仅支持 host/group")
	}
	unique := ParseIDs(CanonicalIDs(instanceIds))
	if len(unique) == 0 {
		return []models.OpsInstance{}, nil
	}
	var hosts []models.OpsInstance
	if err := models.DB.Where("id IN ? AND status = ? AND del_flag = ?", unique, "1", "0").
		Order("id asc").Find(&hosts).Error; err != nil {
		return nil, err
	}
	return hosts, nil
}

// validateTargetIdsExist 保存配置项时的目标存在性校验（不做授权拒绝）。
func validateTargetIdsExist(targetType string, ids []int) error {
	if len(ids) == 0 {
		return errors.New("目标不能为空")
	}
	found := make([]int, 0, len(ids))
	switch targetType {
	case TargetTypeHost:
		if err := models.DB.Model(&models.OpsInstance{}).
			Where("id IN ? AND del_flag = ?", ids, "0").Pluck("id", &found).Error; err != nil {
			return errors.New("校验目标主机失败")
		}
	case TargetTypeGroup:
		if err := models.DB.Model(&models.OpsGroup{}).
			Where("id IN ? AND del_flag = ?", ids, "0").Pluck("id", &found).Error; err != nil {
			return errors.New("校验目标分组失败")
		}
	default:
		return errors.New("目标类型不合法，仅支持 host/group")
	}
	foundSet := map[int]bool{}
	for _, id := range found {
		foundSet[id] = true
	}
	missing := make([]string, 0)
	for _, id := range ids {
		if !foundSet[id] {
			missing = append(missing, fmt.Sprintf("%d", id))
		}
	}
	if len(missing) > 0 {
		if targetType == TargetTypeHost {
			return fmt.Errorf("目标主机不存在：%s", strings.Join(missing, "、"))
		}
		return fmt.Errorf("目标分组不存在：%s", strings.Join(missing, "、"))
	}
	return nil
}

// authorizedInstanceIDs 非超管用户经 ops_user_instance_auth 授权的主机集合（含授权分组展开）。
func authorizedInstanceIDs(actor *Actor) (map[int]bool, error) {
	out := map[int]bool{}
	if actor == nil {
		return out, nil
	}
	if actor.IsSuperAdmin {
		return out, nil
	}
	var auths []models.OpsUserInstanceAuth
	if err := models.DB.Where("user_id = ? AND del_flag = ?", actor.UserId, "0").Find(&auths).Error; err != nil {
		return out, err
	}
	direct := make([]int, 0)
	groupIds := make([]int, 0)
	for _, a := range auths {
		switch a.AuthType {
		case 1:
			if a.InstanceId > 0 {
				direct = append(direct, a.InstanceId)
				out[a.InstanceId] = true
			}
		case 2:
			if a.GroupId > 0 {
				groupIds = append(groupIds, a.GroupId)
			}
		}
	}
	_ = direct
	if len(groupIds) > 0 {
		var groupInstances []int
		if err := models.DB.Model(&models.OpsInstanceGroup{}).
			Where("group_id IN ?", ParseIDs(CanonicalIDs(groupIds))).
			Pluck("instance_id", &groupInstances).Error; err != nil {
			return out, err
		}
		for _, id := range groupInstances {
			if id > 0 {
				out[id] = true
			}
		}
	}
	return out, nil
}

// authorizedGroupIDs 非超管用户被授权的分组 ID 列表。
func authorizedGroupIDs(actor *Actor) ([]int, error) {
	if actor == nil || actor.IsSuperAdmin {
		return []int{}, nil
	}
	var auths []models.OpsUserInstanceAuth
	if err := models.DB.Where("user_id = ? AND del_flag = ? AND auth_type = ?", actor.UserId, "0", 2).
		Find(&auths).Error; err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(auths))
	for _, a := range auths {
		if a.GroupId > 0 {
			ids = append(ids, a.GroupId)
		}
	}
	return ParseIDs(CanonicalIDs(ids)), nil
}

// checkHostAuthorization 非超管必须对所有目标主机有授权，否则列出未授权主机名拒绝。
func checkHostAuthorization(actor *Actor, hosts []models.OpsInstance) error {
	if actor == nil || actor.IsSuperAdmin {
		return nil
	}
	allowed, err := authorizedInstanceIDs(actor)
	if err != nil {
		return errors.New("查询主机授权失败")
	}
	denied := make([]string, 0)
	for _, h := range hosts {
		if !allowed[h.ID] {
			name := h.Name
			if name == "" {
				name = fmt.Sprintf("#%d", h.ID)
			}
			denied = append(denied, name)
		}
	}
	if len(denied) > 0 {
		return forbidden("无权操作以下主机：" + strings.Join(denied, "、"))
	}
	return nil
}

// resolveCredentials 逐主机解析可用凭证（启用且未删除），取 ID 最小的一条。
func resolveCredentials(actor *Actor, hosts []models.OpsInstance) (map[int]models.OpsKey, error) {
	out := make(map[int]models.OpsKey, len(hosts))
	missing := make([]string, 0)
	for _, h := range hosts {
		keys, err := instanceService.GetUserAvailableKeys(actor.UserId, h.ID, actor.IsSuperAdmin)
		if err != nil {
			return nil, err
		}
		usable := make([]models.OpsKey, 0, len(keys))
		for _, k := range keys {
			if k.Status == "1" && k.DelFlag == "0" {
				usable = append(usable, k)
			}
		}
		if len(usable) == 0 {
			name := h.Name
			if name == "" {
				name = fmt.Sprintf("#%d", h.ID)
			}
			missing = append(missing, name)
			continue
		}
		sort.Slice(usable, func(i, j int) bool { return usable[i].ID < usable[j].ID })
		out[h.ID] = usable[0]
	}
	if len(missing) > 0 {
		return nil, badRequest("以下主机未授权登录凭证：" + strings.Join(missing, "、"))
	}
	return out, nil
}

// resolveTargetsWithAuth 目标解析 + 授权校验 + 凭证解析（预览/确认/Ansible 共用）。
func resolveTargetsWithAuth(actor *Actor, targetType string, targetIds []int) ([]models.OpsInstance, map[int]models.OpsKey, error) {
	if actor == nil {
		return nil, nil, forbidden("无法识别当前用户")
	}
	if targetType != TargetTypeHost && targetType != TargetTypeGroup {
		return nil, nil, badRequest("目标类型不合法，仅支持 host/group")
	}
	ids := ParseIDs(CanonicalIDs(targetIds))
	if len(ids) == 0 {
		return nil, nil, badRequest("目标不能为空")
	}
	if err := validateTargetIdsExist(targetType, ids); err != nil {
		return nil, nil, badRequest(err.Error())
	}
	if targetType == TargetTypeHost {
		// 主机目标必须全部存在且启用
		var enabledIds []int
		if err := models.DB.Model(&models.OpsInstance{}).
			Where("id IN ? AND status = ? AND del_flag = ?", ids, "1", "0").
			Pluck("id", &enabledIds).Error; err != nil {
			return nil, nil, errors.New("校验目标主机失败")
		}
		enabledSet := map[int]bool{}
		for _, id := range enabledIds {
			enabledSet[id] = true
		}
		disabled := make([]string, 0)
		for _, id := range ids {
			if !enabledSet[id] {
				disabled = append(disabled, fmt.Sprintf("#%d", id))
			}
		}
		if len(disabled) > 0 {
			return nil, nil, badRequest("目标主机不存在或已停用：" + strings.Join(disabled, "、"))
		}
	}
	hosts, err := expandTargetHosts(targetType, ids)
	if err != nil {
		return nil, nil, errors.New("展开目标主机失败")
	}
	if len(hosts) == 0 {
		return nil, nil, badRequest("目标未解析到任何可用主机")
	}
	if err := checkHostAuthorization(actor, hosts); err != nil {
		return nil, nil, err
	}
	keys, err := resolveCredentials(actor, hosts)
	if err != nil {
		return nil, nil, err
	}
	return hosts, keys, nil
}

func taskNo(prefix string, id int, t time.Time) string {
	return fmt.Sprintf("%s%s-%06d", prefix, t.Format("20060102"), id)
}

func tempTaskNo(prefix string) (string, error) {
	hexStr, err := randomHex(8)
	if err != nil {
		return "", err
	}
	return "TMP-" + prefix + "-" + hexStr, nil
}

// truncateField 按字符数截断（用于 varchar 字段落库）。
func truncateField(s string, max int) string {
	return truncateRunes(s, max)
}

// isValidTransition 辅助日志使用。
func logErr(msg string, err error) {
	if err != nil {
		log.Printf("%s：%v\n", msg, err)
	}
}

// notFoundAsNil 统一处理 gorm.ErrRecordNotFound。
func isRecordNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
