package ticket

import (
	"testing"
	"time"

	api "github.com/zhany/ops-go/controllers/ticket/api"
	"github.com/zhany/ops-go/models"
)

func testActor(id int, name string, roles []int, perms ...string) *Actor {
	permMap := map[string]bool{}
	for _, p := range perms {
		permMap[p] = true
	}
	return &Actor{UserId: id, UserName: name, RoleIds: roles, Perms: permMap}
}

func testTicket(status, needExecute string) *models.OpsTicket {
	t := &models.OpsTicket{
		TypeId:           1,
		TypeName:         "权限申请",
		Title:            "测试工单",
		Priority:         TicketPriorityNormal,
		Status:           status,
		ApplicantId:      7,
		ApplicantName:    "zhangsan",
		Round:            1,
		CurrentNodeId:    33,
		CurrentNodeSeq:   1,
		SlaHours:         24,
		NeedExecute:      needExecute,
		AllowSelfApprove: "0",
	}
	t.ID = 12
	t.DelFlag = "0"
	return t
}

func testActiveNode(approverType, approverIds string) *models.OpsTicketApprovalNode {
	n := &models.OpsTicketApprovalNode{
		TicketId:     12,
		Round:        1,
		Seq:          1,
		Name:         "管理员审批",
		ApproveMode:  ApproveModeAny,
		ApproverType: approverType,
		ApproverIds:  approverIds,
		Status:       NodeStatusActive,
	}
	n.ID = 33
	n.DelFlag = "0"
	return n
}

func expectActions(names ...string) api.TicketActions {
	a := api.TicketActions{}
	for _, name := range names {
		switch name {
		case "edit":
			a.CanEdit = true
		case "delete":
			a.CanDelete = true
		case "submit":
			a.CanSubmit = true
		case "withdraw":
			a.CanWithdraw = true
		case "cancel":
			a.CanCancel = true
		case "approve":
			a.CanApprove = true
		case "reject":
			a.CanReject = true
		case "startExecute":
			a.CanStartExecute = true
		case "complete":
			a.CanComplete = true
		case "close":
			a.CanClose = true
		case "comment":
			a.CanComment = true
		case "deleteComment":
			a.CanDeleteComment = true
		}
	}
	return a
}

func TestComputeActionsMatrix(t *testing.T) {
	applicant := testActor(7, "zhangsan", []int{3}, PermTicketExecute, PermTicketComplete)
	approver := testActor(8, "lisi", []int{2}, PermTicketExecute, PermTicketComplete)
	admin := &Actor{UserId: 1, UserName: "admin", IsSuperAdmin: true, IsTicketAdmin: true, Perms: map[string]bool{}}
	unrelated := testActor(9, "wangwu", []int{4}, PermTicketExecute, PermTicketComplete)
	node := testActiveNode(ApproverTypeRole, ",2,") // 角色 2 审批

	type actorCase struct {
		name  string
		actor *Actor
	}
	actors := []actorCase{
		{"applicant", applicant},
		{"approver", approver},
		{"admin", admin},
		{"unrelated", unrelated},
	}

	// 每个场景：状态 + need_execute + 各角色期望动作（所有场景 canView=true）
	type scenario struct {
		status      string
		needExecute string
		want        map[string][]string
	}
	scenarios := []scenario{
		{TicketStatusDraft, "1", map[string][]string{
			"applicant": {"edit", "delete", "submit", "comment"},
			"approver":  {"comment"},
			"admin":     {"delete", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusPending, "1", map[string][]string{
			"applicant": {"withdraw", "cancel", "comment"},
			"approver":  {"approve", "reject", "comment"},
			"admin":     {"cancel", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusApproving, "1", map[string][]string{
			"applicant": {"withdraw", "cancel", "comment"},
			"approver":  {"approve", "reject", "comment"},
			"admin":     {"cancel", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusApproved, "1", map[string][]string{
			"applicant": {"startExecute", "cancel", "comment"},
			"approver":  {"comment"},
			"admin":     {"startExecute", "cancel", "close", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusApproved, "0", map[string][]string{
			"applicant": {"complete", "cancel", "close", "comment"},
			"approver":  {"comment"},
			"admin":     {"complete", "cancel", "close", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusRejected, "1", map[string][]string{
			"applicant": {"close", "comment"},
			"approver":  {"comment"},
			"admin":     {"close", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusExecuting, "1", map[string][]string{
			"applicant": {"complete", "comment"},
			"approver":  {"comment"},
			"admin":     {"complete", "cancel", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusCompleted, "1", map[string][]string{
			"applicant": {"close", "comment"},
			"approver":  {"comment"},
			"admin":     {"close", "comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusClosed, "1", map[string][]string{
			"applicant": {"comment"},
			"approver":  {"comment"},
			"admin":     {"comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
		{TicketStatusCancelled, "1", map[string][]string{
			"applicant": {"comment"},
			"approver":  {"comment"},
			"admin":     {"comment", "deleteComment"},
			"unrelated": {"comment"},
		}},
	}

	for _, sc := range scenarios {
		ticket := testTicket(sc.status, sc.needExecute)
		for _, ac := range actors {
			got := ComputeActions(ac.actor, ticket, node, true)
			want := expectActions(sc.want[ac.name]...)
			if got != want {
				t.Errorf("状态=%s need_execute=%s 角色=%s 动作不符\n got=%+v\nwant=%+v", sc.status, sc.needExecute, ac.name, got, want)
			}
		}
	}
}

func TestComputeActionsExecutePermission(t *testing.T) {
	// 开始执行只认 ticket:execute；完成只认 ticket:complete（与接口/按钮权限点一致）
	approved := testTicket(TicketStatusApproved, "1")
	applicantNoPerm := testActor(7, "zhangsan", []int{3})
	if CanStartExecute(applicantNoPerm, approved) {
		t.Error("无 ticket:execute 权限不应允许开始执行")
	}
	applicantExecute := testActor(7, "zhangsan", []int{3}, PermTicketExecute)
	if !CanStartExecute(applicantExecute, approved) {
		t.Error("具备 ticket:execute 权限的申请人应允许开始执行")
	}
	applicantComplete := testActor(7, "zhangsan", []int{3}, PermTicketComplete)
	if CanStartExecute(applicantComplete, approved) {
		t.Error("仅具备 ticket:complete 权限不应允许开始执行")
	}

	executing := testTicket(TicketStatusExecuting, "1")
	if CanComplete(applicantNoPerm, executing) {
		t.Error("无 ticket:complete 权限不应允许完成")
	}
	if CanComplete(applicantExecute, executing) {
		t.Error("完成动作只认 ticket:complete，仅具备 ticket:execute 不应允许完成")
	}
	if !CanComplete(applicantComplete, executing) {
		t.Error("具备 ticket:complete 权限的申请人应允许完成执行中的工单")
	}
	// need_execute='0' 时 approved 直接完成，同样要求 ticket:complete
	approvedNoExec := testTicket(TicketStatusApproved, "0")
	if CanComplete(applicantExecute, approvedNoExec) {
		t.Error("无需执行工单的完成动作也不应接受 ticket:execute")
	}
	if !CanComplete(applicantComplete, approvedNoExec) {
		t.Error("具备 ticket:complete 权限应允许完成无需执行的已通过工单")
	}

	// 超管默认拥有全部权限点
	admin := &Actor{UserId: 1, UserName: "admin", IsSuperAdmin: true, IsTicketAdmin: true}
	if !CanStartExecute(admin, approved) {
		t.Error("超管应允许开始执行")
	}
	if !CanComplete(admin, executing) {
		t.Error("超管应允许完成")
	}
}

func TestCanonicalIDsAndContainsID(t *testing.T) {
	if got := CanonicalIDs(nil); got != "" {
		t.Errorf("空输入应返回空串，实际 %q", got)
	}
	if got := CanonicalIDs([]int{0, -1}); got != "" {
		t.Errorf("仅非法 ID 应返回空串，实际 %q", got)
	}
	if got := CanonicalIDs([]int{5, 1, 5, 0, -3, 9}); got != ",1,5,9," {
		t.Errorf("规范化结果=%q，期望 ,1,5,9,", got)
	}
	ids := ParseIDs(",1,5,9,")
	if len(ids) != 3 || ids[0] != 1 || ids[1] != 5 || ids[2] != 9 {
		t.Errorf("解析结果=%v", ids)
	}
	if got := ParseIDs(""); len(got) != 0 {
		t.Errorf("空串解析应返回空数组，实际 %v", got)
	}

	canonical := ",1,15,"
	cases := []struct {
		id   int
		want bool
	}{
		{1, true}, {15, true}, {5, false}, {11, false}, {0, false}, {-1, false},
	}
	for _, c := range cases {
		if got := ContainsID(canonical, c.id); got != c.want {
			t.Errorf("ContainsID(%q,%d)=%v，期望 %v", canonical, c.id, got, c.want)
		}
	}
}

func TestActorMatchesNodeAndSelfApprove(t *testing.T) {
	applicant := testActor(7, "zhangsan", []int{3})
	approver := testActor(8, "lisi", []int{2})
	multiRole := testActor(9, "wangwu", []int{2, 4})
	noRole := testActor(10, "zhaoliu", nil)

	if !ActorMatchesApprover(approver, ApproverTypeRole, ",2,") {
		t.Error("启用角色 2 应匹配角色审批节点")
	}
	if ActorMatchesApprover(approver, ApproverTypeRole, ",3,") {
		t.Error("角色不匹配时不应通过")
	}
	if !ActorMatchesApprover(multiRole, ApproverTypeRole, ",4,") {
		t.Error("多角色任一匹配即通过")
	}
	if ActorMatchesApprover(noRole, ApproverTypeRole, ",2,") {
		t.Error("无角色不应匹配角色节点")
	}
	if !ActorMatchesApprover(approver, ApproverTypeUser, ",8,9,") {
		t.Error("用户 ID 匹配应通过")
	}
	if ActorMatchesApprover(approver, ApproverTypeUser, ",88,98,") {
		t.Error("用户 ID 部分数字相同不应匹配（8 不匹配 88/98）")
	}

	// 自审限制：申请人非管理员且 allow_self_approve='0' 不匹配
	if ActorMatchesNode(applicant, ApproverTypeUser, ",7,", 7, "0") {
		t.Error("不允许自审时申请人不应匹配自己的节点")
	}
	if !ActorMatchesNode(applicant, ApproverTypeUser, ",7,", 7, "1") {
		t.Error("允许自审时应匹配")
	}
	// 工单管理员可自审
	adminApplicant := &Actor{UserId: 7, UserName: "zhangsan", IsTicketAdmin: true}
	if !ActorMatchesNode(adminApplicant, ApproverTypeUser, ",7,", 7, "0") {
		t.Error("工单管理员作为申请人应允许自审")
	}
	// 非申请人不受自审限制
	if !ActorMatchesNode(approver, ApproverTypeUser, ",8,", 7, "0") {
		t.Error("非申请人应正常匹配")
	}
}

func TestCanApproveSelfApproveMatrix(t *testing.T) {
	nodeSelf := testActiveNode(ApproverTypeUser, ",7,")
	applicant := testActor(7, "zhangsan", []int{3})
	ticket := testTicket(TicketStatusPending, "1")
	ticket.AllowSelfApprove = "0"
	if CanApprove(applicant, ticket, nodeSelf) {
		t.Error("allow_self_approve=0 时申请人本人不应可审批")
	}
	ticket.AllowSelfApprove = "1"
	if !CanApprove(applicant, ticket, nodeSelf) {
		t.Error("allow_self_approve=1 时申请人本人应可审批")
	}
	ticket.AllowSelfApprove = "0"
	adminSelf := &Actor{UserId: 7, UserName: "zhangsan", IsTicketAdmin: true}
	if !CanApprove(adminSelf, ticket, nodeSelf) {
		t.Error("工单管理员作为申请人应可自审")
	}
	// 非当前激活节点/节点 ID 不一致不可审批
	stale := testActiveNode(ApproverTypeUser, ",7,")
	stale.ID = 99
	if CanApprove(testActor(7, "zhangsan", []int{3}), ticket, stale) {
		t.Error("旧节点不应可审批")
	}
}

func TestCanViewTicket(t *testing.T) {
	ticket := testTicket(TicketStatusPending, "1")
	applicant := testActor(7, "zhangsan", []int{3})
	approver := testActor(8, "lisi", []int{2})
	unrelated := testActor(9, "wangwu", []int{4})
	admin := &Actor{UserId: 1, UserName: "admin", IsSuperAdmin: true, IsTicketAdmin: true}
	nodes := []models.OpsTicketApprovalNode{*testActiveNode(ApproverTypeRole, ",2,")}

	if !CanViewTicket(admin, ticket, nil, false) {
		t.Error("工单管理员应可查看")
	}
	if !CanViewTicket(applicant, ticket, nil, false) {
		t.Error("申请人应可查看")
	}
	if !CanViewTicket(approver, ticket, nodes, false) {
		t.Error("节点匹配审批人应可查看")
	}
	if !CanViewTicket(unrelated, ticket, nodes, true) {
		t.Error("经手人应可查看")
	}
	if CanViewTicket(unrelated, ticket, nodes, false) {
		t.Error("无关用户不应可查看")
	}
}

func TestDedupKeys(t *testing.T) {
	if got := DedupKeyNode(12, 1, 33, ActionApprove); got != "t:12:r:1:n:33:approve" {
		t.Errorf("节点幂等键=%q", got)
	}
	if got := DedupKeyTicket(12, 1, ActionSubmit); got != "t:12:r:1:submit" {
		t.Errorf("工单幂等键=%q", got)
	}
	if DedupKeyTicket(12, 1, ActionSubmit) == DedupKeyTicket(12, 2, ActionSubmit) {
		t.Error("不同轮次幂等键应不同")
	}
	if DedupKeyNode(12, 1, 33, ActionApprove) == DedupKeyNode(12, 1, 33, ActionReject) {
		t.Error("不同动作幂等键应不同")
	}
	if DedupKeyTicket(12, 1, ActionWithdraw) == DedupKeyTicket(12, 1, ActionSubmit) {
		t.Error("不同动作幂等键应不同")
	}
}

func TestOverdueHelpers(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	if !IsOverdueOpen(TicketStatusPending, &past, now) {
		t.Error("待审批且已过 due_at 应超时")
	}
	for _, status := range []string{TicketStatusPending, TicketStatusApproving, TicketStatusApproved, TicketStatusExecuting} {
		if !IsOverdueOpen(status, &past, now) {
			t.Errorf("开放状态 %s 过期应超时", status)
		}
	}
	for _, status := range []string{TicketStatusDraft, TicketStatusRejected, TicketStatusCompleted, TicketStatusClosed, TicketStatusCancelled} {
		if IsOverdueOpen(status, &past, now) {
			t.Errorf("非开放状态 %s 不应计为未终结超时", status)
		}
	}
	if IsOverdueOpen(TicketStatusPending, nil, now) {
		t.Error("无限期不应超时")
	}
	if IsOverdueOpen(TicketStatusPending, &future, now) {
		t.Error("未到期不应超时")
	}
	if !IsOverdueCompleted(&now, &past) {
		t.Error("完成时间晚于截止时间应超时完成")
	}
	if IsOverdueCompleted(&past, &future) {
		t.Error("提前完成不应算超时完成")
	}
	if IsOverdueCompleted(nil, &past) || IsOverdueCompleted(&now, nil) {
		t.Error("缺少完成时间或截止时间不算超时完成")
	}
}

func TestMergeTimelineOrderAndTruncate(t *testing.T) {
	t0 := time.Date(2026, 12, 21, 10, 0, 0, 0, time.Local)
	records := []models.OpsTicketRecord{
		{Action: ActionSubmit, FromStatus: TicketStatusDraft, ToStatus: TicketStatusPending, OperatorId: 7, OperatorName: "zhangsan"},
		{Action: ActionApprove, FromStatus: TicketStatusPending, ToStatus: TicketStatusApproved, OperatorId: 8, OperatorName: "lisi", NodeName: "管理员审批"},
	}
	records[0].CreatedAt = t0
	records[1].CreatedAt = t0.Add(2 * time.Hour)
	comments := []models.OpsTicketComment{
		{TicketId: 12, UserId: 7, UserName: "zhangsan", Content: "补充说明"},
	}
	comments[0].ID = 5
	comments[0].CreatedAt = t0.Add(time.Hour)

	items, truncated := MergeTimeline(records, comments, TimelineLimit)
	if truncated {
		t.Error("3 条时间线不应截断")
	}
	if len(items) != 3 {
		t.Fatalf("时间线条数=%d，期望 3", len(items))
	}
	if items[0].Kind != "record" || items[0].Action != ActionSubmit {
		t.Errorf("首条应为 submit 记录，实际 %+v", items[0])
	}
	if items[1].Kind != "comment" || items[1].Content != "补充说明" || items[1].Id != 5 {
		t.Errorf("第二条应为评论，实际 %+v", items[1])
	}
	if items[2].Kind != "record" || items[2].Action != ActionApprove {
		t.Errorf("第三条应为 approve 记录，实际 %+v", items[2])
	}

	// 截断：保留最新 2 条
	items2, truncated2 := MergeTimeline(records, comments, 2)
	if !truncated2 || len(items2) != 2 {
		t.Fatalf("截断结果=%d truncated=%v", len(items2), truncated2)
	}
	if items2[0].Kind != "comment" || items2[1].Action != ActionApprove {
		t.Errorf("截断应保留最新 2 条，实际 %+v", items2)
	}

	// 同一时刻记录排在评论之前
	same := []models.OpsTicketRecord{records[0]}
	same[0].CreatedAt = t0
	cs := []models.OpsTicketComment{comments[0]}
	cs[0].CreatedAt = t0
	merged, _ := MergeTimeline(same, cs, TimelineLimit)
	if merged[0].Kind != "record" || merged[1].Kind != "comment" {
		t.Errorf("同一时刻应记录在前，实际 %+v", merged)
	}
}

func TestValidationHelpers(t *testing.T) {
	validCodes := []string{"permission", "resource", "incident", "change", "ab", "a1_b2"}
	for _, code := range validCodes {
		if !ValidTypeCode(code) {
			t.Errorf("编码 %q 应合法", code)
		}
	}
	invalidCodes := []string{"", "a", "Aabc", "1abc", "abc-d", "abc def", "中文", "abcdefghijklmnopqrstuvwxyzabcdefghij"}
	for _, code := range invalidCodes {
		if ValidTypeCode(code) {
			t.Errorf("编码 %q 应不合法", code)
		}
	}
	for _, p := range []string{TicketPriorityLow, TicketPriorityNormal, TicketPriorityHigh, TicketPriorityUrgent} {
		if !IsPriority(p) {
			t.Errorf("优先级 %q 应合法", p)
		}
	}
	if IsPriority("p0") {
		t.Error("优先级 p0 不合法")
	}
	for _, e := range []string{ExecutorNone, ExecutorInstanceAuth, ExecutorTask, ExecutorSQL, ExecutorCertDeploy} {
		if !IsExecutor(e) {
			t.Errorf("执行器 %q 应合法", e)
		}
	}
	if IsExecutor("shell") {
		t.Error("执行器 shell 不合法")
	}
	if !IsApproverType(ApproverTypeUser) || !IsApproverType(ApproverTypeRole) || IsApproverType("group") {
		t.Error("审批人类型校验异常")
	}
	if !IsEnabledFlag("0") || !IsEnabledFlag("1") || IsEnabledFlag("2") || IsEnabledFlag("") {
		t.Error("标志位校验异常")
	}

	page, size := NormalizePage(0, 0)
	if page != 1 || size != 10 {
		t.Errorf("默认分页=%d,%d", page, size)
	}
	page, size = NormalizePage(-5, 500)
	if page != 1 || size != 200 {
		t.Errorf("上限分页=%d,%d", page, size)
	}

	if !isJSONObject("{}") || !isJSONObject(`{"a":1}`) {
		t.Error("合法 JSON 对象应通过")
	}
	for _, s := range []string{"", "[]", "abc", "null", `{"a":`} {
		if isJSONObject(s) {
			t.Errorf("非法 JSON 对象 %q 不应通过", s)
		}
	}
}

func TestStatusOf(t *testing.T) {
	code, msg := StatusOf(badRequest("参数错误"))
	if code != 400 || msg != "参数错误" {
		t.Errorf("badRequest 映射=%d,%s", code, msg)
	}
	code, _ = StatusOf(forbidden("无权"))
	if code != 403 {
		t.Errorf("forbidden 映射=%d", code)
	}
	code, _ = StatusOf(ErrTicketStateChanged)
	if code != 409 {
		t.Errorf("状态变化映射=%d", code)
	}
	code, _ = StatusOf(ErrDuplicateAction)
	if code != 409 {
		t.Errorf("重复动作映射=%d", code)
	}
	// 唯一键冲突（MySQL / PG 错误文本）统一映射 409
	for _, raw := range []string{
		`Error 1062 (23000): Duplicate entry 't:1:r:1:submit' for key 'uk_record_dedup'`,
		`ERROR: duplicate key value violates unique constraint "uk_record_dedup" (SQLSTATE 23505)`,
	} {
		code, msg = StatusOf(&plainError{raw})
		if code != 409 || msg != ErrDuplicateAction.Msg {
			t.Errorf("唯一键冲突映射=%d,%s (%s)", code, msg, raw)
		}
	}
	code, _ = StatusOf(&plainError{"boom"})
	if code != 500 {
		t.Errorf("未知错误映射=%d", code)
	}
}

type plainError struct{ s string }

func (e *plainError) Error() string { return e.s }

func TestToTypeRowIncludesRemark(t *testing.T) {
	ty := &models.OpsTicketType{
		Code:             "permission",
		Name:             "权限申请",
		NeedExecute:      "1",
		AllowSelfApprove: "0",
		Executor:         ExecutorNone,
		SlaHours:         24,
		FlowId:           3,
		Sort:             1,
		Enabled:          "1",
		Builtin:          "0",
	}
	ty.ID = 8
	ty.Remark = "内部备注"
	row := toTypeRow(ty, map[int]string{3: "默认一级审批"})
	if row.Remark != "内部备注" {
		t.Errorf("类型行 remark=%q，期望返回模型上的备注", row.Remark)
	}
	if row.FlowName != "默认一级审批" {
		t.Errorf("类型行 flowName=%q", row.FlowName)
	}
	if row.Id != 8 || row.Code != "permission" || row.Builtin != "0" || row.ExecConfig != "" {
		t.Errorf("类型行字段映射异常：%+v", row)
	}
}
