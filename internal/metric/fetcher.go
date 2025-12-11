package metric

import (
	"context"
	"fmt"
	"time"

	"github.com/lazerion/scale-sniff/internal/config"
	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

type Fetcher interface {
	Query(ctx context.Context, qc *QueryContext) error
}

type PrometheusFetcher struct {
	client v1.API
}

func NewFetcher(cfg *config.Config) (Fetcher, error) {
	client, err := api.NewClient(api.Config{
		Address: cfg.Prometheus.BaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("error creating metric client: %w", err)
	}
	return &PrometheusFetcher{
		client: v1.NewAPI(client),
	}, nil
}

// Query executes all queries in qc.Queries and populates qc.Samples
func (pf *PrometheusFetcher) Query(ctx context.Context, qc *QueryContext) error {
	if qc.Samples == nil {
		qc.Samples = make(map[SampleType][]SampleValue)
	}

	end := time.Now()
	start := end.Add(-qc.Duration)
	step := qc.Step

	for metricType, query := range qc.Queries {
		if query == "" {
			return fmt.Errorf("empty query for metric type %s", metricType)
		}

		result, _, err := pf.client.QueryRange(ctx, query, v1.Range{
			Start: start,
			End:   end,
			Step:  step,
		})
		if err != nil {
			return fmt.Errorf("error querying Prometheus for %s: %w", metricType, err)
		}

		var samples []SampleValue
		switch result.Type() {
		case model.ValMatrix:
			matrix := result.(model.Matrix)
			for _, series := range matrix {
				for _, sample := range series.Values {
					timestampSeconds := float64(sample.Timestamp) / 1000.0
					samples = append(samples, SampleValue{
						TimeStamp: timestampSeconds,
						Value:     sample.Value.String(),
					})
				}
			}
		default:
			return fmt.Errorf("unsupported result type %s for metric %s", result.Type(), metricType)
		}
		if len(samples) == 0 {
			return fmt.Errorf("no results for metric type %s", metricType)
		}
		qc.Samples[metricType] = samples
	}

	return nil
}
