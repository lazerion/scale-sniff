package discovery

import (
	"context"
	"reflect"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestServiceDiscovery_Discover(t *testing.T) {
	// Setup test services
	testNamespace := "test-ns"
	svc1 := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "web",
			Namespace: testNamespace,
		},
		Spec: v1.ServiceSpec{
			Type:      v1.ServiceTypeClusterIP,
			ClusterIP: "10.0.0.1",
			Ports: []v1.ServicePort{
				{Port: 80, Protocol: v1.ProtocolTCP},
				{Port: 443, Protocol: v1.ProtocolTCP},
			},
			Selector: map[string]string{"app": "web", "tier": "frontend"},
		},
	}

	svc2 := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "cache",
			Namespace: testNamespace,
		},
		Spec: v1.ServiceSpec{
			Type:      v1.ServiceTypeClusterIP,
			ClusterIP: "10.0.0.2",
			Ports: []v1.ServicePort{
				{Port: 6379, Protocol: v1.ProtocolTCP},
			},
			Selector: map[string]string{"app": "redis", "tier": "cache"},
		},
	}

	// Services in another namespace (should be ignored)
	svcOtherNS := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "db",
			Namespace: "other-ns",
		},
		Spec: v1.ServiceSpec{
			Type:      v1.ServiceTypeClusterIP,
			ClusterIP: "10.0.0.3",
		},
	}

	// Create fake client with test services
	fakeClient := fake.NewClientset(svc1, svc2, svcOtherNS)

	// Initialize ServiceDiscovery
	sd := NewServiceDiscovery(fakeClient)

	// Run discovery
	err := sd.Discover(context.Background(), testNamespace)
	if err != nil {
		t.Fatalf("Discover() failed: %v", err)
	}

	// Verify discovered services
	services := sd.GetServices()
	if len(services) != 2 {
		t.Fatalf("Expected 2 services, got %d", len(services))
	}

	// Check web service
	web, ok := services["web"]
	if !ok {
		t.Fatal("Service 'web' not found")
	}
	if web.Namespace != testNamespace {
		t.Errorf("Expected namespace %s, got %s", testNamespace, web.Namespace)
	}
	if web.Type != v1.ServiceTypeClusterIP {
		t.Errorf("Expected type ClusterIP, got %s", web.Type)
	}
	if web.ClusterIP != "10.0.0.1" {
		t.Errorf("Expected ClusterIP 10.0.0.1, got %s", web.ClusterIP)
	}
	if len(web.Ports) != 2 {
		t.Errorf("Expected 2 ports, got %d", len(web.Ports))
	}
	if !reflect.DeepEqual(web.Selector, map[string]string{"app": "web", "tier": "frontend"}) {
		t.Errorf("Labels mismatch: expected %+v, got %+v", map[string]string{"app": "web", "tier": "frontend"}, web.Selector)
	}

	// Check cache service
	cache, ok := services["cache"]
	if !ok {
		t.Fatal("Service 'cache' not found")
	}
	if cache.ClusterIP != "10.0.0.2" {
		t.Errorf("Expected ClusterIP 10.0.0.2, got %s", cache.ClusterIP)
	}
	if len(cache.Ports) != 1 || cache.Ports[0].Port != 6379 {
		t.Errorf("Unexpected cache ports: %+v", cache.Ports)
	}

	// Verify service names list
	names := sd.ServiceNames()
	expectedNames := []string{"web", "cache"}
	if len(names) != 2 {
		t.Fatalf("Expected 2 service names, got %d", len(names))
	}
	for _, name := range expectedNames {
		found := false
		for _, n := range names {
			if n == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Service name %s missing from ServiceNames()", name)
		}
	}
}

func TestServiceDiscovery_GetService(t *testing.T) {
	fakeClient := fake.NewClientset(
		&v1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"},
			Spec: v1.ServiceSpec{
				Type:      v1.ServiceTypeLoadBalancer,
				ClusterIP: "10.0.0.10",
			},
		},
	)

	sd := NewServiceDiscovery(fakeClient)
	err := sd.Discover(context.Background(), "default")
	if err != nil {
		t.Fatalf("Discover() failed: %v", err)
	}

	// Test found service
	svc, ok := sd.GetService("api")
	if !ok {
		t.Fatal("Expected to find service 'api'")
	}
	if svc.Name != "api" || svc.ClusterIP != "10.0.0.10" {
		t.Errorf("Unexpected service data: %+v", svc)
	}

	// Test missing service
	_, ok = sd.GetService("nonexistent")
	if ok {
		t.Error("Expected GetService('nonexistent') to return ok=false")
	}
}

func TestServiceDiscovery_EmptyNamespace(t *testing.T) {
	fakeClient := fake.NewClientset()
	sd := NewServiceDiscovery(fakeClient)

	err := sd.Discover(context.Background(), "empty-ns")
	if err != nil {
		t.Fatalf("Discover() failed on empty namespace: %v", err)
	}

	services := sd.GetServices()
	if len(services) != 0 {
		t.Errorf("Expected 0 services in empty namespace, got %d", len(services))
	}
}
