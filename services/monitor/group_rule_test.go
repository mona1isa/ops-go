package monitor

import (
	"testing"

	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/services/monitor/datasource"
)

func sample(ip string, value float64) datasource.Sample {
	return datasource.Sample{Labels: map[string]string{"instance": ip}, Value: value}
}

func TestAggregateGroupHitsAND(t *testing.T) {
	hitIPs := []map[string]datasource.Sample{
		{"10.0.0.1": sample("10.0.0.1", 91), "10.0.0.2": sample("10.0.0.2", 20)},
		{"10.0.0.1": sample("10.0.0.1", 85), "10.0.0.3": sample("10.0.0.3", 96)},
	}
	got := aggregateGroupHits(hitIPs, models.GroupLogicAND, nil)
	if len(got) != 1 || got[0].IP != "10.0.0.1" {
		t.Fatalf("AND 应只在 10.0.0.1 命中，实际 %+v", got)
	}
}

func TestAggregateGroupHitsOR(t *testing.T) {
	hitIPs := []map[string]datasource.Sample{
		{"10.0.0.1": sample("10.0.0.1", 91)},
		{"10.0.0.2": sample("10.0.0.2", 85)},
	}
	got := aggregateGroupHits(hitIPs, models.GroupLogicOR, nil)
	if len(got) != 2 {
		t.Fatalf("OR 应在两台主机命中，实际 %+v", got)
	}
	if got[0].IP != "10.0.0.1" || got[1].IP != "10.0.0.2" {
		t.Fatalf("OR 结果应按 IP 排序，实际 %+v", got)
	}
}

func TestAggregateGroupHitsSkipsFailedHosts(t *testing.T) {
	hitIPs := []map[string]datasource.Sample{
		{"10.0.0.1": sample("10.0.0.1", 91), "10.0.0.2": sample("10.0.0.2", 95)},
		{"10.0.0.1": sample("10.0.0.1", 85), "10.0.0.2": sample("10.0.0.2", 88)},
	}
	got := aggregateGroupHits(hitIPs, models.GroupLogicAND, map[string]bool{"10.0.0.2": true})
	if len(got) != 1 || got[0].IP != "10.0.0.1" {
		t.Fatalf("查询失败的 10.0.0.2 应被整体跳过，实际 %+v", got)
	}
}

func TestAggregateGroupHitsFailedHostNeverRecovers(t *testing.T) {
	// 失败主机即便只在一个子规则里出现，也不能被 OR 命中
	hitIPs := []map[string]datasource.Sample{
		{"10.0.0.9": sample("10.0.0.9", 99)},
		{},
	}
	got := aggregateGroupHits(hitIPs, models.GroupLogicOR, map[string]bool{"10.0.0.9": true})
	if len(got) != 0 {
		t.Fatalf("失败主机不应出现在聚合结果中，实际 %+v", got)
	}
}

func TestParseRuleIds(t *testing.T) {
	ids, err := parseRuleIds("3, 1, 2,1")
	if err != nil {
		t.Fatalf("合法列表不应报错: %v", err)
	}
	if len(ids) != 3 || ids[0] != 3 || ids[1] != 1 || ids[2] != 2 {
		t.Fatalf("应去重且保序，实际 %+v", ids)
	}
	if _, err := parseRuleIds("1"); err == nil {
		t.Fatal("少于 2 条子规则应报错")
	}
	if _, err := parseRuleIds("1,abc"); err == nil {
		t.Fatal("包含非法值应报错")
	}
}

func TestValidateGroupRule(t *testing.T) {
	rule := &models.OpsMonitorGroupRule{
		Name:        "  组合规则  ",
		Logic:       "and",
		RuleIds:     "2,1,1",
		CooldownSec: 300,
		Enabled:     "1",
	}
	if err := validateGroupRule(rule); err != nil {
		t.Fatalf("合法组合规则不应报错: %v", err)
	}
	if rule.Name != "组合规则" || rule.Logic != models.GroupLogicAND || rule.RuleIds != "2,1" {
		t.Fatalf("字段未正确规范化: %+v", rule)
	}
	if rule.Severity != models.SeverityWarning {
		t.Fatalf("非法级别应回退为警告，实际 %d", rule.Severity)
	}

	bad := &models.OpsMonitorGroupRule{Name: "X", Logic: "XOR", RuleIds: "1,2"}
	if err := validateGroupRule(bad); err == nil {
		t.Fatal("非法逻辑应报错")
	}
}

func TestGroupFingerprintIsolatedFromRule(t *testing.T) {
	labels := map[string]string{"instance": "10.0.0.1"}
	groupFP := groupFingerprint(1, labels)
	ruleFP := fingerprintByID(1, labels)
	if groupFP == ruleFP {
		t.Fatal("组合规则与普通规则的事件指纹必须隔离")
	}
	if groupFingerprint(1, labels) != groupFingerprint(1, labels) {
		t.Fatal("相同输入的指纹必须稳定")
	}
	if groupFingerprint(1, labels) == groupFingerprint(2, labels) {
		t.Fatal("不同规则ID的指纹必须不同")
	}
}
