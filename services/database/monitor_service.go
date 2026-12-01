package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zhany/ops-go/models"
)

// DbMonitorService 数据库监控采集与查询服务
type DbMonitorService struct {
	lastQps map[int]qpsSample
	mu      sync.Mutex
}

type qpsSample struct {
	Value float64
	At    time.Time
}

// NewDbMonitorService 创建监控服务
func NewDbMonitorService() *DbMonitorService {
	return &DbMonitorService{lastQps: map[int]qpsSample{}}
}

// Start 后台定时采集
func (s *DbMonitorService) Start() {
	interval := time.Duration(monitorIntervalSec()) * time.Second
	log.Printf("数据库监控采集服务已启动，间隔 %v", interval)
	time.Sleep(5 * time.Second)
	s.collectOnce()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		s.collectOnce()
	}
}

func (s *DbMonitorService) collectOnce() {
	var instances []models.OpsDbInstance
	if err := models.DB.Where("del_flag = ? AND enabled = ?", "0", "1").Find(&instances).Error; err != nil {
		log.Println("数据库监控：查询实例失败", err)
		return
	}
	for i := range instances {
		metric := s.collectInstance(&instances[i])
		if err := models.DB.Create(metric).Error; err != nil {
			log.Printf("数据库监控：保存指标失败 instance=%d: %v", instances[i].ID, err)
		}
	}
}

// collectInstance 采集单个实例的指标，任何失败都以 status=error 落库，不中断其他实例
func (s *DbMonitorService) collectInstance(inst *models.OpsDbInstance) *models.OpsDbMetric {
	metric := &models.OpsDbMetric{
		InstanceId: inst.ID, Role: "standalone", Status: "ok", ReplDelaySec: -1,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	switch inst.Type {
	case models.DbTypeMySQL:
		err = s.collectMySQL(ctx, inst, metric)
	case models.DbTypePostgres:
		err = s.collectPostgres(ctx, inst, metric)
	case models.DbTypeRedis:
		err = s.collectRedis(ctx, inst, metric)
	default:
		err = fmt.Errorf("不支持的类型 %s", inst.Type)
	}
	if err != nil {
		metric.Status = "error"
		metric.ErrorMessage = truncateDBText(err.Error(), 500)
	}
	s.computeQps(inst.ID, metric)
	return metric
}

// computeQps 用累计查询数差值计算 QPS；首次采样 QPS 为 0。
// lastQps 始终保存原始累计值，下一轮才能继续做差。
func (s *DbMonitorService) computeQps(instanceId int, metric *models.OpsDbMetric) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	cumulative := metric.Qps
	prev, ok := s.lastQps[instanceId]
	if ok && metric.Status == "ok" && cumulative >= prev.Value {
		seconds := now.Sub(prev.At).Seconds()
		if seconds > 0 {
			metric.Qps = (cumulative - prev.Value) / seconds
		} else {
			metric.Qps = 0
		}
	} else {
		metric.Qps = 0
	}
	s.lastQps[instanceId] = qpsSample{Value: cumulative, At: now}
}

func (s *DbMonitorService) collectMySQL(ctx context.Context, inst *models.OpsDbInstance, metric *models.OpsDbMetric) error {
	driver, dsn, err := BuildDSN(inst)
	if err != nil {
		return err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	rows, err := db.QueryContext(ctx, "SHOW GLOBAL STATUS")
	if err != nil {
		return err
	}
	status := map[string]float64{}
	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err != nil {
			rows.Close()
			return err
		}
		if num, err := strconv.ParseFloat(value, 64); err == nil {
			status[name] = num
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	metric.Connections = status["Threads_connected"]
	metric.Qps = status["Questions"]
	metric.SlowQueries = status["Slow_queries"]

	// 主从延迟：SHOW SLAVE STATUS（MySQL 5.x）或 SHOW REPLICA STATUS（8.x）
	for _, query := range []string{"SHOW SLAVE STATUS", "SHOW REPLICA STATUS"} {
		replRows, err := db.QueryContext(ctx, query)
		if err != nil {
			continue
		}
		cols, _ := replRows.Columns()
		values := make([]interface{}, len(cols))
		holders := make([]interface{}, len(cols))
		for i := range values {
			holders[i] = &values[i]
		}
		if replRows.Next() {
			if err := replRows.Scan(holders...); err == nil {
				metric.Role = "slave"
				for i, col := range cols {
					if strings.EqualFold(col, "Seconds_Behind_Master") || strings.EqualFold(col, "Seconds_Behind_Source") {
						if v := fmt.Sprintf("%v", values[i]); v != "" && v != "<nil>" {
							if delay, err := strconv.ParseFloat(v, 64); err == nil {
								metric.ReplDelaySec = delay
							}
						}
					}
				}
			}
		}
		replRows.Close()
		break
	}
	return nil
}

func (s *DbMonitorService) collectPostgres(ctx context.Context, inst *models.OpsDbInstance, metric *models.OpsDbMetric) error {
	driver, dsn, err := BuildDSN(inst)
	if err != nil {
		return err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	var connections float64
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM pg_stat_activity").Scan(&connections); err != nil {
		return err
	}
	metric.Connections = connections
	// 累计事务数作为 QPS 分子
	var commits float64
	if err := db.QueryRowContext(ctx, "SELECT coalesce(sum(xact_commit),0) FROM pg_stat_database").Scan(&commits); err != nil {
		return err
	}
	metric.Qps = commits
	// 慢查询：pg_stat_statements 扩展可用时取 mean_exec_time 最大值
	var slow float64
	if err := db.QueryRowContext(ctx, "SELECT coalesce(max(mean_exec_time),0) FROM pg_stat_statements").Scan(&slow); err == nil {
		metric.SlowQueries = slow
	}
	// 主从角色
	var recovery string
	if err := db.QueryRowContext(ctx, "SELECT pg_is_in_recovery()").Scan(&recovery); err == nil {
		if strings.EqualFold(strings.TrimSpace(recovery), "true") || recovery == "t" {
			metric.Role = "slave"
		}
	}
	return nil
}

func (s *DbMonitorService) collectRedis(ctx context.Context, inst *models.OpsDbInstance, metric *models.OpsDbMetric) error {
	password, err := inst.GetPlainPassword()
	if err != nil {
		return err
	}
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", inst.Host, defaultPort(inst.Port, models.DbTypeRedis)), Password: password,
	})
	defer client.Close()
	info, err := client.Info(ctx).Result()
	if err != nil {
		return err
	}
	section := ""
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			section = strings.TrimPrefix(line, "# ")
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		value := strings.TrimSpace(parts[1])
		switch {
		case section == "clients" && parts[0] == "connected_clients":
			metric.Connections, _ = strconv.ParseFloat(value, 64)
		case section == "stats" && parts[0] == "total_commands_processed":
			metric.Qps, _ = strconv.ParseFloat(value, 64)
		case section == "replication" && parts[0] == "role":
			metric.Role = value
		case section == "replication" && strings.HasPrefix(parts[0], "master_repl_offset"):
			// 仅记录角色，延迟需要 INFO replication 的 slave 侧字段，简化为 0
			metric.ReplDelaySec = 0
		}
	}
	return nil
}

// MetricFilter 指标历史查询条件
type MetricFilter struct {
	InstanceId int
	StartAt    time.Time
	EndAt      time.Time
	Limit      int
}

// Current 查询每个实例最新一条指标
func (s *DbMonitorService) Current(instanceId int) ([]models.OpsDbMetric, error) {
	var metrics []models.OpsDbMetric
	query := models.DB.Where("del_flag = ?", "0")
	if instanceId > 0 {
		query = query.Where("instance_id = ?", instanceId)
	}
	if err := query.Order("id desc").Limit(500).Find(&metrics).Error; err != nil {
		return nil, errors.New("查询数据库监控指标失败")
	}
	// 每个实例只保留最新一条
	seen := map[int]bool{}
	result := make([]models.OpsDbMetric, 0, len(metrics))
	for i := range metrics {
		if seen[metrics[i].InstanceId] {
			continue
		}
		seen[metrics[i].InstanceId] = true
		result = append(result, metrics[i])
	}
	return result, nil
}

// History 查询指定实例的指标历史（趋势）
func (s *DbMonitorService) History(filter MetricFilter) ([]models.OpsDbMetric, error) {
	if filter.InstanceId <= 0 {
		return nil, errors.New("请选择数据库实例")
	}
	limit := filter.Limit
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	var metrics []models.OpsDbMetric
	query := models.DB.Where("del_flag = ? AND instance_id = ?", "0", filter.InstanceId)
	if !filter.StartAt.IsZero() {
		query = query.Where("created_at >= ?", filter.StartAt)
	}
	if !filter.EndAt.IsZero() {
		query = query.Where("created_at <= ?", filter.EndAt)
	}
	if err := query.Order("id asc").Limit(limit).Find(&metrics).Error; err != nil {
		return nil, errors.New("查询数据库监控历史失败")
	}
	return metrics, nil
}

func monitorIntervalSec() int {
	if val := strings.TrimSpace(os.Getenv("DB_MONITOR_INTERVAL")); val != "" {
		if n, err := strconv.Atoi(val); err == nil && n >= 10 {
			return n
		}
	}
	return 60
}
