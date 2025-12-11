package discovery

import (
	"context"
	"testing"

	autoscalingv2 "k8s.io/api/autoscaling/v2"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestHPADiscovery_SingleHPA(t *testing.T) {
	// Create a single HPA that scales "web" deployment in "default" namespace
	minReplicas := int32(1)
	targetUtil := int32(80)

	hpa := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "web-hpa",
			Namespace: "default",
		},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				Kind: "Deployment",
				Name: "web",
			},
			MinReplicas: &minReplicas,
			MaxReplicas: 5,
			Metrics: []autoscalingv2.MetricSpec{
				{
					Type: autoscalingv2.ResourceMetricSourceType,
					Resource: &autoscalingv2.ResourceMetricSource{
						Name: v1.ResourceCPU,
						Target: autoscalingv2.MetricTarget{
							Type:               autoscalingv2.UtilizationMetricType,
							AverageUtilization: &targetUtil,
						},
					},
				},
			},
		},
	}

	// Create fake client with just this HPA
	client := fake.NewClientset(hpa)
	hd := NewHPADiscovery(client)

	// Run discovery
	err := hd.Discover(context.Background(), "default")
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}

	// Get the HPA
	hpas := hd.GetHPAs()
	if len(hpas) != 1 {
		t.Fatalf("Expected 1 HPA, got %d", len(hpas))
	}

	got := hpas["web-hpa"]
	if got.Name != "web-hpa" {
		t.Errorf("Expected name 'web-hpa', got %s", got.Name)
	}
	if got.TargetName != "web" {
		t.Errorf("Expected target 'web', got %s", got.TargetName)
	}
	if got.MinReplicas != 1 || got.MaxReplicas != 5 {
		t.Errorf("Replicas: min=%d, max=%d", got.MinReplicas, got.MaxReplicas)
	}
	if got.TargetCPUUtilization == nil {
		t.Fatal("TargetCPUUtilization is nil")
	}
	if *got.TargetCPUUtilization != 80.0 {
		t.Errorf("Expected CPU target 80.0, got %.1f", *got.TargetCPUUtilization)
	}

	// Test lookup by target
	if hpa, ok := hd.GetHPAByTarget("Deployment", "web"); !ok {
		t.Error("GetHPAByTarget failed")
	} else if hpa.Name != "web-hpa" {
		t.Errorf("Wrong HPA returned: %s", hpa.Name)
	}
}
