package monitor

import (
	"reflect"
	"testing"
)

func TestExpandWithIPs(t *testing.T) {
	tests := []struct {
		name      string
		expr      string
		ips       []string
		wantExprs []string
		wantIPs   []string
	}{
		{
			name:      "single host",
			expr:      `ops_cpu_usage_percent{instance="{{instance}}"}`,
			ips:       []string{"10.0.0.1"},
			wantExprs: []string{`ops_cpu_usage_percent{instance="10.0.0.1"}`},
			wantIPs:   []string{"10.0.0.1"},
		},
		{
			name:      "multiple hosts keep order",
			expr:      `ops_cpu_usage_percent{instance="{{instance}}"}`,
			ips:       []string{"10.0.0.2", "10.0.0.1"},
			wantExprs: []string{`ops_cpu_usage_percent{instance="10.0.0.2"}`, `ops_cpu_usage_percent{instance="10.0.0.1"}`},
			wantIPs:   []string{"10.0.0.2", "10.0.0.1"},
		},
		{
			name:      "placeholder repeated",
			expr:      `ops_net_bytes{from="{{instance}}",to="{{instance}}"}`,
			ips:       []string{"10.0.0.1"},
			wantExprs: []string{`ops_net_bytes{from="10.0.0.1",to="10.0.0.1"}`},
			wantIPs:   []string{"10.0.0.1"},
		},
		{
			name:      "invalid ips skipped",
			expr:      `up{instance="{{instance}}"}`,
			ips:       []string{"", "  ", `10.0.0.1"`, "10.0.0.2"},
			wantExprs: []string{`up{instance="10.0.0.2"}`},
			wantIPs:   []string{"10.0.0.2"},
		},
		{
			name:      "no hosts",
			expr:      `up{instance="{{instance}}"}`,
			ips:       []string{},
			wantExprs: []string{},
			wantIPs:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exprs, ips := expandWithIPs(tt.expr, tt.ips)
			if !reflect.DeepEqual(exprs, tt.wantExprs) {
				t.Errorf("expressions = %v, want %v", exprs, tt.wantExprs)
			}
			if !reflect.DeepEqual(ips, tt.wantIPs) {
				t.Errorf("instances = %v, want %v", ips, tt.wantIPs)
			}
		})
	}
}

// TestExpandInstanceExpressionsWithoutPlaceholder 确认普通表达式不查库、原样返回
func TestExpandInstanceExpressionsWithoutPlaceholder(t *testing.T) {
	exprs, instances, err := expandInstanceExpressions(`  up{job="ops_node"}  `)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{`up{job="ops_node"}`}
	if !reflect.DeepEqual(exprs, want) {
		t.Errorf("expressions = %v, want %v", exprs, want)
	}
	if len(instances) != 0 {
		t.Errorf("instances = %v, want empty", instances)
	}
}
