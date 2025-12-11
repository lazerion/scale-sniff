package discovery

import (
	"context"
	"fmt"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type ServiceInfo struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Type      v1.ServiceType    `json:"type"`
	ClusterIP string            `json:"clusterIP"`
	Ports     []v1.ServicePort  `json:"ports"`
	Selector  map[string]string `json:"selector"` // <-- THIS is for Prometheus
}
type ServiceDiscovery struct {
	clientSet kubernetes.Interface
	services  map[string]ServiceInfo
}

func NewServiceDiscovery(clientSet kubernetes.Interface) *ServiceDiscovery {
	return &ServiceDiscovery{
		clientSet: clientSet,
	}
}

// Discover fetches all services in the configured namespace and stores them in-memory
func (sd *ServiceDiscovery) Discover(ctx context.Context, namespace string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	services, err := sd.clientSet.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("error listing services: %v", err)
	}
	sd.services = make(map[string]ServiceInfo)
	for _, service := range services.Items {
		sd.services[service.Name] = ServiceInfo{
			Name:      service.Name,
			Namespace: service.Namespace,
			Type:      service.Spec.Type,
			ClusterIP: service.Spec.ClusterIP,
			Ports:     service.Spec.Ports,
			Selector:  service.Spec.Selector, // <-- critical!
		}
	}
	return nil
}

func (sd *ServiceDiscovery) GetServices() map[string]ServiceInfo {
	services := make(map[string]ServiceInfo)
	for k, v := range sd.services {
		services[k] = v
	}
	return services
}

func (sd *ServiceDiscovery) GetService(serviceName string) (ServiceInfo, bool) {
	svc, ok := sd.services[serviceName]
	return svc, ok
}

// ServiceNames returns a slice of all discovered service names
func (sd *ServiceDiscovery) ServiceNames() []string {
	names := make([]string, 0, len(sd.services))
	for name := range sd.services {
		names = append(names, name)
	}
	return names
}
