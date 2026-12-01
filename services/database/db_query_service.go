package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zhany/ops-go/models"
	"gorm.io/gorm"
)

// QueryResult SQL 执行结果
type QueryResult struct {
	Columns []string          `json:"columns"`
	Rows    []map[string]any  `json:"rows"`
	DurMs   int64             `json:"durMs"`
	Message string            `json:"message"`
}

// QueryRecordFilter 查询历史筛选条件
type QueryRecordFilter struct {
	InstanceId int
	Success    string
	Keyword    string
}

// DbQueryService 数据库查询服务
type DbQueryService struct{}

// Execute 执行查询/命令，写审计日志，返回结果。
// canWrite 由 Controller 结合用户权限判定后传入，本服务只做执行与审计。
func (s *DbQueryService) Execute(ctx context.Context, inst *models.OpsDbInstance, rawSQL string, allowWrite, canWrite bool, operator string) (*QueryResult, error) {
	start := time.Now()
	result := &QueryResult{Columns: []string{}, Rows: []map[string]any{}}
	var execErr error

	effectiveWrite := allowWrite && canWrite
	switch inst.Type {
	case models.DbTypeMySQL, models.DbTypePostgres:
		var finalSQL string
		finalSQL, execErr = GuardSQL(rawSQL, effectiveWrite)
		if execErr == nil {
			result, execErr = executeSQL(ctx, inst, finalSQL)
		}
	case models.DbTypeRedis:
		var args []interface{}
		args, execErr = GuardRedisCommand(rawSQL, effectiveWrite)
		if execErr == nil {
			result, execErr = executeRedis(ctx, inst, args)
		}
	default:
		execErr = errors.New("不支持的数据库类型: " + inst.Type)
	}

	if execErr != nil {
		result.Message = execErr.Error()
	}
	result.DurMs = time.Since(start).Milliseconds()
	s.writeLog(inst, rawSQL, result, execErr == nil, effectiveWrite, operator, execErr)
	if execErr != nil {
		return nil, execErr
	}
	return result, nil
}

func executeSQL(ctx context.Context, inst *models.OpsDbInstance, finalSQL string) (*QueryResult, error) {
	driver, dsn, err := BuildDSN(inst)
	if err != nil {
		return nil, err
	}
	queryCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("打开连接失败: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	rows, err := db.QueryContext(queryCtx, finalSQL)
	if err != nil {
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("读取列信息失败: %w", err)
	}
	result := &QueryResult{Columns: columns, Rows: make([]map[string]any, 0)}
	for rows.Next() {
		if len(result.Rows) >= maxResultRows {
			break
		}
		values := make([]interface{}, len(columns))
		holders := make([]interface{}, len(columns))
		for i := range values {
			holders[i] = &values[i]
		}
		if err := rows.Scan(holders...); err != nil {
			return nil, fmt.Errorf("读取结果失败: %w", err)
		}
		record := make(map[string]any, len(columns))
		for i, column := range columns {
			record[column] = normalizeCell(values[i])
		}
		result.Rows = append(result.Rows, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历结果失败: %w", err)
	}
	result.Message = fmt.Sprintf("返回 %d 行", len(result.Rows))
	return result, nil
}

func normalizeCell(value interface{}) interface{} {
	switch v := value.(type) {
	case []byte:
		return truncateText(string(v), maxCellCharacters)
	case string:
		return truncateText(v, maxCellCharacters)
	default:
		return v
	}
}

func truncateText(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "…"
}

func executeRedis(ctx context.Context, inst *models.OpsDbInstance, args []interface{}) (*QueryResult, error) {
	password, err := inst.GetPlainPassword()
	if err != nil {
		return nil, err
	}
	queryCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", inst.Host, defaultPort(inst.Port, models.DbTypeRedis)),
		Password: password, DialTimeout: 3 * time.Second, ReadTimeout: 15 * time.Second,
	})
	defer client.Close()

	raw, err := client.Do(queryCtx, args...).Result()
	if err != nil {
		return nil, fmt.Errorf("Redis 执行失败: %w", err)
	}
	text := fmt.Sprintf("%v", raw)
	// SCAN 返回 []interface{}，JSON 序列化便于前端展示
	if _, ok := raw.([]interface{}); ok {
		if encoded, encErr := json.Marshal(raw); encErr == nil {
			text = string(encoded)
		}
	}
	return &QueryResult{
		Columns: []string{"result"},
		Rows:    []map[string]any{{"result": truncateText(text, maxCellCharacters)}},
		Message: "执行成功",
	}, nil
}

func defaultPort(port int, dbType string) int {
	if port > 0 {
		return port
	}
	switch dbType {
	case models.DbTypeMySQL:
		return 3306
	case models.DbTypePostgres:
		return 5432
	case models.DbTypeRedis:
		return 6379
	default:
		return 0
	}
}

// writeLog 记录每次执行（含被安全护栏拒绝的尝试）；日志失败不影响主流程
func (s *DbQueryService) writeLog(inst *models.OpsDbInstance, rawSQL string, result *QueryResult, success, allowWrite bool, operator string, execErr error) {
	successFlag := "0"
	errorMsg := ""
	if success {
		successFlag = "1"
	} else if execErr != nil {
		errorMsg = truncateText(execErr.Error(), 500)
	}
	if result != nil && !success && result.Message != "" {
		errorMsg = truncateText(result.Message, 500)
	}
	writeFlag := "0"
	if allowWrite {
		writeFlag = "1"
	}
	logRow := &models.OpsDbQueryLog{
		InstanceId:   inst.ID,
		InstanceName: inst.Name,
		DbType:       inst.Type,
		SqlText:      truncateText(strings.TrimSpace(rawSQL), 4000),
		RowsCount:    len(result.Rows),
		DurationMs:   result.DurMs,
		Success:      successFlag,
		ErrorMessage: errorMsg,
		Operator:     operator,
		AllowWrite:   writeFlag,
	}
	if err := models.DB.Create(logRow).Error; err != nil {
		log.Printf("写入数据库查询审计日志失败 instance=%d: %v", inst.ID, err)
	}
}

// PageLog 分页查询执行历史
func (s *DbQueryService) PageLog(pageNum, pageSize int, filter QueryRecordFilter) (models.PageResult[models.OpsDbQueryLog], error) {
	result, err := models.Paginate[models.OpsDbQueryLog](models.DB, pageNum, pageSize, func(db *gorm.DB) *gorm.DB {
		db = db.Where("del_flag = ?", "0")
		if filter.InstanceId > 0 {
			db = db.Where("instance_id = ?", filter.InstanceId)
		}
		if filter.Success == "0" || filter.Success == "1" {
			db = db.Where("success = ?", filter.Success)
		}
		if filter.Keyword != "" {
			db = db.Where("sql_text like ?", "%"+EscapeLike(filter.Keyword)+"%")
		}
		return db.Order("id desc")
	})
	if err != nil {
		log.Println("查询数据库执行历史失败：", err)
		return result, errors.New("查询数据库执行历史失败")
	}
	return result, nil
}
