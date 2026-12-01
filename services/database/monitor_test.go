package database

import (
	"testing"
	"time"

	"github.com/zhany/ops-go/models"
)

func TestComputeQps(t *testing.T) {
	service := NewDbMonitorService()
	metric := &models.OpsDbMetric{InstanceId: 1, Status: "ok", Qps: 1000}
	service.computeQps(1, metric)
	if metric.Qps != 0 {
		t.Fatalf("首次采样 QPS 应为 0，实际 %v", metric.Qps)
	}

	time.Sleep(20 * time.Millisecond)
	metric2 := &models.OpsDbMetric{InstanceId: 1, Status: "ok", Qps: 1100}
	service.computeQps(1, metric2)
	if metric2.Qps <= 0 {
		t.Fatalf("第二次采样应基于累计差值计算 QPS，实际 %v", metric2.Qps)
	}

	// 累计值回退（实例重启）时 QPS 归零而不是负数
	metric3 := &models.OpsDbMetric{InstanceId: 1, Status: "ok", Qps: 10}
	service.computeQps(1, metric3)
	if metric3.Qps != 0 {
		t.Fatalf("累计值回退时 QPS 应为 0，实际 %v", metric3.Qps)
	}
}

func TestComputeQpsErrorSample(t *testing.T) {
	service := NewDbMonitorService()
	errMetric := &models.OpsDbMetric{InstanceId: 2, Status: "error", Qps: 500}
	service.computeQps(2, errMetric)
	if errMetric.Qps != 0 {
		t.Fatalf("采集失败时 QPS 应为 0，实际 %v", errMetric.Qps)
	}
}
