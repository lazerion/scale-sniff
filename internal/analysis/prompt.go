package analysis

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lazerion/scale-sniff/internal/metric"
)

// buildAIPrompt Add this method to your QueryContext struct
func buildAIPrompt(qc *metric.QueryContext) string {
	// 1. Extract CPU samples (as float64 cores)
	cpuCores := make([]float64, 0)
	if samples, ok := qc.Samples[metric.CPU]; ok {
		for _, s := range samples {
			if v, err := strconv.ParseFloat(s.Value, 64); err == nil {
				cpuCores = append(cpuCores, v)
			}
		}
	}

	// 2. Extract PodCount samples (as int32)
	podCounts := make([]int32, 0)
	if samples, ok := qc.Samples[metric.PodCount]; ok {
		for _, s := range samples {
			if v, err := strconv.ParseFloat(s.Value, 64); err == nil {
				podCounts = append(podCounts, int32(v))
			}
		}
	}

	// 3. Get current pod count (last sample)
	currentReplicas := int32(1)
	if len(podCounts) > 0 {
		currentReplicas = podCounts[len(podCounts)-1]
	}

	// 4. Compute CPU utilization % for each sample
	utilizations := make([]string, len(cpuCores))
	for i, cpu := range cpuCores {
		util := 0.0
		if qc.WorkloadInfo.CPURequestMilli > 0 {
			util = (cpu / (float64(qc.WorkloadInfo.CPURequestMilli) / 1000.0)) * 100
		}
		utilizations[i] = fmt.Sprintf("%.1f", util)
	}

	// 5. Format arrays
	cpuStr := "[" + strings.Join(formatFloats(cpuCores), ", ") + "]"
	utilStr := "[" + strings.Join(utilizations, ", ") + "]"
	podStr := "[" + strings.Join(formatInts(podCounts), ", ") + "]"

	// 6. Get HPA target (default to 80 if not set)
	hpaTarget := 80.0
	if qc.HPAInfo.TargetCPUUtilization != nil {
		hpaTarget = *qc.HPAInfo.TargetCPUUtilization
	}

	// 7. Estimate duration from samples (assume regular step)
	durationMinutes := int(qc.Duration.Minutes())
	stepInterval := int(qc.Step.Minutes())

	return fmt.Sprintf(`
You are a Kubernetes scaling efficiency expert. Analyze the time-series data and determine if autoscaling is ineffective.

Context:
- Service: %s (namespace: %s)
- HPA target CPU utilization: %.1f%%
- CPU request per pod: %d m
- Replica range: %d (min) – %d (max)
- Current replicas: %d
- Observation window: %d minutes
- Sample interval: %d minutes 

Time-series data (last %d samples, one every %d minutes):
- CPU usage per pod (cores): %s
- CPU utilization (%%): %s
- Pod count: %s

Evaluation guidelines:
1. If CPU utilization is consistently << HPA target (e.g., <50%% of target) AND pod count > min replicas → OVER-PROVISIONED (ineffective = true)
2. If CPU utilization is consistently >> HPA target (e.g., >120%% of target) AND pod count < max replicas → UNDER-PROVISIONED (ineffective = true)
3. If pod count fluctuates wildly with stable CPU → CHURN (ineffective = true)
4. If data is noisy, insufficient, or trends are unclear → NOT DECISIVE (ineffective = null)

Respond ONLY with valid JSON:
{
  "ineffective": true|false|null,
  "reason": "1-sentence explanation",
  "recommendation": "concise action (or 'collect more data' if not decisive)"
}
`,
		qc.ServiceInfo.Name,
		qc.ServiceInfo.Namespace,
		hpaTarget,
		qc.WorkloadInfo.CPURequestMilli,
		qc.HPAInfo.MinReplicas,
		qc.HPAInfo.MaxReplicas,
		currentReplicas,
		durationMinutes,
		stepInterval,
		len(cpuCores),
		stepInterval,
		cpuStr,
		utilStr,
		podStr,
	)
}

// Helper functions (define in same file)
func formatFloats(xs []float64) []string {
	res := make([]string, len(xs))
	for i, x := range xs {
		res[i] = fmt.Sprintf("%.3f", x)
	}
	return res
}

func formatInts(xs []int32) []string {
	res := make([]string, len(xs))
	for i, x := range xs {
		res[i] = fmt.Sprintf("%d", x)
	}
	return res
}
