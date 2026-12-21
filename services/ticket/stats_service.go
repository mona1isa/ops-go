package ticket

import (
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	api "github.com/zhany/ops-go/controllers/ticket/api"
	"github.com/zhany/ops-go/models"
)

// TicketStatsService 工单统计（仅工单管理员）
type TicketStatsService struct{}

const (
	// maxTrendWindowDays 趋势统计窗口上限（天）
	maxTrendWindowDays = 366
	// maxTrendWindowSeconds 窗口上限（秒）；用整数比较避免差值转 time.Duration 溢出
	maxTrendWindowSeconds = int64(maxTrendWindowDays) * 24 * 3600
	// maxTrendDayCount BuildTrendDays 防御性最大返回天数：366 天窗口按自然日最多覆盖 367 天
	maxTrendDayCount = maxTrendWindowDays + 1
)

// validateTrendWindow 校验趋势时间窗（Unix 秒）；先做整数秒比较，避免超大差值溢出绕过 366 天上限。
func validateTrendWindow(startAt, endAt int64) error {
	if startAt <= 0 || endAt <= 0 {
		return badRequest("请提供统计时间范围")
	}
	if endAt < startAt {
		return badRequest("结束时间不能早于开始时间")
	}
	if endAt-startAt > maxTrendWindowSeconds {
		return badRequest(fmt.Sprintf("统计时间范围不能超过 %d 天", maxTrendWindowDays))
	}
	return nil
}

// Overview 统计概览：状态/类型计数用 GROUP BY 等聚合在 Go 内完成（避免方言差异）
func (s *TicketStatsService) Overview(actor *Actor, req *api.TicketStatsRequest) (*api.TicketStatsOverview, error) {
	if !actor.IsTicketAdmin {
		return nil, forbidden("仅工单管理员可查看工单统计")
	}
	var tickets []models.OpsTicket
	query := models.DB.Select("id, status, type_id, type_name, submitted_at, approved_at, completed_at, due_at").
		Where("del_flag = ?", "0")
	if req.TypeId > 0 {
		query = query.Where("type_id = ?", req.TypeId)
	}
	if req.StartAt > 0 {
		query = query.Where("submitted_at >= ?", time.Unix(req.StartAt, 0))
	}
	if req.EndAt > 0 {
		query = query.Where("submitted_at < ?", time.Unix(req.EndAt, 0).Add(time.Second))
	}
	if err := query.Find(&tickets).Error; err != nil {
		log.Println("查询工单统计失败：", err)
		return nil, errors.New("查询工单统计失败")
	}

	typeNames := map[int]string{}
	typeIds := make([]int, 0)
	seenType := map[int]bool{}
	for i := range tickets {
		id := tickets[i].TypeId
		if id > 0 && !seenType[id] {
			seenType[id] = true
			typeIds = append(typeIds, id)
		}
	}
	if len(typeIds) > 0 {
		var types []models.OpsTicketType
		if err := models.DB.Select("id, name").Where("id IN ? AND del_flag = ?", typeIds, "0").
			Find(&types).Error; err != nil {
			log.Println("查询工单类型名称失败：", err)
			return nil, errors.New("查询工单统计失败")
		}
		for i := range types {
			typeNames[types[i].ID] = types[i].Name
		}
	}
	overview := ComputeOverviewStats(tickets, typeNames, time.Now())
	return &overview, nil
}

// Trend 按天趋势：必传时间窗（≤366 天），缺失日期补 0
func (s *TicketStatsService) Trend(actor *Actor, req *api.TicketStatsRequest) (*api.TicketStatsTrend, error) {
	if !actor.IsTicketAdmin {
		return nil, forbidden("仅工单管理员可查看工单统计")
	}
	if err := validateTrendWindow(req.StartAt, req.EndAt); err != nil {
		return nil, err
	}
	days := BuildTrendDays(req.StartAt, req.EndAt, time.Local)
	start := time.Unix(req.StartAt, 0)
	end := time.Unix(req.EndAt, 0).Add(time.Second)

	createdRows, err := groupTicketsByDay("created_at", "created_at", start, end, req.TypeId, false)
	if err != nil {
		log.Println("统计新建趋势失败：", err)
		return nil, errors.New("统计工单趋势失败")
	}
	completedRows, err := groupTicketsByDay("completed_at", "completed_at", start, end, req.TypeId, true)
	if err != nil {
		log.Println("统计完成趋势失败：", err)
		return nil, errors.New("统计工单趋势失败")
	}
	createdVals, completedVals := FillTrend(days, createdRows, completedRows)
	return &api.TicketStatsTrend{
		Days:      days,
		Created:   createdVals,
		Completed: completedVals,
	}, nil
}

type dayCount struct {
	Day string `gorm:"column:day"`
	Cnt int64  `gorm:"column:cnt"`
}

// groupTicketsByDay 按天分组计数；groupColumn 与 timeColumn 相同，别名固定小写 snake_case
func groupTicketsByDay(groupColumn, timeColumn string, start, end time.Time, typeId int, requireTime bool) (map[string]int64, error) {
	out := map[string]int64{}
	dayExpr := models.DayExpr(groupColumn)
	query := models.DB.Table(models.TableOpsTicket).
		Select(dayExpr+" AS day, COUNT(*) AS cnt").
		Where("del_flag = ? AND "+timeColumn+" >= ? AND "+timeColumn+" < ?", "0", start, end)
	if requireTime {
		query = query.Where(timeColumn + " IS NOT NULL")
	}
	if typeId > 0 {
		query = query.Where("type_id = ?", typeId)
	}
	var rows []dayCount
	if err := query.Group(dayExpr).Scan(&rows).Error; err != nil {
		return out, err
	}
	for _, row := range rows {
		out[row.Day] = row.Cnt
	}
	return out, nil
}

type typeAcc struct {
	count       int64
	overdue     int64
	sumApprove  float64
	cntApprove  int
	sumHandle   float64
	cntHandle   int
	fallbackNam string
}

// ComputeOverviewStats 纯函数：根据窗口内工单计算概览与按类型分布。
// typeNames 为未删除类型 ID→当前名称；类型已删除时回退到工单 type_name 快照。
func ComputeOverviewStats(tickets []models.OpsTicket, typeNames map[int]string, now time.Time) api.TicketStatsOverview {
	out := api.TicketStatsOverview{
		ByStatus: make([]api.StatusCount, 0, len(AllTicketStatuses)),
		ByType:   make([]api.TypeStat, 0),
	}
	statusCounts := map[string]int64{}
	typeAgg := map[int]*typeAcc{}
	var sumApprove, sumHandle float64
	var cntApprove, cntHandle int

	for i := range tickets {
		t := &tickets[i]
		out.Total++
		statusCounts[t.Status]++
		switch t.Status {
		case TicketStatusPending, TicketStatusApproving, TicketStatusApproved, TicketStatusExecuting:
			out.OpenCount++
		case TicketStatusCompleted:
			out.CompletedCount++
		case TicketStatusRejected:
			out.RejectedCount++
		case TicketStatusCancelled:
			out.CancelledCount++
		case TicketStatusClosed:
			out.ClosedCount++
		}
		if IsOverdueOpen(t.Status, t.DueAt, now) {
			out.OverdueOpenCount++
		}
		if IsOverdueCompleted(t.CompletedAt, t.DueAt) {
			out.OverdueCompletedCount++
		}
		acc := typeAgg[t.TypeId]
		if acc == nil {
			acc = &typeAcc{}
			typeAgg[t.TypeId] = acc
		}
		acc.count++
		if IsOverdue(t, now) {
			acc.overdue++
		}
		if acc.fallbackNam == "" {
			acc.fallbackNam = t.TypeName
		}
		if t.SubmittedAt != nil && t.ApprovedAt != nil {
			h := t.ApprovedAt.Sub(*t.SubmittedAt).Hours()
			sumApprove += h
			cntApprove++
			acc.sumApprove += h
			acc.cntApprove++
		}
		if t.SubmittedAt != nil && t.CompletedAt != nil {
			h := t.CompletedAt.Sub(*t.SubmittedAt).Hours()
			sumHandle += h
			cntHandle++
			acc.sumHandle += h
			acc.cntHandle++
		}
	}

	out.AvgApproveHours = round2(avgFloat(sumApprove, cntApprove))
	out.AvgHandleHours = round2(avgFloat(sumHandle, cntHandle))
	for _, status := range AllTicketStatuses {
		out.ByStatus = append(out.ByStatus, api.StatusCount{Status: status, Count: statusCounts[status]})
	}

	typeIds := make([]int, 0, len(typeAgg))
	for id := range typeAgg {
		typeIds = append(typeIds, id)
	}
	sort.Slice(typeIds, func(i, j int) bool {
		ci, cj := typeAgg[typeIds[i]].count, typeAgg[typeIds[j]].count
		if ci != cj {
			return ci > cj
		}
		return typeIds[i] < typeIds[j]
	})
	for _, id := range typeIds {
		acc := typeAgg[id]
		name := typeNames[id]
		if name == "" {
			name = acc.fallbackNam
		}
		out.ByType = append(out.ByType, api.TypeStat{
			TypeId:          id,
			TypeName:        name,
			Count:           acc.count,
			OverdueCount:    acc.overdue,
			AvgApproveHours: round2(avgFloat(acc.sumApprove, acc.cntApprove)),
			AvgHandleHours:  round2(avgFloat(acc.sumHandle, acc.cntHandle)),
		})
	}
	return out
}

func avgFloat(sum float64, count int) float64 {
	if count <= 0 {
		return 0
	}
	return sum / float64(count)
}

func round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*100) / 100
}

// BuildTrendDays 按本地时区生成 [startAt, endAt] 覆盖的连续日期（YYYY-MM-DD）
func BuildTrendDays(startAt, endAt int64, loc *time.Location) []string {
	if loc == nil {
		loc = time.Local
	}
	start := time.Unix(startAt, 0).In(loc)
	end := time.Unix(endAt, 0).In(loc)
	cur := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
	last := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, loc)
	days := make([]string, 0)
	for !cur.After(last) {
		if len(days) >= maxTrendDayCount {
			break
		}
		days = append(days, cur.Format("2006-01-02"))
		cur = cur.AddDate(0, 0, 1)
	}
	return days
}

// FillTrend 按日期序列补齐计数（无数据的日期补 0）
func FillTrend(days []string, created, completed map[string]int64) ([]int64, []int64) {
	createdVals := make([]int64, len(days))
	completedVals := make([]int64, len(days))
	for i, day := range days {
		createdVals[i] = created[day]
		completedVals[i] = completed[day]
	}
	return createdVals, completedVals
}
