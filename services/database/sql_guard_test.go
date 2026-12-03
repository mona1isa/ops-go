package database

import (
	"strings"
	"testing"

	"github.com/zhany/ops-go/models"
)

func TestGuardSQLReadOnlyAllowsSelect(t *testing.T) {
	got, err := GuardSQL("  SELECT id FROM ops_instance  ", false)
	if err != nil {
		t.Fatalf("只读 SELECT 不应被拒: %v", err)
	}
	if !strings.Contains(got, "LIMIT 1000") {
		t.Fatalf("无 LIMIT 的 SELECT 应被包裹上限，实际 %q", got)
	}
}

func TestGuardSQLRejectsWriteByDefault(t *testing.T) {
	for _, sql := range []string{
		"DELETE FROM ops_instance",
		"UPDATE ops_instance SET name='x'",
		"DROP TABLE ops_instance",
		"INSERT INTO ops_instance VALUES (1)",
	} {
		if _, err := GuardSQL(sql, false); err == nil {
			t.Fatalf("默认应拒绝写语句 %q", sql)
		}
	}
}

func TestGuardSQLAllowsWriteWhenRequested(t *testing.T) {
	if _, err := GuardSQL("DELETE FROM t WHERE id=1", true); err != nil {
		t.Fatalf("allowWrite=true 应放行写语句: %v", err)
	}
}

func TestGuardSQLRejectsMultipleStatements(t *testing.T) {
	for _, sql := range []string{
		"SELECT 1; SELECT 2",
		"SELECT 1; DROP TABLE t",
		"SELECT ';'",
	} {
		if _, err := GuardSQL(sql, false); err == nil {
			t.Fatalf("应拒绝多语句 %q", sql)
		}
	}
}

func TestGuardSQLTrailingSemicolon(t *testing.T) {
	got, err := GuardSQL("SELECT 1;", false)
	if err != nil {
		t.Fatalf("结尾分号应允许: %v", err)
	}
	if strings.Contains(got, ";") {
		t.Fatalf("结尾分号应被去掉，实际 %q", got)
	}
}

func TestGuardSQLRejectsDataModifyingCTE(t *testing.T) {
	for _, sql := range []string{
		"WITH x AS (SELECT 1) DELETE FROM t",
		"WITH x AS (SELECT 1) INSERT INTO t SELECT * FROM x",
	} {
		if _, err := GuardSQL(sql, false); err == nil {
			t.Fatalf("只读模式应拒绝数据修改型 CTE %q", sql)
		}
	}
}

func TestGuardSQLAllowsWriteKeywordInStringLiteral(t *testing.T) {
	if _, err := GuardSQL("SELECT * FROM t WHERE action = 'DELETE'", false); err != nil {
		t.Fatalf("字符串字面量中的关键字不应被误拒: %v", err)
	}
}

func TestGuardSQLCommentsAndDangerousFragments(t *testing.T) {
	if _, err := GuardSQL("-- SELECT 1\nDROP TABLE t", false); err == nil {
		t.Fatal("注释伪装不应绕过写操作拦截")
	}
	if _, err := GuardSQL("SELECT LOAD_FILE('/etc/passwd')", false); err == nil {
		t.Fatal("LOAD_FILE 应被拒绝")
	}
	if _, err := GuardSQL("SELECT * FROM t INTO OUTFILE '/tmp/x'", false); err == nil {
		t.Fatal("INTO OUTFILE 应被拒绝")
	}
}

func TestCapLimitClampsExistingLimit(t *testing.T) {
	tests := []struct {
		sql  string
		want string
	}{
		{"SELECT * FROM t LIMIT 5000", "SELECT * FROM t LIMIT 1000"},
		{"SELECT * FROM t LIMIT 10", "SELECT * FROM t LIMIT 10"},
		{"SELECT * FROM (SELECT * FROM a LIMIT 50) AS x LIMIT 9999", "SELECT * FROM (SELECT * FROM a LIMIT 50) AS x LIMIT 1000"},
	}
	for _, tt := range tests {
		if got := capLimit(tt.sql); got != tt.want {
			t.Fatalf("capLimit(%q) = %q, 期望 %q", tt.sql, got, tt.want)
		}
	}
}

func TestGuardRedisCommand(t *testing.T) {
	if _, err := GuardRedisCommand("GET key1", false); err != nil {
		t.Fatalf("GET 应允许: %v", err)
	}
	if _, err := GuardRedisCommand("SET key1 v1", false); err == nil {
		t.Fatal("无写权限时 SET 应被拒绝")
	}
	if _, err := GuardRedisCommand("SET key1 v1", true); err != nil {
		t.Fatalf("allowWrite=true 时 SET 应允许: %v", err)
	}
	for _, cmd := range []string{"FLUSHALL", "CONFIG GET *", "KEYS *", "SHUTDOWN", "EVAL \"return 1\" 0"} {
		if _, err := GuardRedisCommand(cmd, true); err == nil {
			t.Fatalf("危险命令 %q 应始终被拒绝", cmd)
		}
	}
}

func TestBuildDSN(t *testing.T) {
	mysql := &models.OpsDbInstance{Type: models.DbTypeMySQL, Host: "127.0.0.1", Port: 3306, Database: "ops", Username: "root"}
	driver, dsn, err := BuildDSN(mysql)
	if err != nil || driver != "mysql" || !strings.Contains(dsn, "@tcp(127.0.0.1:3306)/ops") {
		t.Fatalf("MySQL DSN 构造失败 driver=%s dsn=%s err=%v", driver, dsn, err)
	}
	pg := &models.OpsDbInstance{Type: models.DbTypePostgres, Host: "localhost", Port: 5432, Database: "ops", Username: "u", Options: `{"sslmode":"require"}`}
	driver, dsn, err = BuildDSN(pg)
	if err != nil || driver != "pgx" || !strings.Contains(dsn, "sslmode=require") {
		t.Fatalf("PostgreSQL DSN 构造失败 driver=%s dsn=%s err=%v", driver, dsn, err)
	}
	redisInst := &models.OpsDbInstance{Type: models.DbTypeRedis, Host: "127.0.0.1", Port: 6379}
	driver, dsn, err = BuildDSN(redisInst)
	if err != nil || driver != "redis" || dsn != "127.0.0.1:6379" {
		t.Fatalf("Redis 地址构造失败 driver=%s dsn=%s err=%v", driver, dsn, err)
	}
	if _, _, err := BuildDSN(&models.OpsDbInstance{Type: "oracle"}); err == nil {
		t.Fatal("不支持的类型应报错")
	}
}

func TestOptionValue(t *testing.T) {
	if got := optionValue(`{"sslmode":"require"}`, "sslmode"); got != "require" {
		t.Fatalf("JSON options 解析失败: %q", got)
	}
	if got := optionValue("sslmode=require, connect_timeout=3", "connect_timeout"); got != "3" {
		t.Fatalf("key=value options 解析失败: %q", got)
	}
	if got := optionValue("", "sslmode"); got != "" {
		t.Fatalf("空 options 应返回空: %q", got)
	}
}

func TestIsCiphertext(t *testing.T) {
	if IsCiphertext("") {
		t.Fatal("空串不是密文")
	}
	if IsCiphertext("plain-password") {
		t.Fatal("明文不应被误判为密文")
	}
}

func TestParseContextSwitch(t *testing.T) {
	cases := []struct {
		dbType, raw, want string
		wantSwitch        bool
	}{
		{models.DbTypeMySQL, "USE ops_db", "ops_db", true},
		{models.DbTypeMySQL, "use `ops_db`", "ops_db", true},
		{models.DbTypeMySQL, "USE ops;", "ops", true},
		{models.DbTypePostgres, "SET search_path TO public", "public", true},
		{models.DbTypePostgres, "SET search_path = app", "app", true},
		{models.DbTypeRedis, "SELECT 3", "3", true},
		{models.DbTypeMySQL, "SELECT 1", "", false},
		{models.DbTypePostgres, "SELECT 1", "", false},
		{models.DbTypeRedis, "GET key", "", false},
	}
	for _, c := range cases {
		got, isSwitch, err := ParseContextSwitch(c.dbType, c.raw)
		if err != nil {
			t.Fatalf("ParseContextSwitch(%q, %q) 意外报错: %v", c.dbType, c.raw, err)
		}
		if isSwitch != c.wantSwitch || got != c.want {
			t.Fatalf("ParseContextSwitch(%q, %q) = (%q, %v), 期望 (%q, %v)", c.dbType, c.raw, got, isSwitch, c.want, c.wantSwitch)
		}
	}
}

func TestParseContextSwitchRejectsInvalid(t *testing.T) {
	// 去注释后的合法切换应被识别
	got, isSwitch, err := ParseContextSwitch(models.DbTypeMySQL, "/* comment */ USE ok_db")
	if err != nil || !isSwitch || got != "ok_db" {
		t.Fatalf("去注释后的 USE 应被识别: got=%q switch=%v err=%v", got, isSwitch, err)
	}
	invalid := []struct{ dbType, raw string }{
		{models.DbTypeMySQL, "USE bad-name"},
		{models.DbTypeMySQL, "USE a; DROP TABLE t"},
		{models.DbTypePostgres, "SET search_path TO bad-name"},
		{models.DbTypeRedis, "SELECT 16"},
		{models.DbTypeRedis, "SELECT -1"},
	}
	for _, c := range invalid {
		if _, _, err := ParseContextSwitch(c.dbType, c.raw); err == nil {
			t.Fatalf("非法切换语句应被拒绝: %s %q", c.dbType, c.raw)
		}
	}
}

func TestValidDatabaseName(t *testing.T) {
	for _, name := range []string{"", "ops_db", "ops$db", "3"} {
		if err := ValidDatabaseName(name); err != nil {
			t.Fatalf("合法库名 %q 被拒绝: %v", name, err)
		}
	}
	for _, name := range []string{"bad-name", "a;b", "has space", "a.b", "0;DROP"} {
		if err := ValidDatabaseName(name); err == nil {
			t.Fatalf("非法库名 %q 应被拒绝", name)
		}
	}
}
