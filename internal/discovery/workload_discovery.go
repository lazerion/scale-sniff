package discovery

import (
	"context"
	"fmt"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
)

// WorkloadInfo represents a scalable workload (Deployment, etc.)
type WorkloadInfo struct {
	Name            string            `json:"name"`
	Namespace       string            `json:"namespace"`
	Kind            string            `json:"kind"`
	PodSelector     map[string]string `json:"pod_selector"`
	CPURequestMilli int64             `json:"cpu_request_milli"` // e.g., 500 = 500m
	CPULimitMilli   int64             `json:"cpu_limit_milli"`   // e.g., 1000 = 1000m
	MemoryRequest   int64             `json:"memory_request_bytes"`
	MemoryLimit     int64             `json:"memory_limit_bytes"`
	ContainerName   string            `json:"container_name"` // first container
}

type WorkloadDiscovery struct {
	clientSet kubernetes.Interface
}

func NewWorkloadDiscovery(clientSet kubernetes.Interface) *WorkloadDiscovery {
	return &WorkloadDiscovery{
		clientSet: clientSet,
	}
}

// FindWorkloadByPodSelector finds a workload whose **pod selector** matches the given pod labels.
// podSelector: the labels you want pods to have (e.g., from Service.Spec.Selector)
func (wd *WorkloadDiscovery) FindWorkloadByPodSelector(ctx context.Context, namespace string, podSelector map[string]string) (*WorkloadInfo, error) {
	if len(podSelector) == 0 {
		return nil, fmt.Errorf("empty pod selector")
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Check Deployments
	deployments, err := wd.clientSet.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list deployments: %w", err)
	}
	for _, dep := range deployments.Items {
		// Get the deployment's pod selector
		depPodSelector := labels.Set(dep.Spec.Selector.MatchLabels).AsSelector()
		// Does this deployment produce pods that match our desired labels?
		if depPodSelector.Matches(labels.Set(podSelector)) {
			return wd.extractFromPodTemplate("Deployment", dep.Name, dep.Namespace, dep.Spec.Template.Spec), nil
		}
	}

	// Check ReplicaSets
	replicaSets, err := wd.clientSet.AppsV1().ReplicaSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list replicaSets: %w", err)
	}
	for _, rs := range replicaSets.Items {
		rsPodSelector := labels.Set(rs.Spec.Selector.MatchLabels).AsSelector()
		if rsPodSelector.Matches(labels.Set(podSelector)) {
			return wd.extractFromPodTemplate("ReplicaSet", rs.Name, rs.Namespace, rs.Spec.Template.Spec), nil
		}
	}

	// Check StatefulSets
	statefulSets, err := wd.clientSet.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list statefulSets: %w", err)
	}
	for _, ss := range statefulSets.Items {
		ssPodSelector := labels.Set(ss.Spec.Selector.MatchLabels).AsSelector()
		if ssPodSelector.Matches(labels.Set(podSelector)) {
			return wd.extractFromPodTemplate("StatefulSet", ss.Name, ss.Namespace, ss.Spec.Template.Spec), nil
		}
	}

	return nil, fmt.Errorf("no workload found for pod selector %+v", podSelector)
}

// extractFromPodTemplate (unchanged)
func (wd *WorkloadDiscovery) extractFromPodTemplate(
	kind, name, namespace string,
	podSpec v1.PodSpec,
) *WorkloadInfo {
	info := &WorkloadInfo{
		Name:          name,
		Namespace:     namespace,
		Kind:          kind,
		PodSelector:   nil, // optional: could store dep.Spec.Selector.MatchLabels
		ContainerName: "",
	}

	if len(podSpec.Containers) == 0 {
		return info
	}

	container := &podSpec.Containers[0]
	info.ContainerName = container.Name

	if req, ok := container.Resources.Requests[v1.ResourceCPU]; ok {
		info.CPURequestMilli = req.MilliValue()
	}
	if lim, ok := container.Resources.Limits[v1.ResourceCPU]; ok {
		info.CPULimitMilli = lim.MilliValue()
	}
	if req, ok := container.Resources.Requests[v1.ResourceMemory]; ok {
		info.MemoryRequest = req.Value()
	}
	if lim, ok := container.Resources.Limits[v1.ResourceMemory]; ok {
		info.MemoryLimit = lim.Value()
	}

	return info
}
