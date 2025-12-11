package analysis

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lazerion/scale-sniff/internal/config"
	"github.com/lazerion/scale-sniff/internal/discovery"
	"github.com/lazerion/scale-sniff/internal/metric"
)

// Mock QueryContext with minimal data
func mockQueryContext() *metric.QueryContext {
	return &metric.QueryContext{
		ServiceInfo: discovery.ServiceInfo{
			Name:      "web",
			Namespace: "default",
			Selector:  map[string]string{"app": "web"},
		},
		HPAInfo: discovery.HPAInfo{
			MinReplicas:          2,
			MaxReplicas:          10,
			TargetCPUUtilization: func(f float64) *float64 { return &f }(70.0),
		},
		WorkloadInfo: discovery.WorkloadInfo{
			CPURequestMilli: 500,
		},
		Samples: map[metric.SampleType][]metric.SampleValue{
			metric.CPU: {
				{Value: "0.1"},
				{Value: "0.11"},
			},
			metric.PodCount: {
				{Value: "5"},
				{Value: "5"},
			},
		},
	}
}

func TestHFClient_Analyze_Success(t *testing.T) {
	// Mock HF API server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		resp := map[string]interface{}{
			"id":     "hf-test",
			"object": "chat.completion",
			"model":  "google/gemma-2-2b-it",
			"choices": []map[string]interface{}{
				{
					"index":         0,
					"finish_reason": "stop",
					"message": map[string]interface{}{
						"role":    "assistant",
						"content": "```json\n{\n  \"ineffective\": false,\n  \"reason\": \"CPU utilization is within the target range and pod count is at the minimum, suggesting the current scaling is effective.\",\n  \"recommendation\": \"Monitor CPU utilization and pod count over time.\"\n}\n```",
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	cfg := &config.Config{
		HuggingFace: config.HuggingFaceConfig{
			URL:   mockServer.URL,
			Model: "",
			Token: "test-token",
		},
	}
	client := NewHFClient(cfg)

	result, err := client.Analyze(context.Background(), mockQueryContext())
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	if result.Ineffective == nil || *result.Ineffective != false {
		t.Errorf("Expected ineffective=false, got %v", result.Ineffective)
	}

	expectedReason := "CPU utilization is within the target range and pod count is at the minimum, suggesting the current scaling is effective."
	if result.Reason != expectedReason {
		t.Errorf("Unexpected reason: %s", result.Reason)
	}
}
