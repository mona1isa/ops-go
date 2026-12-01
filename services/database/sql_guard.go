package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/zhany/ops-go/models"
	"github.com/zhany/ops-go/utils"
)

const (
	maxSQLLength      = 8000
	maxResultRows     = 1000
	maxCellCharacters = 2000
)

var (
	limitPattern     = regexp.MustCompile(`(?i)\bLIMIT\s+(\d+)\b`)
	commentPattern   = regexp.MustCompile(`(?s)/\*.*?\*/|(?m)--[^\n]*|#[^\n]*`)
	readOnlyKeywords = []string{"SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "WITH", "PRAGMA"}
	dangerousSQL     = []string{"INTO OUTFILE", "INTO DUMPFILE", "LOAD_FILE", "XP_CMDSHELL", "PG_SLEEP", "BENCHMARK("}
	// writeKeywords 在只读模式下不允许以独立单词出现在 SQL 任何位置，
	// 防止 WITH ... DELETE、SELECT ... INTO 之类的数据修改型 CTE 绕过首关键字检查。
	writeKeywords = []string{"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "TRUNCATE", "CREATE", "GRANT", "REVOKE", "MERGE"}
	wordPattern   = regexp.MustCompile(`(?i)\b([A-Z_]+)\b`)
)

// redisReadOnlyCommands 允许在无写权限下执行的只读命令
var redisReadOnlyCommands = map[string]bool{
	"PING": true, "INFO": true, "DBSIZE": true, "GET": true, "MGET": true,
	"HGET": true, "HMGET": true, "HGETALL": true, "HLEN": true,
	"LLEN": true, "LRANGE": true, "SCAN": true, "SMEMBERS": true,
	"ZRANGE": true, "ZCARD": true, "TYPE": true, "TTL": true, "PTTL": true,
	"EXISTS": true, "STRLEN": true, "HKEYS": true, "HVALS": true,
}

// redisWriteCommands 允许在写权限下执行的写命令
var redisWriteCommands = map[string]bool{
	"SET": true, "SETEX": true, "HSET": true, "LPUSH": true, "RPUSH": true,
	"SADD": true, "ZADD": true, "DEL": true, "EXPIRE": true, "RENAME": true,
}

// redisBannedCommands 无论何种权限都禁止执行的危险命令
var redisBannedCommands = map[string]bool{
	"CONFIG": true, "FLUSHALL": true, "FLUSHDB": true, "SHUTDOWN": true,
	"KEYS": true, "DEBUG": true, "CLIENT": true, "SLAVEOF": true,
	"SCRIPT": true, "EVAL": true, "EVALSHA": true, "BGSAVE": true,
}

// GuardSQL 校验并规范化 SQL：只读优先、单语句、LIMIT 钳制。
// allowWrite 仅表示请求方声明要写，真正是否放行由调用方结合权限决定。
func GuardSQL(rawSQL string, allowWrite bool) (string, error) {
	sql := strings.TrimSpace(rawSQL)
	if sql == "" {
		return "", errors.New("SQL 语句不能为空")
	}
	if len([]rune(sql)) > maxSQLLength {
		return "", fmt.Errorf("SQL 语句不能超过 %d 个字符", maxSQLLength)
	}

	// 去掉注释后再判断，防止注释里藏分号或关键字绕过
	clean := strings.TrimSpace(commentPattern.ReplaceAllString(sql, " "))
	clean = strings.TrimSuffix(strings.TrimSpace(clean), ";")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return "", errors.New("SQL 语句不能只包含注释")
	}
	if strings.Contains(clean, ";") {
		return "", errors.New("仅允许执行单条 SQL 语句")
	}

	upper := strings.ToUpper(clean)
	for _, word := range dangerousSQL {
		if strings.Contains(upper, word) {
			return "", errors.New("SQL 包含禁止使用的危险片段: " + word)
		}
	}

	first := strings.ToUpper(strings.Fields(clean)[0])
	readOnly := false
	for _, keyword := range readOnlyKeywords {
		if first == keyword {
			readOnly = true
			break
		}
	}
	if !readOnly && !allowWrite {
		return "", errors.New("默认仅允许只读查询；如需写操作请开启允许写操作并由管理员授权")
	}
	if !allowWrite {
		// 去掉字符串字面量再扫描，避免 WHERE action='DELETE' 这类正常查询被误拒
		withoutStrings := stripQuotedStrings(clean)
		for _, match := range wordPattern.FindAllStringSubmatch(withoutStrings, -1) {
			for _, keyword := range writeKeywords {
				if strings.EqualFold(match[1], keyword) {
					return "", errors.New("只读查询中包含写操作关键字: " + keyword)
				}
			}
		}
	}

	// SELECT / WITH 查询结果集钳制，避免拖库或内存溢出
	if first == "SELECT" || first == "WITH" {
		clean = capLimit(clean)
	}
	return clean, nil
}

// stripQuotedStrings 把单引号/双引号/反引号包裹的内容替换为等长空格，保留其余字符位置。
func stripQuotedStrings(input string) string {
	var builder strings.Builder
	quote := rune(0)
	for _, r := range input {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
			builder.WriteByte(' ')
		case r == '\'' || r == '"' || r == '`':
			quote = r
			builder.WriteByte(' ')
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

// capLimit 为无 LIMIT 的查询包一层上限，已有 LIMIT 则钳制到 maxResultRows。
func capLimit(sql string) string {
	matches := limitPattern.FindAllStringSubmatchIndex(sql, -1)
	if len(matches) == 0 {
		return fmt.Sprintf("SELECT * FROM (%s) AS __ops_limited LIMIT %d", sql, maxResultRows)
	}
	// 仅钳制最后一个 LIMIT（最外层），避免误改子查询内的语义
	last := matches[len(matches)-1]
	start, end := last[2], last[3]
	n, err := strconv.Atoi(sql[start:end])
	if err != nil || n > maxResultRows {
		return sql[:start] + strconv.Itoa(maxResultRows) + sql[end:]
	}
	return sql
}

// GuardRedisCommand 校验 Redis 命令，返回规范化后的参数切片。
func GuardRedisCommand(raw string, allowWrite bool) ([]interface{}, error) {
	fields := strings.Fields(strings.TrimSpace(raw))
	if len(fields) == 0 {
		return nil, errors.New("Redis 命令不能为空")
	}
	cmd := strings.ToUpper(fields[0])
	if redisBannedCommands[cmd] {
		return nil, errors.New("Redis 命令被禁止: " + cmd)
	}
	if redisReadOnlyCommands[cmd] {
		return toRedisArgs(fields), nil
	}
	if redisWriteCommands[cmd] {
		if !allowWrite {
			return nil, errors.New("默认仅允许只读命令；如需写操作请开启允许写操作并由管理员授权")
		}
		return toRedisArgs(fields), nil
	}
	return nil, errors.New("不支持的 Redis 命令: " + cmd)
}

func toRedisArgs(fields []string) []interface{} {
	args := make([]interface{}, 0, len(fields))
	for _, field := range fields[1:] {
		args = append(args, field)
	}
	return args
}

// BuildDSN 根据实例构造驱动名与连接串，密码在此处临时解密，绝不写入日志。
func BuildDSN(inst *models.OpsDbInstance) (driver, dsn string, err error) {
	password, err := inst.GetPlainPassword()
	if err != nil {
		return "", "", fmt.Errorf("解密实例密码失败: %w", err)
	}
	host := strings.TrimSpace(inst.Host)
	port := inst.Port
	switch inst.Type {
	case models.DbTypeMySQL:
		if port == 0 {
			port = 3306
		}
		user := inst.Username
		if user == "" {
			user = "root"
		}
		// mysql 驱动 DSN：user:pass@tcp(host:port)/db?params
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&timeout=5s&readTimeout=20s&writeTimeout=20s",
			user, password, host, port, inst.Database)
		return "mysql", dsn, nil
	case models.DbTypePostgres:
		if port == 0 {
			port = 5432
		}
		sslmode := "disable"
		if mode := optionValue(inst.Options, "sslmode"); mode != "" {
			sslmode = mode
		}
		// pgx 支持 key=value DSN，密码中的空格等由 pgx 自己处理
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s connect_timeout=5",
			host, port, inst.Username, password, inst.Database, sslmode)
		return "pgx", dsn, nil
	case models.DbTypeRedis:
		if port == 0 {
			port = 6379
		}
		return "redis", fmt.Sprintf("%s:%d", host, port), nil
	default:
		return "", "", errors.New("不支持的数据库类型: " + inst.Type)
	}
}

// optionValue 从 JSON-ish options 串里读取简写键值（形如 sslmode=require 或 {"sslmode":"require"}）。
func optionValue(options, key string) string {
	options = strings.TrimSpace(options)
	if options == "" {
		return ""
	}
	// 先按 JSON 字符串解析
	var decoded map[string]string
	if jsonErr := jsonUnmarshal(options, &decoded); jsonErr == nil {
		if v := strings.TrimSpace(decoded[key]); v != "" {
			return v
		}
	}
	// 再按 key=value 形式解析
	for _, pair := range strings.Split(options, ",") {
		parts := strings.SplitN(strings.TrimSpace(pair), "=", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == key {
			return strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		}
	}
	return ""
}

// jsonUnmarshal 抽出来便于复用与测试；引入 encoding/json 避免直接散落各处
func jsonUnmarshal(data string, target interface{}) error {
	return json.Unmarshal([]byte(data), target)
}

// IsCiphertext 判断字符串是否已经是加密后的密文（解密结果与原串不同）。
func IsCiphertext(value string) bool {
	if value == "" {
		return false
	}
	decrypted, err := utils.DecryptKey(value)
	if err != nil {
		return true
	}
	return decrypted != value
}

// EscapeLike 转义 LIKE 通配符，供查询历史按 SQL 片段模糊搜索时使用
func EscapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

