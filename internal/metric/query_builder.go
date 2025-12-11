package metric

import (
	"fmt"
	"strings"
	"time"
)

type QueryBuilder struct{}

func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{}
}

// Build populates qc.Queries for all requested metric types
// container CPU metrics (cAdvisor)
// pod readiness metrics (kube-state-metrics)
func (qb *QueryBuilder) Build(qc *QueryContext) error {
	if err := qc.Validate(); err != nil {
		return fmt.Errorf("invalid query context: %w", err)
	}

	// Helper: format duration for PromQL (e.g., 120s → "2m", 90s → "90s")
	formatDuration := func(d time.Duration) string {
		if d%time.Minute == 0 {
			return fmt.Sprintf("%dm", d/time.Minute)
		}
		return fmt.Sprintf("%ds", d/time.Second)
	}

	// Build label matcher from service selector
	selector := qc.ServiceInfo.Selector
	namespace := qc.ServiceInfo.Namespace
	if selector == nil || len(selector) == 0 {
		return fmt.Errorf("service selector is empty")
	}

	appValue, ok := selector["app"]
	if !ok {
		return fmt.Errorf(`selector must contain key: app`)
	}
	if appValue == "" {
		return fmt.Errorf(`selector app=<name> cannot be empty`)
	}

	podRegex := fmt.Sprintf(`%s-.*`, appValue)

	buildLabelMatcher := func(extraLabels ...string) string {
		labels := []string{
			fmt.Sprintf(`namespace="%s"`, namespace),
			fmt.Sprintf(`pod=~"%s"`, podRegex),
		}
		labels = append(labels, extraLabels...)
		return strings.Join(labels, ",")
	}

	// Generate query for each metric type in qc.Queries
	for metricType := range qc.Queries {
		switch metricType {
		case CPU:
			// CPU usage in cores (sum across containers, exclude pause containers)
			matcher := buildLabelMatcher(`container!=""`, `container!="POD"`)
			rangeVec := formatDuration(qc.RangeVectorDuration)
			qc.Queries[metricType] = fmt.Sprintf(
				`sum by (pod) (rate(container_cpu_usage_seconds_total{%s}[%s]))`,
				matcher, rangeVec,
			)

		case PodCount:
			// Active ready pod count (requires kube-state-metrics)
			matcher := buildLabelMatcher()
			qc.Queries[metricType] = fmt.Sprintf(
				`count by (namespace) (kube_pod_status_ready{%s} == 1)`,
				matcher,
			)

		default:
			return fmt.Errorf("unsupported metric type in batch build: %s", metricType)
		}
	}

	return nil
}
