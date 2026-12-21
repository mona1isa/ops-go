package ticket

import (
	"math"
	"testing"
	"time"

	"github.com/zhany/ops-go/models"
)

func tptr(t time.Time) *time.Time { return &t }

func TestComputeOverviewStats(t *testing.T) {
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	now := base.Add(4 * time.Hour)

	mkTicket := func(status string, typeId int, typeName string, submitted time.Time, due *time.Time, approved, completed *time.Time) models.OpsTicket {
		return models.OpsTicket{
			Status: status, TypeId: typeId, TypeName: typeName,
			SubmittedAt: tptr(submitted), DueAt: due, ApprovedAt: approved, CompletedAt: completed,
		}
	}
	approvedAt := base.Add(2 * time.Hour)   // 审批 2h
	completedAt := base.Add(10 * time.Hour) // 处理 10h
	dueFuture := base.Add(24 * time.Hour)
	duePast := base.Add(time.Hour)

	tickets := []models.OpsTicket{
		// 类型 1：已通过且开放中，未超时
		mkTicket(TicketStatusApproved, 1, "权限申请", base, &dueFuture, &approvedAt, nil),
		// 类型 1：已完成，处理 10h，按时完成
		mkTicket(TicketStatusCompleted, 1, "权限申请", base, &dueFuture, &approvedAt, &completedAt),
		// 类型 2：已完成，超时完成（完成时间晚于截止 1h）
		mkTicket(TicketStatusCompleted, 2, "资源申请", base, tptr(base.Add(5*time.Hour)), tptr(base.Add(3*time.Hour)), tptr(base.Add(6*time.Hour))),
		// 类型 2：待审批，已超时（开放且 due 已过）
		mkTicket(TicketStatusPending, 2, "资源申请", base, &duePast, nil, nil),
		// 类型 3：已驳回，未超时
		mkTicket(TicketStatusRejected, 3, "故障处理", base, &dueFuture, nil, nil),
		// 类型 3：已取消，完成时间早于截止不算超时完成
		mkTicket(TicketStatusCancelled, 3, "故障处理", base, &dueFuture, nil, nil),
	}
	// 类型 3 已删除，由 typeNames 缺失回退到快照
	typeNames := map[int]string{1: "权限申请(新名)", 2: "资源申请"}

	got := ComputeOverviewStats(tickets, typeNames, now)
	if got.Total != 6 {
		t.Errorf("Total=%d，期望 6", got.Total)
	}
	if got.OpenCount != 2 {
		t.Errorf("OpenCount=%d，期望 2（approved + pending）", got.OpenCount)
	}
	if got.CompletedCount != 2 || got.RejectedCount != 1 || got.CancelledCount != 1 || got.ClosedCount != 0 {
		t.Errorf("状态计数异常：%+v", got)
	}
	if got.OverdueOpenCount != 1 {
		t.Errorf("OverdueOpenCount=%d，期望 1", got.OverdueOpenCount)
	}
	if got.OverdueCompletedCount != 1 {
		t.Errorf("OverdueCompletedCount=%d，期望 1", got.OverdueCompletedCount)
	}
	// avgApprove = (2h + 2h + 3h) / 3 = 2.33
	if got.AvgApproveHours != 2.33 {
		t.Errorf("AvgApproveHours=%v，期望 2.33", got.AvgApproveHours)
	}
	// avgHandle = (10h + 6h) / 2 = 8
	if got.AvgHandleHours != 8 {
		t.Errorf("AvgHandleHours=%v，期望 8", got.AvgHandleHours)
	}
	if len(got.ByStatus) != 9 {
		t.Fatalf("byStatus 应固定 9 个状态，实际 %d", len(got.ByStatus))
	}
	statusCount := map[string]int64{}
	for _, s := range got.ByStatus {
		statusCount[s.Status] = s.Count
	}
	for _, st := range AllTicketStatuses {
		if _, ok := statusCount[st]; !ok {
			t.Errorf("byStatus 缺少状态 %s", st)
		}
	}
	if statusCount[TicketStatusDraft] != 0 || statusCount[TicketStatusCompleted] != 2 || statusCount[TicketStatusApproved] != 1 {
		t.Errorf("状态计数不符：%v", statusCount)
	}

	if len(got.ByType) != 3 {
		t.Fatalf("byType 条数=%d，期望 3", len(got.ByType))
	}
	byType := map[int]int{}
	for i, ts := range got.ByType {
		byType[ts.TypeId] = i
	}
	// 三个类型数量相同（各 2 条），按 typeId 升序稳定排序
	wantOrder := []int{1, 2, 3}
	for i, wantId := range wantOrder {
		if got.ByType[i].TypeId != wantId || got.ByType[i].Count != 2 {
			t.Errorf("byType 排序异常（数量倒序、同数量 typeId 升序），实际 %+v", got.ByType)
			break
		}
	}
	t1 := got.ByType[byType[1]]
	if t1.TypeName != "权限申请(新名)" {
		t.Errorf("类型名应优先取当前类型名，实际 %q", t1.TypeName)
	}
	if t1.OverdueCount != 0 || t1.AvgApproveHours != 2 || t1.AvgHandleHours != 10 {
		t.Errorf("类型 1 统计异常：%+v", t1)
	}
	t2 := got.ByType[byType[2]]
	if t2.OverdueCount != 2 {
		t.Errorf("类型 2 超时数=%d，期望 2（1 开放超时 + 1 超时完成）", t2.OverdueCount)
	}
	// 类型 2 avgApprove = 3h/1，avgHandle = 6h/1
	if t2.AvgApproveHours != 3 || t2.AvgHandleHours != 6 {
		t.Errorf("类型 2 平均时长异常：%+v", t2)
	}
	t3 := got.ByType[byType[3]]
	if t3.TypeName != "故障处理" {
		t.Errorf("类型已删除应回退快照名，实际 %q", t3.TypeName)
	}
	if t3.AvgApproveHours != 0 || t3.AvgHandleHours != 0 {
		t.Errorf("无审批/完成工单时平均时长应为 0，实际 %+v", t3)
	}
}

func TestComputeOverviewStatsEmpty(t *testing.T) {
	got := ComputeOverviewStats(nil, nil, time.Now())
	if got.Total != 0 || len(got.ByStatus) != 9 || len(got.ByType) != 0 {
		t.Errorf("空数据统计异常：%+v", got)
	}
	if got.AvgApproveHours != 0 || got.AvgHandleHours != 0 {
		t.Errorf("空数据平均时长应为 0：%+v", got)
	}
	for _, s := range got.ByStatus {
		if s.Count != 0 {
			t.Errorf("空数据状态 %s 应补零，实际 %d", s.Status, s.Count)
		}
	}
}

func TestBuildTrendDaysAndFillTrend(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	start := time.Date(2026, 12, 30, 23, 30, 0, 0, loc)
	end := time.Date(2027, 1, 2, 0, 30, 0, 0, loc)
	days := BuildTrendDays(start.Unix(), end.Unix(), loc)
	want := []string{"2026-12-30", "2026-12-31", "2027-01-01", "2027-01-02"}
	if len(days) != len(want) {
		t.Fatalf("days=%v，期望 %v", days, want)
	}
	for i := range want {
		if days[i] != want[i] {
			t.Errorf("第 %d 天=%s，期望 %s", i, days[i], want[i])
		}
	}
	created := map[string]int64{"2026-12-31": 3, "2027-01-02": 1}
	completed := map[string]int64{"2027-01-01": 4}
	createdVals, completedVals := FillTrend(days, created, completed)
	wantCreated := []int64{0, 3, 0, 1}
	wantCompleted := []int64{0, 0, 4, 0}
	for i := range days {
		if createdVals[i] != wantCreated[i] || completedVals[i] != wantCompleted[i] {
			t.Errorf("第 %d 天补齐结果 created=%d completed=%d，期望 %d/%d",
				i, createdVals[i], completedVals[i], wantCreated[i], wantCompleted[i])
		}
	}
	// 单日窗口
	single := BuildTrendDays(start.Unix(), start.Unix(), loc)
	if len(single) != 1 || single[0] != "2026-12-30" {
		t.Errorf("单日窗口=%v", single)
	}
}

func TestValidateTrendWindowOverflowAndDayCap(t *testing.T) {
	if err := validateTrendWindow(0, 100); err == nil {
		t.Error("缺少开始时间应拒绝")
	}
	if err := validateTrendWindow(100, 0); err == nil {
		t.Error("缺少结束时间应拒绝")
	}
	if err := validateTrendWindow(200, 100); err == nil {
		t.Error("结束早于开始应拒绝")
	}
	if err := validateTrendWindow(100, 100+30*24*3600); err != nil {
		t.Errorf("30 天窗口应合法：%v", err)
	}
	if err := validateTrendWindow(100, 100+366*24*3600); err != nil {
		t.Errorf("恰好 366 天窗口应合法：%v", err)
	}
	if err := validateTrendWindow(100, 100+366*24*3600+1); err == nil {
		t.Error("超过 366 天窗口应拒绝")
	}
	// 超大差值：旧实现 time.Duration(diff)*time.Second 会溢出绕过上限，必须被整数比较拒绝
	if err := validateTrendWindow(1, math.MaxInt64); err == nil {
		t.Error("超大时间窗（MaxInt64）不应通过")
	}
	if err := validateTrendWindow(1, math.MaxInt64/2); err == nil {
		t.Error("超大时间窗（MaxInt64/2）不应通过")
	}
	// BuildTrendDays 防御性天数上限：跨 100 年的窗口也必须截断在 maxTrendDayCount 内
	days := BuildTrendDays(
		time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Unix(),
		time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC).Unix(),
		time.UTC,
	)
	if len(days) != maxTrendDayCount {
		t.Errorf("防御性上限应截断为 %d 天，实际 %d", maxTrendDayCount, len(days))
	}
}

func TestSameColumnSet(t *testing.T) {
	if !sameColumnSet([]string{"ticket_id", "created_at"}, []string{"ticket_id", "created_at"}) {
		t.Error("相同列集合应匹配")
	}
	// PostgreSQL pg_index 查询不保证列顺序，列集合一致应视为已满足，避免每次启动重建索引
	if !sameColumnSet([]string{"created_at", "ticket_id"}, []string{"ticket_id", "created_at"}) {
		t.Error("列顺序不同但列集合相同应匹配")
	}
	if sameColumnSet([]string{"ticket_id"}, []string{"ticket_id", "created_at"}) {
		t.Error("单列索引不应匹配复合索引")
	}
	if sameColumnSet([]string{"ticket_id", "created_at", "id"}, []string{"ticket_id", "created_at"}) {
		t.Error("多列索引不应匹配")
	}
	if sameColumnSet([]string{"ticket_id", "user_id"}, []string{"ticket_id", "created_at"}) {
		t.Error("列不同不应匹配")
	}
}
