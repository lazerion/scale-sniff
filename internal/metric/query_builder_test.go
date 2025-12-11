package metric

import (
	"testing"
	"time"

	"github.com/lazerion/scale-sniff/internal/discovery"
)

func TestQueryBuilder_Build(t *testing.T) {
	// Setup test context
	qc := &QueryContext{
		ServiceInfo: discovery.ServiceInfo{
			Namespace: "default",
			Selector:  map[string]string{"app": "web", "env": "prod"},
		},
		RangeVectorDuration: 120 * time.Second, // 2m
		Queries: map[SampleType]string{
			CPU:      "",
			PodCount: "",
		},
		Duration: 120 * time.Second,
		Step:     120 * time.Second,
	}

	// Build queries
	qb := NewQueryBuilder()
	err := qb.Build(qc)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Verify CPU query
	expectedCPU := `sum by (pod) (rate(container_cpu_usage_seconds_total{namespace="default",pod=~"web-.*",container!="",container!="POD"}[2m]))`
	if qc.Queries[CPU] != expectedCPU {
		t.Errorf("CPU query mismatch:\nGot:      %s\nExpected: %s", qc.Queries[CPU], expectedCPU)
	}

	// Verify PodCount query
	expectedPodCount := `count by (namespace) (kube_pod_status_ready{namespace="default",pod=~"web-.*"} == 1)`
	if qc.Queries[PodCount] != expectedPodCount {
		t.Errorf("PodCount query mismatch:\nGot:      %s\nExpected: %s", qc.Queries[PodCount], expectedPodCount)
	}
}
