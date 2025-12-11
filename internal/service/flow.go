package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lazerion/scale-sniff/internal/analysis"
	"github.com/lazerion/scale-sniff/internal/metric"
	"k8s.io/client-go/kubernetes"
)

type FlowInterface interface {
	RunAsync(ctx context.Context,
		flowParameters FlowParameters,
		progressChan chan<- ProgressMessage,
		resultChan chan<- ResultMessage,
	)
}

type FlowParameters struct {
	Namespace      string        `json:"namespace"`
	Duration       time.Duration `json:"duration"`
	Step           time.Duration `json:"step"`
	RangeVectorDur time.Duration `json:"rangeVectorDur"`
}

type ProgressMessage struct {
	ServiceName string `json:"service_name"`
	Status      string `json:"status"` // "fetching", "analyzing", "completed", "error"
	Error       string `json:"error,omitempty"`
}

type ResultMessage struct {
	ServiceName string          `json:"service_name"`
	Analysis    metric.Analysis `json:"analysis"`
}

type Flow struct {
	clientSet kubernetes.Interface
	fetcher   metric.Fetcher
	aiClient  analysis.AiClient
}

func NewFlow(clientSet kubernetes.Interface, fetcher metric.Fetcher, aiClient analysis.AiClient) FlowInterface {
	return &Flow{
		clientSet: clientSet,
		fetcher:   fetcher,
		aiClient:  aiClient,
	}
}

func (f *Flow) RunAsync(ctx context.Context,
	flowParameters FlowParameters,
	progressChan chan<- ProgressMessage,
	resultChan chan<- ResultMessage,
) {
	defer func() {
		close(progressChan)
		close(resultChan)
	}()
	cb := newContextBuilder(f.clientSet).
		withSampleTypes([]metric.SampleType{metric.PodCount, metric.CPU}).
		withTimeConfig(flowParameters.Duration, flowParameters.Step, flowParameters.RangeVectorDur)
	qcMap, err := cb.build(ctx, flowParameters.Namespace)
	if err != nil {
		progressChan <- ProgressMessage{
			ServiceName: "",
			Status:      "error",
			Error:       fmt.Sprintf("Discovery failed %v", err),
		}
		return
	}

	if len(qcMap) == 0 {
		progressChan <- ProgressMessage{
			Status: "completed",
			Error:  "No service found",
		}
		return
	}

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 5)

	for name, qc := range qcMap {
		wg.Add(1)
		go func(serviceName string, qc *metric.QueryContext) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			progressChan <- ProgressMessage{
				ServiceName: serviceName,
				Status:      "fetching",
			}

			if !qc.HPAInfo.Exists {
				//🔑 Rule: Only analyze scaling if scaling is actually configured.
				resultChan <- ResultMessage{
					ServiceName: serviceName,
					Analysis: metric.Analysis{
						Ineffective:    nil,
						Reason:         "No HPA configured — autoscaling not enabled",
						Recommendation: "Create an HPA to enable dynamic scaling",
					},
				}
				return
			}
			// Fetch metrics
			err := metric.NewQueryBuilder().Build(qc)
			if err != nil {
				progressChan <- ProgressMessage{
					ServiceName: serviceName,
					Status:      "error",
					Error:       fmt.Sprintf("query build failed: %v", err),
				}
				return
			}
			if err := f.fetcher.Query(ctx, qc); err != nil {
				progressChan <- ProgressMessage{
					ServiceName: serviceName,
					Status:      "error",
					Error:       fmt.Sprintf("fetch failed: %v", err),
				}
				return
			}

			progressChan <- ProgressMessage{
				ServiceName: serviceName,
				Status:      "analyzing",
			}

			// AI Analysis
			result, err := f.aiClient.Analyze(ctx, qc)
			if err != nil {
				progressChan <- ProgressMessage{
					ServiceName: serviceName,
					Status:      "error",
					Error:       fmt.Sprintf("AI failed: %v", err),
				}
				return
			}

			// Send final result
			resultChan <- ResultMessage{
				ServiceName: serviceName,
				Analysis: metric.Analysis{
					Ineffective:    result.Ineffective,
					Reason:         result.Reason,
					Recommendation: result.Recommendation,
				},
			}

		}(name, qc)
	}

	// Wait for all to complete
	wg.Wait()

}
