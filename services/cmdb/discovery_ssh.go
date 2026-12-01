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
// instanceIds 为空表示全部启用主机。
func DiscoverSSH(instanceIds []int) ([]DiscoveryFinding, error) {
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
		key, err := firstInstanceKey(inst.ID)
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
			errs = append(errs, fmt.Sprintf("主机 %s SSH 采集失败: %v", inst.Name, err))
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

// firstInstanceKey 取主机绑定的第一个可用凭证（复用 health_check_service 的模式）
func firstInstanceKey(instanceId int) (*models.OpsKey, error) {
	var binding models.OpsInstanceKey
	if err := models.DB.Where("instance_id = ?", instanceId).First(&binding).Error; err != nil {
		return nil, errors.New("未绑定凭证")
	}
	var key models.OpsKey
	if err := models.DB.Where("id = ? AND del_flag = ? AND status = ?", binding.KeyId, "0", "1").First(&key).Error; err != nil {
		return nil, errors.New("凭证不可用")
	}
	if key.Protocol != "" && !strings.EqualFold(key.Protocol, "SSH") {
		return nil, errors.New("凭证协议不是 SSH")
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
