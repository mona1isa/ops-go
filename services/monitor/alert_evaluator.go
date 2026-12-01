package monitor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services/monitor/datasource"
)

// EvaluatorService 告警规则评估服务：查询 Prometheus 并推进告警事件状态机
type EvaluatorService struct {
	Interval time.Duration
	client   *datasource.PrometheusClient
	notifier *NotifierService

	running   bool
	runningMu sync.Mutex
	ready     bool
	readyMu   sync.Mutex
	ruleErr   map[int]string
	ruleErrMu sync.Mutex
}

// NewEvaluatorService 按环境变量构造评估服务
func NewEvaluatorService() *EvaluatorService {
	return &EvaluatorService{
		Interval: time.Duration(evalIntervalSec()) * time.Second,
		client:   datasource.NewPrometheusClient(),
		notifier: &NotifierService{},
		ruleErr:  map[int]string{},
	}
}

// Start 常驻运行，启动前等待采集器把首批数据推入数据源
func (e *EvaluatorService) Start() {
	if e.Interval <= 0 {
		e.Interval = 30 * time.Second
	}
	log.Printf("告警规则评估服务已启动，评估间隔 %s", e.Interval)
	time.Sleep(5 * time.Second)
	e.evalOnce(context.Background())

	ticker := time.NewTicker(e.Interval)
	defer ticker.Stop()
	for range ticker.C {
		e.evalOnce(context.Background())
	}
}

// evalOnce 一轮评估：数据源不可用时整轮跳过，绝不把中断当作恢复
func (e *EvaluatorService) evalOnce(ctx context.Context) {
	if !e.acquireRound() {
		log.Println("上一轮告警评估尚未结束，跳过本轮")
		return
	}
	defer e.releaseRound()

	rules := e.loadRules()
	groups := e.loadGroupRules()
	if len(rules) == 0 && len(groups) == 0 {
		return
	}
	if !e.client.Available(ctx) {
		e.logReady(false, len(rules)+len(groups))
		return
	}
	e.logReady(true, len(rules)+len(groups))

	for i := range rules {
		e.evalRule(ctx, &rules[i])
	}
	e.evalGroupRules(ctx, groups)
}

func (e *EvaluatorService) acquireRound() bool {
	e.runningMu.Lock()
	defer e.runningMu.Unlock()
	if e.running {
		return false
	}
	e.running = true
	return true
}

func (e *EvaluatorService) releaseRound() {
	e.runningMu.Lock()
	e.running = false
	e.runningMu.Unlock()
}

func (e *EvaluatorService) loadRules() []models.OpsMonitorRule {
	var rules []models.OpsMonitorRule
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").Find(&rules).Error; err != nil {
		log.Println("查询启用中的告警规则异常:", err)
		return nil
	}
	return rules
}

func (e *EvaluatorService) loadGroupRules() []models.OpsMonitorGroupRule {
	var rules []models.OpsMonitorGroupRule
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").Find(&rules).Error; err != nil {
		log.Println("查询启用中的组合告警规则异常:", err)
		return nil
	}
	return rules
}

// evalGroupRules 逐条评估组合告警规则：对子规则分别查询命中主机，再按 AND/OR 聚合。
func (e *EvaluatorService) evalGroupRules(ctx context.Context, groups []models.OpsMonitorGroupRule) {
	for i := range groups {
		e.evalGroupRule(ctx, &groups[i])
	}
}

func (e *EvaluatorService) evalGroupRule(ctx context.Context, group *models.OpsMonitorGroupRule) {
	ids, err := parseRuleIds(group.RuleIds)
	if err != nil {
		e.recordGroupRuleError(group.ID, err.Error())
		return
	}
	logic := strings.ToUpper(strings.TrimSpace(group.Logic))
	if logic != models.GroupLogicAND && logic != models.GroupLogicOR {
		e.recordGroupRuleError(group.ID, "组合逻辑仅支持 AND 或 OR")
		return
	}

	var children []models.OpsMonitorRule
	if err := models.DB.Where("id IN ? AND del_flag = ? AND enabled = ?", ids, "0", "1").Find(&children).Error; err != nil {
		e.recordGroupRuleError(group.ID, "查询子规则失败: "+err.Error())
		return
	}
	if len(children) != len(ids) {
		e.recordGroupRuleError(group.ID, fmt.Sprintf("子规则缺失或已停用（需要 %d 条，有效 %d 条）", len(ids), len(children)))
		return
	}

	// 子规则命中主机集合 + 查询失败主机集合
	hitIPs := make([]map[string]datasource.Sample, 0, len(children))
	failedIPs := map[string]bool{}
	for i := range children {
		child := &children[i]
		samples, failed, unavailable := e.queryRuleSamples(ctx, child.ID, child.PromQL)
		if unavailable {
			return
		}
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

	// 任一子规则查询失败的主机整体跳过本轮（既不命中也不恢复）
	aggregated := aggregateGroupHits(hitIPs, logic, failedIPs)
	hits := map[string]datasource.Sample{}
	for _, item := range aggregated {
		labels := map[string]string{"instance": item.IP, "__group__": group.Name}
		hits[groupFingerprint(group.ID, labels)] = item.Sample
	}

	summary := buildGroupSummary(group, logic, children, aggregated)
	view := viewFromGroupRule(group, summary)
	e.recordGroupRuleError(group.ID, "")
	e.advanceState(ctx, view, hits, failedIPs)
}

// aggregateGroupHits 按主机聚合多条子规则命中结果：AND=全部命中，OR=任一命中。
// 查询失败的主机永远不纳入结果，避免误判恢复。
func aggregateGroupHits(hitIPs []map[string]datasource.Sample, logic string, failedIPs map[string]bool) []groupHit {
	if len(hitIPs) == 0 {
		return nil
	}
	// 收集所有候选主机
	candidates := map[string]bool{}
	for _, hits := range hitIPs {
		for ip := range hits {
			if !failedIPs[ip] {
				candidates[ip] = true
			}
		}
	}
	result := make([]groupHit, 0, len(candidates))
	for ip := range candidates {
		all := true
		var sample datasource.Sample
		found := 0
		for _, hits := range hitIPs {
			s, ok := hits[ip]
			if !ok {
				all = false
				continue
			}
			found++
			if found == 1 {
				sample = s
			}
		}
		if (logic == models.GroupLogicAND && all) || (logic == models.GroupLogicOR && found > 0) {
			result = append(result, groupHit{IP: ip, Sample: sample})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].IP < result[j].IP })
	return result
}

type groupHit struct {
	IP     string
	Sample datasource.Sample
}

func buildGroupSummary(group *models.OpsMonitorGroupRule, logic string, children []models.OpsMonitorRule, hits []groupHit) string {
	names := make([]string, 0, len(children))
	for i := range children {
		names = append(names, children[i].Name)
	}
	joiner := " 或 "
	if logic == models.GroupLogicAND {
		joiner = " 且 "
	}
	condition := strings.Join(names, joiner)
	ips := make([]string, 0, len(hits))
	for _, item := range hits {
		ips = append(ips, item.IP)
	}
	text := "组合规则 " + group.Name + "（" + condition + "）命中主机: " + strings.Join(ips, ",")
	return truncate(text, 500)
}

func parseRuleIds(text string) ([]int, error) {
	fields := strings.Split(text, ",")
	ids := make([]int, 0, len(fields))
	seen := map[int]bool{}
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		id, err := strconv.Atoi(field)
		if err != nil || id <= 0 {
			return nil, errors.New("子规则ID列表包含非法值")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) < 2 {
		return nil, errors.New("组合规则至少需要 2 条子规则")
	}
	if len(ids) > 10 {
		return nil, errors.New("组合规则最多支持 10 条子规则")
	}
	return ids, nil
}

// recordGroupRuleError 组合规则错误日志去重（复用普通规则的映射，ID 加偏移避免冲突）
func (e *EvaluatorService) recordGroupRuleError(id int, msg string) {
	e.ruleErrMu.Lock()
	defer e.ruleErrMu.Unlock()
	key := id + 1000000
	previous, exists := e.ruleErr[key]
	if msg == "" {
		delete(e.ruleErr, key)
		if exists && previous != "" {
			log.Printf("组合告警规则 %d 已恢复正常评估", id)
		}
		return
	}
	if exists && previous == msg {
		return
	}
	e.ruleErr[key] = msg
	log.Printf("组合告警规则评估失败 rule=%d: %s", id, msg)
}

// alertRuleView 评估状态机统一视图：普通规则与组合规则都转换为它后复用同一套事件流程。
type alertRuleView struct {
	ID           int
	Name         string
	Metric       string
	Operator     string
	Threshold    float64
	Severity     int8
	ForSec       int
	CooldownSec  int
	SilenceUntil int64
	Muted        string
	ChannelIds   string
	GroupRuleID  int
	Source       string
	Summary      func(sample datasource.Sample) string
}

func viewFromRule(rule *models.OpsMonitorRule) alertRuleView {
	return alertRuleView{
		ID:           rule.ID,
		Name:         rule.Name,
		Metric:       rule.Metric,
		Operator:     rule.Operator,
		Threshold:    rule.Threshold,
		Severity:     rule.Severity,
		ForSec:       rule.ForSec,
		CooldownSec:  rule.CooldownSec,
		SilenceUntil: rule.SilenceUntil,
		Muted:        rule.Muted,
		ChannelIds:   rule.ChannelIds,
		GroupRuleID:  0,
		Source:       models.AlertSourceMonitor,
		Summary:      func(sample datasource.Sample) string { return buildSummary(rule, sample) },
	}
}

func viewFromGroupRule(rule *models.OpsMonitorGroupRule, summary string) alertRuleView {
	return alertRuleView{
		ID:           rule.ID,
		Name:         rule.Name,
		Metric:       "组合告警",
		Severity:     rule.Severity,
		ForSec:       rule.ForSec,
		CooldownSec:  rule.CooldownSec,
		SilenceUntil: rule.SilenceUntil,
		Muted:        rule.Muted,
		ChannelIds:   rule.ChannelIds,
		GroupRuleID:  rule.ID,
		Source:       models.AlertSourceGroup,
		Summary:      func(sample datasource.Sample) string { return truncate(summary, 500) },
	}
}

// queryRuleSamples 执行表达式展开与查询，返回有效样本和查询失败的主机集合。
// 从 evalRule 中抽出供普通/组合评估共用，不碰状态机。
func (e *EvaluatorService) queryRuleSamples(ctx context.Context, ruleID int, expr string) ([]datasource.Sample, map[string]bool, bool) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		e.recordRuleError(ruleID, "规则缺少 PromQL 表达式")
		return nil, nil, false
	}
	exprs, instances, err := expandInstanceExpressions(expr)
	if err != nil {
		e.recordRuleError(ruleID, err.Error())
		return nil, nil, false
	}
	samples := make([]datasource.Sample, 0)
	failedIPs := map[string]bool{}
	for i, query := range exprs {
		part, queryErr := e.client.Query(ctx, query)
		if queryErr != nil {
			if errors.Is(queryErr, datasource.ErrDatasourceUnavailable) {
				e.logReady(false, 1)
				return nil, nil, true
			}
			if i < len(instances) {
				failedIPs[instances[i]] = true
			}
			continue
		}
		samples = append(samples, part...)
	}
	if len(failedIPs) > 0 {
		e.recordRuleError(ruleID, fmt.Sprintf("%d/%d 台主机查询失败，已按其余结果评估", len(failedIPs), len(exprs)))
	} else {
		e.recordRuleError(ruleID, "")
	}
	return samples, failedIPs, false
}

// evalRule 单条规则的状态机推进：命中序列建/推进事件，消失的未闭环事件转恢复
func (e *EvaluatorService) evalRule(ctx context.Context, rule *models.OpsMonitorRule) {
	view := viewFromRule(rule)
	samples, failedIPs, unavailable := e.queryRuleSamples(ctx, rule.ID, rule.PromQL)
	if unavailable {
		return
	}
	hits := map[string]datasource.Sample{}
	for _, sample := range samples {
		if math.IsNaN(sample.Value) || math.IsInf(sample.Value, 0) || !hit(rule, sample.Value) {
			continue
		}
		hits[fingerprintByID(rule.ID, sample.Labels)] = sample
	}
	e.advanceState(ctx, view, hits, failedIPs)
}

// advanceState 通用状态机：命中序列建/推进事件，消失的未闭环事件转恢复。
// 组合规则与单规则共用，只是 view 与指纹前缀不同。
func (e *EvaluatorService) advanceState(ctx context.Context, view alertRuleView, hits map[string]datasource.Sample, failedIPs map[string]bool) {
	// hits 的 key 即事件指纹：普通规则用 fingerprintByID，组合规则用 groupFingerprint，
	// 两类指纹空间独立，避免互相恢复。
	open := e.loadOpenEvents(view.ID, view.GroupRuleID > 0)
	now := time.Now()

	for fp, sample := range hits {
		event, exists := open[fp]
		if !exists {
			event = e.newEvent(view, sample, fp, now)
			if err := models.DB.Create(event).Error; err != nil {
				log.Printf("创建告警事件失败 rule=%d: %v", view.ID, err)
				continue
			}
			if view.ForSec <= 0 {
				e.fire(ctx, view, event, now)
			}
			continue
		}
		e.refresh(ctx, view, event, sample, now)
		switch event.Status {
		case models.AlertStatusPending:
			if view.ForSec <= 0 || elapsed(event.PendingSince, now) >= time.Duration(view.ForSec)*time.Second {
				e.fire(ctx, view, event, now)
			}
		case models.AlertStatusFiring:
			e.renotify(ctx, view, event, now)
		}
	}

	for fp, event := range open {
		if _, ok := hits[fp]; ok {
			continue
		}
		// 查询失败的主机结果未知，不能因为本次没数据就误判为恢复
		if failedIPs[event.InstanceIp] {
			continue
		}
		e.resolve(ctx, view, event, now)
	}
}

// groupFingerprint 组合规则事件指纹：加前缀与单规则隔离。
func groupFingerprint(groupRuleID int, labels map[string]string) string {
	return fingerprintWithPrefix("g", groupRuleID, labels)
}

func fingerprintByID(ruleID int, labels map[string]string) string {
	return fingerprintWithPrefix("r", ruleID, labels)
}

// hit 判断样本是否触发阈值。PromQL 自身已含比较时（阈值为 0）按“有结果即命中”处理。
func hit(rule *models.OpsMonitorRule, value float64) bool {
	if rule.Threshold == 0 {
		return true
	}
	return compare(value, compareOperator(rule), rule.Threshold)
}

func compare(value float64, operator string, threshold float64) bool {
	switch operator {
	case ">":
		return value > threshold
	case ">=":
		return value >= threshold
	case "<":
		return value < threshold
	case "<=":
		return value <= threshold
	case "==":
		return value == threshold
	case "!=":
		return value != threshold
	default:
		return value > threshold
	}
}

func compareOperator(rule *models.OpsMonitorRule) string {
	operator := strings.TrimSpace(rule.Operator)
	if operator == "" {
		return ">"
	}
	return operator
}

// fingerprintWithPrefix 带类型前缀的指纹，避免普通规则与组合规则事件落在同一指纹空间。
func fingerprintWithPrefix(prefix string, ruleId int, labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var builder strings.Builder
	builder.WriteString(prefix)
	builder.WriteString(strconv.Itoa(ruleId))
	for _, key := range keys {
		builder.WriteByte(0)
		builder.WriteString(key)
		builder.WriteByte('=')
		builder.WriteString(labels[key])
	}
	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}

// loadOpenEvents 读取规则的未闭环事件；组合规则按 group_rule_id 查询，避免与普通规则串台。
func (e *EvaluatorService) loadOpenEvents(ruleId int, group bool) map[string]*models.OpsMonitorAlertEvent {
	var events []models.OpsMonitorAlertEvent
	query := models.DB.Where("status IN ?", []int8{models.AlertStatusPending, models.AlertStatusFiring})
	if group {
		query = query.Where("group_rule_id = ?", ruleId)
	} else {
		query = query.Where("rule_id = ? AND group_rule_id = ?", ruleId, 0)
	}
	if err := query.Find(&events).Error; err != nil {
		log.Printf("查询未闭环告警事件失败 rule=%d: %v", ruleId, err)
		return map[string]*models.OpsMonitorAlertEvent{}
	}
	result := map[string]*models.OpsMonitorAlertEvent{}
	for i := range events {
		result[events[i].Fingerprint] = &events[i]
	}
	return result
}

func (e *EvaluatorService) newEvent(view alertRuleView, sample datasource.Sample, fp string, now time.Time) *models.OpsMonitorAlertEvent {
	labels, _ := json.Marshal(sample.Labels)
	return &models.OpsMonitorAlertEvent{
		RuleId:       view.ID,
		GroupRuleId:  view.GroupRuleID,
		RuleName:     view.Name,
		Fingerprint:  fp,
		InstanceIp:   sample.Instance(),
		Labels:       truncate(string(labels), 500),
		Value:        sample.Value,
		Threshold:    view.Threshold,
		Severity:     view.Severity,
		Status:       models.AlertStatusPending,
		PendingSince: &now,
		Summary:      view.Summary(sample),
		Source:       view.Source,
	}
}

// refresh 命中期间持续更新最新数值与摘要
func (e *EvaluatorService) refresh(ctx context.Context, view alertRuleView, event *models.OpsMonitorAlertEvent, sample datasource.Sample, now time.Time) {
	summary := view.Summary(sample)
	event.Value = sample.Value
	event.Summary = summary
	if err := models.DB.Model(event).Updates(map[string]interface{}{
		"value":      sample.Value,
		"summary":    summary,
		"updated_at": now,
	}).Error; err != nil {
		log.Printf("更新告警事件失败 event=%d: %v", event.ID, err)
	}
}

func (e *EvaluatorService) fire(ctx context.Context, view alertRuleView, event *models.OpsMonitorAlertEvent, now time.Time) {
	event.Status = models.AlertStatusFiring
	event.FiredAt = &now
	if err := models.DB.Model(event).Updates(map[string]interface{}{
		"status":     models.AlertStatusFiring,
		"fired_at":   &now,
		"updated_at": now,
	}).Error; err != nil {
		log.Printf("告警事件转为触发失败 event=%d: %v", event.ID, err)
		return
	}
	e.notify(ctx, view, event, now, false)
}

// renotify 持续告警按冷却时间重复通知
func (e *EvaluatorService) renotify(ctx context.Context, view alertRuleView, event *models.OpsMonitorAlertEvent, now time.Time) {
	cooldown := time.Duration(view.CooldownSec) * time.Second
	if event.LastNotifyAt != nil && now.Sub(*event.LastNotifyAt) < cooldown {
		e.markSuppressed(event, now)
		return
	}
	e.notify(ctx, view, event, now, false)
}

func (e *EvaluatorService) resolve(ctx context.Context, view alertRuleView, event *models.OpsMonitorAlertEvent, now time.Time) {
	fired := event.FiredAt != nil
	event.Status = models.AlertStatusResolved
	event.ResolvedAt = &now
	if err := models.DB.Model(event).Updates(map[string]interface{}{
		"status":      models.AlertStatusResolved,
		"resolved_at": &now,
		"updated_at":  now,
	}).Error; err != nil {
		log.Printf("告警事件转为恢复失败 event=%d: %v", event.ID, err)
		return
	}
	// 未触发过的事件（pending 直接消失）不产生恢复通知
	if !fired {
		return
	}
	e.notify(ctx, view, event, now, true)
}

// notify 投递通知；静音与静默期只维护状态不发送，恢复通知绕过冷却
func (e *EvaluatorService) notify(ctx context.Context, view alertRuleView, event *models.OpsMonitorAlertEvent, now time.Time, recovered bool) {
	if reason := muteReason(&view); reason != "" {
		e.markSuppressed(event, now)
		log.Printf("告警通知被抑制 event=%d rule=%d: %s", event.ID, view.ID, reason)
		return
	}
	sent := e.notifier.Dispatch(ctx, event, view.ChannelIds, recovered)
	event.NotifyCount += sent
	event.LastNotifyAt = &now
	updates := map[string]interface{}{"notify_count": event.NotifyCount, "updated_at": now}
	// 恢复通知不必占用冷却起点
	if !recovered {
		updates["last_notify_at"] = &now
	}
	if err := models.DB.Model(event).Updates(updates).Error; err != nil {
		log.Printf("记录告警通知结果失败 event=%d: %v", event.ID, err)
	}
}

func (e *EvaluatorService) markSuppressed(event *models.OpsMonitorAlertEvent, now time.Time) {
	event.Suppressed++
	if err := models.DB.Model(event).Updates(map[string]interface{}{
		"suppressed": event.Suppressed,
		"updated_at": now,
	}).Error; err != nil {
		log.Printf("记录告警抑制失败 event=%d: %v", event.ID, err)
	}
}

// muteReason 返回通知被静音/静默的原因，空串表示可通知
func muteReason(rule *alertRuleView) string {
	if rule.Muted == "1" {
		return "规则已静音"
	}
	if rule.SilenceUntil > time.Now().Unix() {
		return "规则处于静默期"
	}
	if strings.TrimSpace(rule.ChannelIds) == "" {
		return "未配置通知渠道"
	}
	return ""
}

func buildSummary(rule *models.OpsMonitorRule, sample datasource.Sample) string {
	target := sample.Labels["instance"]
	if target == "" {
		target = "-"
	}
	if mount := sample.Labels["mountpoint"]; mount != "" {
		target = target + " " + mount
	}
	if device := sample.Labels["device"]; device != "" {
		target = target + " " + device
	}
	text := target + " 当前值 " + formatValue(sample.Value)
	if rule.Threshold != 0 {
		text += " " + compareOperator(rule) + " " + formatValue(rule.Threshold)
	}
	text = fmt.Sprintf("%s（%s）", text, rule.Name)
	return truncate(text, 500)
}

func formatValue(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}

// elapsed 事件进入待确认至今的时长，缺失时间按已满足持续时长处理
func elapsed(since *time.Time, now time.Time) time.Duration {
	if since == nil {
		return time.Duration(math.MaxInt64)
	}
	return now.Sub(*since)
}

// recordRuleError 规则表达式错误只在首次或变化时打印，避免每轮刷屏
func (e *EvaluatorService) recordRuleError(ruleId int, msg string) {
	e.ruleErrMu.Lock()
	defer e.ruleErrMu.Unlock()
	previous, exists := e.ruleErr[ruleId]
	if msg == "" {
		delete(e.ruleErr, ruleId)
		if exists && previous != "" {
			log.Printf("告警规则 %d 已恢复正常评估", ruleId)
		}
		return
	}
	if exists && previous == msg {
		return
	}
	e.ruleErr[ruleId] = msg
	log.Printf("告警规则评估失败 rule=%d: %s", ruleId, msg)
}

// logReady 数据源可用性变化时打印一条日志
func (e *EvaluatorService) logReady(ready bool, ruleCount int) {
	e.readyMu.Lock()
	defer e.readyMu.Unlock()
	if e.ready == ready {
		return
	}
	e.ready = ready
	if ready {
		log.Printf("监控数据源已恢复，当前评估 %d 条告警规则", ruleCount)
		return
	}
	log.Println("监控数据源不可用，跳过本轮告警评估（不会把中断当作恢复）")
}
