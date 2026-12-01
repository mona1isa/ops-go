package monitor

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/zhany/ops-go/models"
)

const instancePlaceholder = "{{instance}}"

// expandInstanceExpressions 把 PromQL 中的 {{instance}} 按启用的采集目标主机展开为多条表达式。
// 返回的 instances 与表达式一一对应；不含占位符时原样返回、instances 为空，
// 绝大多数规则走这条路径，行为与改动前一致。
func expandInstanceExpressions(expr string) ([]string, []string, error) {
	expr = strings.TrimSpace(expr)
	if !strings.Contains(expr, instancePlaceholder) {
		return []string{expr}, nil, nil
	}
	ips, err := loadEnabledInstanceIPs()
	if err != nil {
		return nil, nil, err
	}
	expanded, instances := expandWithIPs(expr, ips)
	if len(expanded) == 0 {
		return nil, nil, errors.New("没有有效的启用采集目标，无法展开 {{instance}} 占位符")
	}
	return expanded, instances, nil
}

// expandWithIPs 纯字符串展开，抽出来便于单测（不依赖数据库）
func expandWithIPs(expr string, ips []string) ([]string, []string) {
	expressions := make([]string, 0, len(ips))
	instances := make([]string, 0, len(ips))
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		// 非法值不应生成表达式，避免写出损坏的 PromQL
		if ip == "" || strings.ContainsAny(ip, "\"\\`") {
			continue
		}
		expressions = append(expressions, strings.ReplaceAll(expr, instancePlaceholder, ip))
		instances = append(instances, ip)
	}
	return expressions, instances
}

// loadEnabledInstanceIPs 读取启用的采集目标 IP，去重排序保证展开结果稳定
func loadEnabledInstanceIPs() ([]string, error) {
	var targets []models.OpsMonitorTarget
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").Find(&targets).Error; err != nil {
		return nil, fmt.Errorf("查询启用的采集目标失败: %w", err)
	}
	seen := make(map[string]bool, len(targets))
	ips := make([]string, 0, len(targets))
	for _, target := range targets {
		ip := strings.TrimSpace(target.InstanceIp)
		if ip == "" || seen[ip] {
			continue
		}
		seen[ip] = true
		ips = append(ips, ip)
	}
	sort.Strings(ips)
	return ips, nil
}
