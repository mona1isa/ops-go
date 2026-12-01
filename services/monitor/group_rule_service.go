package monitor

import (
	"context"
	"errors"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services/monitor/datasource"
	"gorm.io/gorm"
)

// GroupRuleService 组合告警规则管理服务
type GroupRuleService struct{}

// GroupRuleFilter 组合规则列表查询条件
type GroupRuleFilter struct {
	Name    string
	Logic   string
	Muted   string
	Enabled string
}

// List 分页查询组合告警规则
func (s *GroupRuleService) List(pageNum, pageSize int, filter GroupRuleFilter) (models.PageResult[models.OpsMonitorGroupRule], error) {
	result, err := models.Paginate[models.OpsMonitorGroupRule](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if filter.Name != "" {
			db = db.Where("name like ?", "%"+escapeLike(filter.Name)+"%")
		}
		if filter.Logic != "" {
			db = db.Where("logic = ?", strings.ToUpper(filter.Logic))
		}
		if filter.Muted != "" {
			db = db.Where("muted = ?", filter.Muted)
		}
		if filter.Enabled != "" {
			db = db.Where("enabled = ?", filter.Enabled)
		}
		return db.Order("id desc")
	})
	if err != nil {
		log.Println("查询组合告警规则失败：", err)
		return result, errors.New("查询组合告警规则失败")
	}
	return result, nil
}

// Add 新增组合告警规则
func (s *GroupRuleService) Add(rule *models.OpsMonitorGroupRule) error {
	if err := validateGroupRule(rule); err != nil {
		return err
	}
	if err := models.DB.Save(rule).Error; err != nil {
		log.Println("新增组合告警规则失败：", err)
		return errors.New("新增组合告警规则失败")
	}
	return nil
}

// Edit 编辑组合告警规则
func (s *GroupRuleService) Edit(rule *models.OpsMonitorGroupRule) error {
	var existing models.OpsMonitorGroupRule
	if err := models.DB.Where("id = ? AND del_flag = ?", rule.ID, "0").First(&existing).Error; err != nil {
		return errors.New("组合告警规则不存在")
	}
	if err := validateGroupRule(rule); err != nil {
		return err
	}
	rule.CreateBy = existing.CreateBy
	if err := models.DB.Model(&existing).Updates(map[string]interface{}{
		"name":          rule.Name,
		"logic":         rule.Logic,
		"rule_ids":      rule.RuleIds,
		"severity":      rule.Severity,
		"for_sec":       rule.ForSec,
		"cooldown_sec":  rule.CooldownSec,
		"silence_until": rule.SilenceUntil,
		"muted":         rule.Muted,
		"channel_ids":   rule.ChannelIds,
		"enabled":       rule.Enabled,
		"remark":        rule.Remark,
		"update_by":     rule.UpdateBy,
		"updated_at":    time.Now(),
	}).Error; err != nil {
		log.Println("编辑组合告警规则失败：", err)
		return errors.New("编辑组合告警规则失败")
	}
	return nil
}

// Delete 软删除组合告警规则，并闭环其未结束的事件
func (s *GroupRuleService) Delete(id int) error {
	var existing models.OpsMonitorGroupRule
	if err := models.DB.Where("id = ? AND del_flag = ?", id, "0").First(&existing).Error; err != nil {
		return errors.New("组合告警规则不存在")
	}
	err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&existing).Update("del_flag", "1").Error; err != nil {
			return err
		}
		now := time.Now()
		return tx.Model(&models.OpsMonitorAlertEvent{}).
			Where("group_rule_id = ? AND status IN ?", id, []int8{models.AlertStatusPending, models.AlertStatusFiring}).
			Updates(map[string]interface{}{"status": models.AlertStatusResolved, "resolved_at": &now}).Error
	})
	if err != nil {
		log.Println("删除组合告警规则失败：", err)
		return errors.New("删除组合告警规则失败")
	}
	return nil
}

// Toggle 启用/停用组合告警规则
func (s *GroupRuleService) Toggle(id int, enabled string) error {
	if enabled != "0" && enabled != "1" {
		return errors.New("启用状态非法")
	}
	if err := models.DB.Model(&models.OpsMonitorGroupRule{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("enabled", enabled).Error; err != nil {
		log.Println("更新组合告警规则状态失败：", err)
		return errors.New("更新组合告警规则状态失败")
	}
	return nil
}

// Silence 静默组合规则一段时间，秒数为 0 表示立即解除静默
func (s *GroupRuleService) Silence(id int, seconds int64) error {
	if seconds < 0 {
		return errors.New("静默时长不能为负数")
	}
	until := int64(0)
	if seconds > 0 {
		until = time.Now().Unix() + seconds
	}
	if err := models.DB.Model(&models.OpsMonitorGroupRule{}).Where("id = ? AND del_flag = ?", id, "0").
		Update("silence_until", until).Error; err != nil {
		log.Println("设置组合告警静默失败：", err)
		return errors.New("设置组合告警静默失败")
	}
	return nil
}

// GroupTestResult 组合规则试算结果
type GroupTestResult struct {
	Logic         string   `json:"logic"`
	Matched       int      `json:"matched"`
	Hit           int      `json:"hit"`
	HitInstances  []string `json:"hitInstances"`
	ChildNames    []string `json:"childNames"`
	Message       string   `json:"message"`
}

// Test 用当前数据源即时试算组合规则，不落库、不发通知
func (s *GroupRuleService) Test(logic string, ruleIds []int) (*GroupTestResult, error) {
	logic = strings.ToUpper(strings.TrimSpace(logic))
	if logic != models.GroupLogicAND && logic != models.GroupLogicOR {
		return nil, errors.New("组合逻辑仅支持 AND 或 OR")
	}
	if len(ruleIds) < 2 {
		return nil, errors.New("组合试算至少需要 2 条子规则")
	}
	if len(ruleIds) > 10 {
		return nil, errors.New("组合试算最多支持 10 条子规则")
	}

	var children []models.OpsMonitorRule
	if err := models.DB.Where("id IN ? AND del_flag = ? AND enabled = ?", ruleIds, "0", "1").Find(&children).Error; err != nil {
		return nil, err
	}
	if len(children) != dedupLen(ruleIds) {
		return nil, errors.New("部分子规则不存在或已停用")
	}

	ctx, cancel := queryContext()
	defer cancel()
	client := datasource.NewPrometheusClient()
	if !client.Available(ctx) {
		return nil, errors.New("监控数据源不可用")
	}

	hitIPs := make([]map[string]datasource.Sample, 0, len(children))
	names := make([]string, 0, len(children))
	failedIPs := map[string]bool{}
	matched := 0
	for i := range children {
		child := &children[i]
		names = append(names, child.Name)
		samples, failed, unavailable := clientSamples(client, ctx, child)
		if unavailable {
			return nil, errors.New("监控数据源不可用")
		}
		matched += len(samples)
		for ip := range failed {
			failedIPs[ip] = true
		}
		ipHits := map[string]datasource.Sample{}
		for _, sample := range samples {
			if math.IsNaN(sample.Value) || math.IsInf(sample.Value, 0) || !hit(child, sample.Value) {
				continue
			}
			if ip := sample.Instance(); ip != "" {
				ipHits[ip] = sample
			}
		}
		hitIPs = append(hitIPs, ipHits)
	}

	aggregated := aggregateGroupHits(hitIPs, logic, failedIPs)
	result := &GroupTestResult{Logic: logic, Matched: matched, Hit: len(aggregated), ChildNames: names}
	for _, item := range aggregated {
		result.HitInstances = append(result.HitInstances, item.IP)
	}
	switch {
	case matched == 0:
		result.Message = "子规则没有匹配到任何监控序列"
	case result.Hit == 0:
		result.Message = "子规则有效，当前没有主机满足组合条件"
	default:
		result.Message = "当前有 " + strconv.Itoa(result.Hit) + " 台主机满足组合条件"
	}
	return result, nil
}

// clientSamples 试算专用：用 client 直接查询单条规则，复用 queryRuleSamples 的展开+hit 前置逻辑。
func clientSamples(client *datasource.PrometheusClient, ctx context.Context, rule *models.OpsMonitorRule) ([]datasource.Sample, map[string]bool, bool) {
	exprs, instances, err := expandInstanceExpressions(rule.PromQL)
	if err != nil {
		return nil, nil, false
	}
	samples := make([]datasource.Sample, 0)
	failedIPs := map[string]bool{}
	for i, query := range exprs {
		part, queryErr := client.Query(ctx, query)
		if queryErr != nil {
			if errors.Is(queryErr, datasource.ErrDatasourceUnavailable) {
				return nil, nil, true
			}
			if i < len(instances) {
				failedIPs[instances[i]] = true
			}
			continue
		}
		samples = append(samples, part...)
	}
	return samples, failedIPs, false
}

func dedupLen(ids []int) int {
	seen := map[int]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	return len(seen)
}

// validateGroupRule 校验并规范化组合规则字段
func validateGroupRule(rule *models.OpsMonitorGroupRule) error {
	rule.Name = strings.TrimSpace(rule.Name)
	if rule.Name == "" {
		return errors.New("组合规则名称不能为空")
	}
	if len([]rune(rule.Name)) > 128 {
		return errors.New("组合规则名称过长")
	}
	rule.Logic = strings.ToUpper(strings.TrimSpace(rule.Logic))
	if rule.Logic != models.GroupLogicAND && rule.Logic != models.GroupLogicOR {
		return errors.New("组合逻辑仅支持 AND 或 OR")
	}
	if _, err := parseRuleIds(rule.RuleIds); err != nil {
		return err
	}
	rule.RuleIds = normalizeRuleIds(rule.RuleIds)
	switch rule.Severity {
	case models.SeverityCritical, models.SeverityWarning, models.SeverityInfo:
	default:
		rule.Severity = models.SeverityWarning
	}
	if rule.ForSec < 0 || rule.ForSec > 86400 {
		return errors.New("持续时长需在 0 到 86400 秒之间")
	}
	if rule.CooldownSec < 0 {
		rule.CooldownSec = 0
	}
	if rule.CooldownSec > 86400*30 {
		return errors.New("冷却时长不能超过 30 天")
	}
	if rule.SilenceUntil < 0 {
		rule.SilenceUntil = 0
	}
	if rule.Muted != "0" && rule.Muted != "1" {
		rule.Muted = "0"
	}
	if rule.Enabled != "0" && rule.Enabled != "1" {
		rule.Enabled = "1"
	}
	rule.ChannelIds = channelIdsText(rule.ChannelIds)
	rule.Name = truncate(rule.Name, 128)
	return nil
}

// normalizeRuleIds 去重并规范化为逗号分隔文本
func normalizeRuleIds(text string) string {
	ids, err := parseRuleIds(text)
	if err != nil {
		return text
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.Itoa(id))
	}
	return strings.Join(parts, ",")
}
