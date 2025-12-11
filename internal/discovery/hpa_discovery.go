package discovery

import (
	"context"
	"fmt"
	"time"

	autoscalingv2 "k8s.io/api/autoscaling/v2"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// HPAInfo represents a HorizontalPodAutoscaler configuration
type HPAInfo struct {
	Exists               bool        `json:"exists"`
	Name                 string      `json:"name"`
	Namespace            string      `json:"namespace"`
	TargetKind           string      `json:"target_kind"` // e.g., "Deployment"
	TargetName           string      `json:"target_name"` // e.g., "web-app"
	MinReplicas          int32       `json:"min_replicas"`
	MaxReplicas          int32       `json:"max_replicas"`
	TargetCPUUtilization *float64    `json:"target_cpu_utilization"` // % (e.g., 70.0), nil if not configured
	CreationTimestamp    metav1.Time `json:"creation_timestamp"`
}

// HPADiscovery discovers and stores HPA configurations in a namespace
type HPADiscovery struct {
	clientSet kubernetes.Interface
	hpas      map[string]HPAInfo // key: HPA name
}

// NewHPADiscovery creates a new HPA discovery instance
func NewHPADiscovery(clientSet kubernetes.Interface) *HPADiscovery {
	return &HPADiscovery{
		clientSet: clientSet,
		hpas:      make(map[string]HPAInfo),
	}
}

// Discover fetches all HPAs in the configured namespace
func (hd *HPADiscovery) Discover(ctx context.Context, namespace string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	hpaList, err := hd.clientSet.AutoscalingV2().HorizontalPodAutoscalers(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list HPAs: %w", err)
	}

	hd.hpas = make(map[string]HPAInfo)
	for _, hpa := range hpaList.Items {
		info := HPAInfo{
			Name:              hpa.Name,
			Namespace:         hpa.Namespace,
			TargetKind:        hpa.Spec.ScaleTargetRef.Kind,
			TargetName:        hpa.Spec.ScaleTargetRef.Name,
			MinReplicas:       *hpa.Spec.MinReplicas,
			MaxReplicas:       hpa.Spec.MaxReplicas,
			CreationTimestamp: hpa.CreationTimestamp,
		}

		// Extract CPU utilization target if present
		for _, metric := range hpa.Spec.Metrics {
			if metric.Type == autoscalingv2.ResourceMetricSourceType &&
				metric.Resource.Name == v1.ResourceCPU &&
				metric.Resource.Target.Type == autoscalingv2.UtilizationMetricType {

				util := float64(*metric.Resource.Target.AverageUtilization)
				info.TargetCPUUtilization = &util
				break
			}
		}

		hd.hpas[hpa.Name] = info
	}

	return nil
}

// GetHPAs returns a copy of all discovered HPAs
func (hd *HPADiscovery) GetHPAs() map[string]HPAInfo {
	hpas := make(map[string]HPAInfo, len(hd.hpas))
	for k, v := range hd.hpas {
		hpas[k] = v
	}
	return hpas
}

// GetHPAByTarget finds an HPA that scales the given workload (e.g., Deployment)
func (hd *HPADiscovery) GetHPAByTarget(kind, name string) (*HPAInfo, bool) {
	for _, hpa := range hd.hpas {
		if hpa.TargetKind == kind && hpa.TargetName == name {
			return &hpa, true
		}
	}
	return nil, false
}

// GetHPAByName returns an HPA by its name
func (hd *HPADiscovery) GetHPAByName(name string) (*HPAInfo, bool) {
	hpa, ok := hd.hpas[name]
	if !ok {
		return nil, false
	}
	return &hpa, true
}
