package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/lazerion/scale-sniff/internal/analysis"
	"github.com/lazerion/scale-sniff/internal/metric"
	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

// MockFetcher implements metric.Fetcher interface
type MockFetcher struct {
	FetchFunc func(ctx context.Context, qc *metric.QueryContext) error
}

func (m *MockFetcher) Query(ctx context.Context, qc *metric.QueryContext) error {
	if m.FetchFunc != nil {
		return m.FetchFunc(ctx, qc)
	}
	return nil
}

// MockAiClient implements analysis.HFClient interface
type MockAiClient struct {
	AnalyzeFunc func(ctx context.Context, qc *metric.QueryContext) (*analysis.ScalingAnalysisResult, error)
}

func (m *MockAiClient) Analyze(ctx context.Context, qc *metric.QueryContext) (*analysis.ScalingAnalysisResult, error) {
	if m.AnalyzeFunc != nil {
		return m.AnalyzeFunc(ctx, qc)
	}
	return &analysis.ScalingAnalysisResult{
		Ineffective:    new(bool),
		Reason:         "mock reason",
		Recommendation: "mock recommendation",
	}, nil
}

func TestFlow_RunAsync_Success(t *testing.T) {
	// 1. Create fake K8s objects
	service := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "test"},
		Spec: v1.ServiceSpec{
			Selector: map[string]string{"app": "web"},
		},
	}

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "test"},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}},
			Template: v1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "web"}},
				Spec: v1.PodSpec{
					Containers: []v1.Container{{
						Name:  "web",
						Image: "nginx",
						Resources: v1.ResourceRequirements{
							Requests: v1.ResourceList{
								v1.ResourceCPU: resource.MustParse("500m"),
							},
						},
					}},
				},
			},
		},
	}

	hpa := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "test"},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				Kind: "Deployment",
				Name: "web",
			},
			MinReplicas: &[]int32{1}[0],
			MaxReplicas: 5,
			Metrics: []autoscalingv2.MetricSpec{{
				Type: autoscalingv2.ResourceMetricSourceType,
				Resource: &autoscalingv2.ResourceMetricSource{
					Name: v1.ResourceCPU,
					Target: autoscalingv2.MetricTarget{
						Type:               autoscalingv2.UtilizationMetricType,
						AverageUtilization: &[]int32{70}[0],
					},
				},
			}},
		},
	}
	// Setup
	clientSet := fake.NewClientset(service, deployment, hpa)
	fetcher := &MockFetcher{}
	hfClient := &MockAiClient{}

	flow := NewFlow(clientSet, fetcher, hfClient)

	params := FlowParameters{
		Namespace:      "test",
		Duration:       5 * time.Minute,
		Step:           30 * time.Second,
		RangeVectorDur: 2 * time.Minute,
	}

	progressChan := make(chan ProgressMessage, 10)
	resultChan := make(chan ResultMessage, 10)

	// Run async
	ctx := context.Background()
	flow.RunAsync(ctx, params, progressChan, resultChan)

	// Collect all messages
	var progress []ProgressMessage
	var results []ResultMessage
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for msg := range progressChan {
			progress = append(progress, msg)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for msg := range resultChan {
			results = append(results, msg)
		}
	}()

	wg.Wait()

	// Validate
	if len(results) != 1 {
		t.Fatalf("Expected 1 results, got %d", len(results))
	}

	// Check service names
	serviceNames := make(map[string]bool)
	for _, r := range results {
		serviceNames[r.ServiceName] = true
	}
	if !serviceNames["web"] {
		t.Errorf("Missing expected services in results")
	}

	// Check progress includes "fetching" and "analyzing"
	hasWebFetching := false
	hasWebAnalyzing := false
	for _, p := range progress {
		if p.ServiceName == "web" {
			if p.Status == "fetching" {
				hasWebFetching = true
			}
			if p.Status == "analyzing" {
				hasWebAnalyzing = true
			}
		}
	}
	if !hasWebFetching || !hasWebAnalyzing {
		t.Error("Missing expected progress messages for 'web'")
	}
}
