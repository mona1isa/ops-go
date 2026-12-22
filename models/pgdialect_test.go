package models

import "testing"

// TestPgTypeOfTag 验证 type 标签到 PG 类型的映射。
// 重点覆盖无宽度修饰的 longtext/mediumtext：它们必须映射为 text，
// 否则 PG AutoMigrate 报 type "longtext" does not exist 导致启动失败。
func TestPgTypeOfTag(t *testing.T) {
	tests := []struct {
		tag      string
		wantType string
		wantOK   bool
	}{
		// 无宽度修饰的 MySQL 专属文本类型（阻断缺陷的核心用例）
		{"longtext", "text", true},
		{"mediumtext", "text", true},
		{"LONGTEXT", "text", true},
		{" mediumtext ", "text", true},
		// 带宽度修饰的同类标签（历史行为，不应被回归）
		{"longtext(100)", "text", true},
		{"mediumtext(200)", "text", true},
		// 整型别名：带宽度与不带宽度都要映射
		{"int", "integer", true},
		{"int(11)", "integer", true},
		{"integer", "integer", true},
		{"mediumint", "integer", true},
		{"mediumint(8)", "integer", true},
		{"smallint", "smallint", true},
		{"smallint(6)", "smallint", true},
		{"tinyint", "smallint", true},
		{"tinyint(4)", "smallint", true},
		{"bigint", "bigint", true},
		{"bigint(20)", "bigint", true},
		// 时间类型：带宽度与不带宽度都要映射
		{"datetime", "timestamptz", true},
		{"datetime(6)", "timestamptz", true},
		{"timestamp", "timestamptz", true},
		// PG 同样合法的类型：交回驱动，不改写
		{"text", "", false},
		{"varchar(255)", "", false},
		{"char(1)", "", false},
		{"decimal(10,2)", "", false},
		{"jsonb", "", false},
	}

	for _, tt := range tests {
		gotType, gotOK := pgTypeOfTag(tt.tag)
		if gotType != tt.wantType || gotOK != tt.wantOK {
			t.Errorf("pgTypeOfTag(%q) = (%q, %v), want (%q, %v)", tt.tag, gotType, gotOK, tt.wantType, tt.wantOK)
		}
	}
}
