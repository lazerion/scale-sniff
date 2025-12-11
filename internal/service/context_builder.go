package service

import (
	"context"
	"time"

	"github.com/emicklei/go-restful/v3/log"
	"github.com/lazerion/scale-sniff/internal/discovery"
	"github.com/lazerion/scale-sniff/internal/metric"
	"k8s.io/client-go/kubernetes"
)

type ContextBuilder struct {
	clientSet      kubernetes.Interface
	duration       time.Duration
	step           time.Duration
	rangeVectorDur time.Duration
	sampleTypes    []metric.SampleType
}

func newContextBuilder(clientSet kubernetes.Interface) *ContextBuilder {
	return &ContextBuilder{
		clientSet: clientSet,
	}
}

func (cb *ContextBuilder) withTimeConfig(
	duration, step, rangeVectorDur time.Duration,
) *ContextBuilder {
	cb.duration = duration
	cb.step = step
	cb.rangeVectorDur = rangeVectorDur
	return cb
}

func (cb *ContextBuilder) withSampleTypes(types []metric.SampleType) *ContextBuilder {
	cb.sampleTypes = types
	return cb
}

func (cb *ContextBuilder) build(ctx context.Context, namespace string) (map[string]*metric.QueryContext, error) {
	serviceDiscovery := discovery.NewServiceDiscovery(cb.clientSet)
	hpaDiscovery := discovery.NewHPADiscovery(cb.clientSet)
	err := serviceDiscovery.Discover(ctx, namespace)
	if err != nil {
		return nil, err
	}
	err = hpaDiscovery.Discover(ctx, namespace)
	if err != nil {
		return nil, err
	}
	services := serviceDiscovery.GetServices()
	contexts := make(map[string]*metric.QueryContext)
	wd := discovery.NewWorkloadDiscovery(cb.clientSet)
	for name, svc := range services {
		if svc.Selector == nil || len(svc.Selector) == 0 {
			continue // skip headless/external services
		}
		// 1. Get WorkloadInfo
		workload, err := wd.FindWorkloadByPodSelector(ctx, namespace, svc.Selector)
		if err != nil {
			log.Printf("Failed to find workload by pod selector: %v", err)
			continue
		}
		if workload == nil {
			log.Printf("Skipping service %s: no workload found", name)
			continue
		}
		// 2. Get HPAInfo (optional)
		var hpa discovery.HPAInfo
		foundHPA := false
		if h, ok := hpaDiscovery.GetHPAByTarget(workload.Kind, workload.Name); ok {
			hpa = *h
			foundHPA = true
			hpa.Exists = true
		}
		if !foundHPA {
			hpa = discovery.HPAInfo{
				Namespace:   svc.Namespace,
				MinReplicas: 1,
				MaxReplicas: 1,
				Exists:      false,
				// TargetCPUUtilization remains nil
			}
		}

		// 4. Create QueryContext
		qc := &metric.QueryContext{
			ServiceInfo:         svc,
			HPAInfo:             hpa,
			WorkloadInfo:        *workload, // safe since we checked err
			Duration:            cb.duration,
			Step:                cb.step,
			RangeVectorDuration: cb.rangeVectorDur,
			SampleTypes:         cb.sampleTypes,
			Queries:             make(map[metric.SampleType]string),
			Samples:             make(map[metric.SampleType][]metric.SampleValue),
		}

		// Initialize empty queries for requested types
		for _, st := range cb.sampleTypes {
			qc.Queries[st] = ""
		}
		contexts[name] = qc
	}
	return contexts, nil
}
