package analysis

import (
	"strings"
	"testing"

	"github.com/lazerion/scale-sniff/internal/discovery"
	"github.com/lazerion/scale-sniff/internal/metric"
)

func TestBuildAiPrompt(t *testing.T) {
	qc := &metric.QueryContext{
		Samples: map[metric.SampleType][]metric.SampleValue{
			metric.CPU: {
				{Value: "0.15", TimeStamp: 0},
				{Value: "0.20", TimeStamp: 1},
			},
			metric.PodCount: {
				{TimeStamp: 0, Value: "2"},
				{TimeStamp: 1, Value: "3"},
			},
		},
		ServiceInfo: discovery.ServiceInfo{
			Name:      "test-service",
			Namespace: "default",
		},
		WorkloadInfo: discovery.WorkloadInfo{
			CPURequestMilli: 500,
		},
		HPAInfo: discovery.HPAInfo{
			MinReplicas: 2,
			MaxReplicas: 5,
			TargetCPUUtilization: func() *float64 {
				x := 80.0
				return &x
			}(),
		},
		Duration: 10 * 60 * 1e9,
		Step:     5 * 60 * 1e9,
	}

	prompt := buildAIPrompt(qc)
	mustContain := []string{
		"test-service",
		"HPA target CPU utilization: 80.0%",
		"CPU usage per pod (cores): [0.150, 0.200]",
		"CPU utilization (%)",
		"Pod count: [2, 3]",
		"Replica range: 2 (min) – 5 (max)",
	}

	for _, s := range mustContain {
		if !strings.Contains(prompt, s) {
			t.Errorf("expected prompt to contain %q", s)
		}
	}
}
