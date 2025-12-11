package metric

import (
	"errors"
	"time"

	"github.com/lazerion/scale-sniff/internal/discovery"
)

type SampleType string

const (
	CPU      SampleType = "cpu"
	PodCount SampleType = "pod_count"
)

type SampleValue struct {
	TimeStamp float64
	Value     string
}

type Analysis struct {
	Ineffective    *bool  `json:"ineffective"` // nil = not decisive
	Reason         string `json:"reason"`
	Recommendation string `json:"recommendation"`
}

type QueryContext struct {
	ServiceInfo         discovery.ServiceInfo
	HPAInfo             discovery.HPAInfo
	WorkloadInfo        discovery.WorkloadInfo
	Duration            time.Duration
	Step                time.Duration
	RangeVectorDuration time.Duration // for rate()[<this>] — e.g., 2m
	SampleTypes         []SampleType
	Queries             map[SampleType]string
	Samples             map[SampleType][]SampleValue
	Analysis            Analysis
}

// Validate ensures all required fields are set and consistent
// Validate ensures the context is ready for batch querying
func (qc *QueryContext) Validate() error {
	if qc.ServiceInfo.Namespace == "" {
		return errors.New("namespace is required")
	}
	if qc.ServiceInfo.Selector == nil || len(qc.ServiceInfo.Selector) == 0 {
		return errors.New("selector is required")
	}
	if qc.RangeVectorDuration <= 0 {
		return errors.New("rangeVectorDuration must be positive")
	}
	if qc.Duration <= 0 {
		return errors.New("duration must be positive")
	}
	if qc.Step <= 0 {
		return errors.New("step must be positive")
	}
	if qc.Duration < qc.Step {
		return errors.New("duration must be >= step")
	}
	if len(qc.Queries) == 0 {
		return errors.New("at least one metric query is required")
	}

	// Validate all metric types in Queries
	for mt := range qc.Queries {
		switch mt {
		case CPU, PodCount:
			continue
		default:
			return errors.New("unsupported metric type: " + string(mt))
		}
	}

	return nil
}
