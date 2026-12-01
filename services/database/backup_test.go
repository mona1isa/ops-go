package database

import (
	"strings"
	"testing"
	"time"
)

func TestBackupFileName(t *testing.T) {
	at := time.Date(2026, 12, 1, 13, 45, 30, 0, time.UTC)
	got := backupFileName(7, "mysql", at)
	want := "db7_mysql_20261201_134530.sql.gz"
	if got != want {
		t.Fatalf("backupFileName() = %q, 期望 %q", got, want)
	}
}

func TestQuoteIdentifier(t *testing.T) {
	if got := quoteIdentifier("mysql", "ops_instance"); got != "`ops_instance`" {
		t.Fatalf("MySQL 引用符错误: %q", got)
	}
	if got := quoteIdentifier("postgres", "weird\"table"); got != `"weird""table"` {
		t.Fatalf("PostgreSQL 引用符错误: %q", got)
	}
}

func TestSQLLiteral(t *testing.T) {
	tests := []struct {
		value interface{}
		want  string
	}{
		{nil, "NULL"},
		{"O'Brien", "'O''Brien'"},
		{[]byte("hello"), "'hello'"},
		{true, "1"},
		{false, "0"},
		{42, "42"},
	}
	for _, tt := range tests {
		if got := sqlLiteral(tt.value); got != tt.want {
			t.Fatalf("sqlLiteral(%v) = %q, 期望 %q", tt.value, got, tt.want)
		}
	}
}

func TestTruncateDBText(t *testing.T) {
	if got := truncateDBText("a\nb\rc", 10); got != "a b c" {
		t.Fatalf("换行应被替换为空格: %q", got)
	}
	got := truncateDBText(strings.Repeat("x", 100), 10)
	if len(got) != 10 {
		t.Fatalf("应截断到 10 字符，实际 %d", len(got))
	}
}

func TestBackupDirDefault(t *testing.T) {
	if got := backupDir(); got != defaultBackupDir {
		t.Fatalf("默认备份目录应为 %q，实际 %q", defaultBackupDir, got)
	}
}
