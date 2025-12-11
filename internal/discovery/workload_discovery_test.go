package discovery

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestWorkloadDiscovery_SingleDeployment(t *testing.T) {
	// Service selector (what we're searching for)
	serviceSelector := map[string]string{"app": "web"}

	// Create a Deployment that matches this selector
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "web",
			Namespace: "default",
		},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{
				MatchLabels: serviceSelector, // matches service selector
			},
			Template: v1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: serviceSelector,
				},
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Name:  "web-container",
							Image: "nginx",
							Resources: v1.ResourceRequirements{
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("500m"),
									v1.ResourceMemory: resource.MustParse("256Mi"),
								},
								Limits: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("1000m"),
									v1.ResourceMemory: resource.MustParse("512Mi"),
								},
							},
						},
					},
				},
			},
		},
	}

	// Create fake client with just this Deployment
	client := fake.NewClientset(dep)
	wd := NewWorkloadDiscovery(client)

	// Find workload using service's pod selector
	workload, err := wd.FindWorkloadByPodSelector(context.Background(), "default", serviceSelector)
	if err != nil {
		t.Fatalf("FindWorkloadByPodSelector failed: %v", err)
	}

	// Verify extracted info
	if workload.Name != "web" {
		t.Errorf("Expected name 'web', got %s", workload.Name)
	}
	if workload.Kind != "Deployment" {
		t.Errorf("Expected kind 'Deployment', got %s", workload.Kind)
	}
	if workload.ContainerName != "web-container" {
		t.Errorf("Expected container 'web-container', got %s", workload.ContainerName)
	}
	if workload.CPURequestMilli != 500 {
		t.Errorf("Expected CPU request 500m, got %dm", workload.CPURequestMilli)
	}
	if workload.CPULimitMilli != 1000 {
		t.Errorf("Expected CPU limit 1000m, got %dm", workload.CPULimitMilli)
	}
	if workload.MemoryRequest == 0 {
		t.Error("Memory request not parsed")
	}
	if workload.MemoryLimit == 0 {
		t.Error("Memory limit not parsed")
	}
}

func TestWorkloadDiscovery_NoMatch(t *testing.T) {
	// Deployment with different selector
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "cache",
			Namespace: "default",
		},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "redis"},
			},
			Template: v1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{"app": "redis"},
				},
				Spec: v1.PodSpec{
					Containers: []v1.Container{{Name: "redis", Image: "redis"}},
				},
			},
		},
	}

	client := fake.NewClientset(dep)
	wd := NewWorkloadDiscovery(client)

	// Search for non-matching selector
	_, err := wd.FindWorkloadByPodSelector(context.Background(), "default", map[string]string{"app": "web"})
	if err == nil {
		t.Fatal("Expected error for non-matching selector")
	}
}
