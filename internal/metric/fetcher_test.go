package metric

import (
	"context"
	"testing"
	"time"

	"github.com/lazerion/scale-sniff/internal/config"
)

func TestPrometheusFetcher_WithMockServer(t *testing.T) {
	// 1. Start mock Prometheus server
	mockServer := NewMockPrometheusServer()
	defer mockServer.Close()

	cpuQuery := `sum by (pod) (rate(container_cpu_usage_seconds_total{namespace="default",app="web",container!="",container!="POD"}[2m]))`
	podQuery := `count by (namespace) (kube_pod_status_ready{namespace="default",app="web"} == 1)`

	// 2. Register mock responses
	mockServer.QueryResults[cpuQuery] = PrometheusResponse{
		Status: "success",
		Data: struct {
			ResultType string        `json:"resultType"`
			Result     []QueryResult `json:"result"`
		}{
			ResultType: "matrix",
			Result: []QueryResult{
				{
					Metric: map[string]string{"pod": "web-1"},
					Values: [][]interface{}{
						{1700000000.0, "0.45"},
						{1700000030.0, "0.52"},
					},
				},
			},
		},
	}

	mockServer.QueryResults[podQuery] = PrometheusResponse{
		Status: "success",
		Data: struct {
			ResultType string        `json:"resultType"`
			Result     []QueryResult `json:"result"`
		}{
			ResultType: "matrix",
			Result: []QueryResult{
				{
					Metric: map[string]string{"namespace": "default"},
					Values: [][]interface{}{
						{1700000000.0, "2"},
						{1700000030.0, "3"},
					},
				},
			},
		},
	}

	// 3. Create fetcher with mock server URL
	cfg := &config.Config{
		Prometheus: config.PrometheusConfig{
			BaseURL: mockServer.URL,
		},
	}
	fetcher, err := NewFetcher(cfg)
	if err != nil {
		t.Fatalf("Failed to create fetcher: %v", err)
	}

	// 4. Prepare query context
	qc := &QueryContext{
		Duration:            5 * time.Minute,
		Step:                30 * time.Second,
		RangeVectorDuration: 2 * time.Minute,
		Queries: map[SampleType]string{
			CPU:      cpuQuery,
			PodCount: podQuery,
		},
	}

	// 5. Fetch metrics
	err = fetcher.Query(context.Background(), qc)
	if err != nil {
		t.Fatalf("FetchBatch failed: %v", err)
	}

	// 6. Validate results
	if len(qc.Samples[CPU]) != 2 {
		t.Errorf("Expected 2 CPU samples, got %d", len(qc.Samples[CPU]))
	}
	if qc.Samples[PodCount][1].Value != "3" {
		t.Errorf("Expected pod count '3', got %s", qc.Samples[PodCount][1].Value)
	}
}
