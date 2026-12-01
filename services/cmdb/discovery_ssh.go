package cmdb

import (
	"errors"
	"fmt"
	"strings"

	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services/instance"
)

// fingerprintScript 在被发现主机上执行的只读指纹采集脚本，输出 key=value 行。
const fingerprintScript = `echo "hostname=$(hostname 2>/dev/null)"
echo "cpu=$(nproc 2>/dev/null)"
echo "mem_mb=$(free -m 2>/dev/null | awk '/^Mem:/{print $2}')"
echo "os=$(uname -s 2>/dev/null)"
echo "ip=$(ip -4 -o addr show scope global 2>/dev/null | awk '{split($4,a,\"/\"); print a[1]; exit}')"
echo "arch=$(uname -m 2>/dev/null)"
`

// parseFingerprint 解析 key=value 输出为映射（纯函数，便于单测）
func parseFingerprint(output string) map[string]string {
	result := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "=") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key != "" && value != "" && value != "unknown" {
			result[key] = value
		}
	}
	return result
}

// DiscoverSSH 从纳管主机通过 SSH 采集指纹。
// instanceIds 为空表示全部启用主机；keyIds 可为每台主机指定使用的凭证 ID（0 表示自动选择）。
func DiscoverSSH(instanceIds []int, keyIds map[int]int) ([]DiscoveryFinding, error) {
	filter := map[int]bool{}
	for _, id := range instanceIds {
		if id > 0 {
			filter[id] = true
		}
	}
	var instances []models.OpsInstance
	query := models.DB.Where("del_flag = ? AND status = ?", "0", "1")
	if len(filter) > 0 {
		ids := make([]int, 0, len(filter))
		for id := range filter {
			ids = append(ids, id)
		}
		query = query.Where("id IN ?", ids)
	}
	if err := query.Find(&instances).Error; err != nil {
		return nil, errors.New("查询纳管主机失败")
	}

	findings := make([]DiscoveryFinding, 0, len(instances))
	errs := []string{}
	for i := range instances {
		inst := &instances[i]
		key, err := resolveDiscoveryKey(inst.ID, keyIds[inst.ID])
		if err != nil {
			errs = append(errs, fmt.Sprintf("主机 %s 无可用凭证: %v", inst.Name, err))
			continue
		}
		output, err := instance.ExecuteOnHost(instance.ExecTask{
			HostId: uint64(inst.ID), InstanceIP: inst.Ip, Port: key.Port,
			User: key.User, Credentials: key.Credentials, KeyType: key.Type,
			CommandType: models.TaskTypeCommand, Content: fingerprintScript, Timeout: 15,
		})
		if err != nil {
			hint := ""
			if len(keyIds) == 0 || keyIds[inst.ID] == 0 {
				hint = "（当前使用自动选择的凭证；可在创建任务时为这台主机指定凭证后重试）"
			}
			errs = append(errs, fmt.Sprintf("主机 %s SSH 采集失败（凭证 #%d / 用户 %s）: %v%s", inst.Name, key.ID, key.User, err, hint))
			continue
		}
		fp := parseFingerprint(output)
		name := fp["hostname"]
		if name == "" {
			name = inst.Name
		}
		ip := fp["ip"]
		if ip == "" {
			ip = inst.Ip
		}
		detail := map[string]any{
			"cpu": fp["cpu"], "mem_mb": fp["mem_mb"], "os": fp["os"],
			"arch": fp["arch"], "hostname": fp["hostname"],
		}
		findings = append(findings, DiscoveryFinding{
			Ip: ip, ModelType: models.CmdbModelServer, Name: name, Detail: detail,
		})
	}
	return findings, joinDiscoverErrors(errs)
}

// resolveDiscoveryKey 解析发现任务使用的凭证。
// keyId > 0 时使用指定凭证；否则自动挑选第一个可用的 SSH 凭证（跳过 RDP 等）。
func resolveDiscoveryKey(instanceId, keyId int) (*models.OpsKey, error) {
	if keyId > 0 {
		var key models.OpsKey
		if err := models.DB.Where("id = ? AND del_flag = ? AND status = ?", keyId, "0", "1").First(&key).Error; err != nil {
			return nil, fmt.Errorf("指定凭证 #%d 不可用", keyId)
		}
		var count int64
		if err := models.DB.Model(&models.OpsInstanceKey{}).Where("instance_id = ? AND key_id = ?", instanceId, keyId).Count(&count).Error; err != nil || count == 0 {
			return nil, fmt.Errorf("指定凭证 #%d 未绑定到该主机", keyId)
		}
		if key.Protocol != "" && !strings.EqualFold(key.Protocol, "SSH") {
			return nil, fmt.Errorf("指定凭证 #%d 协议不是 SSH", keyId)
		}
		return &key, nil
	}
	// 自动选择：只取 SSH 协议且启用的凭证，按绑定顺序取第一个
	var key models.OpsKey
	if err := models.DB.Table("ops_key").
		Joins("join ops_instance_keys on ops_key.id = ops_instance_keys.key_id").
		Where("ops_instance_keys.instance_id = ? AND ops_key.del_flag = ? AND ops_key.status = ? AND (ops_key.protocol = ? OR ops_key.protocol = '')", instanceId, "0", "1", "SSH").
		Order("ops_instance_keys.key_id asc").First(&key).Error; err != nil {
		return nil, errors.New("未绑定可用的 SSH 凭证")
	}
	return &key, nil
}

// joinDiscoverErrors 把多条局部失败拼成一条错误文本，供任务 Error 字段使用
func joinDiscoverErrors(errs []string) error {
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "; "))
}
