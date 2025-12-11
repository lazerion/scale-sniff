package main

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lazerion/scale-sniff/internal/metric"
	"github.com/lazerion/scale-sniff/internal/service"
)

type MockFlow struct {
	RunAsyncFunc func(
		ctx context.Context,
		param service.FlowParameters,
		progressChan chan<- service.ProgressMessage,
		resultChan chan<- service.ResultMessage,
	)
}

func (m *MockFlow) RunAsync(
	ctx context.Context,
	params service.FlowParameters,
	progressChan chan<- service.ProgressMessage,
	resultChan chan<- service.ResultMessage,
) {
	if m.RunAsyncFunc != nil {
		m.RunAsyncFunc(ctx, params, progressChan, resultChan)
	}
}

func TestRun_Success(t *testing.T) {
	mf := &MockFlow{
		RunAsyncFunc: func(ctx context.Context, param service.FlowParameters, pCh chan<- service.ProgressMessage, rCh chan<- service.ResultMessage) {
			pCh <- service.ProgressMessage{ServiceName: "web", Status: "fetching"}
			pCh <- service.ProgressMessage{ServiceName: "web", Status: "analyzing"}
			// simulate result
			inEff := true
			rCh <- service.ResultMessage{
				ServiceName: "web",
				Analysis: metric.Analysis{
					Ineffective:    &inEff,
					Reason:         "cpu too low",
					Recommendation: "reduce replicas",
				},
			}

			close(pCh)
			close(rCh)
		},
	}
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Run CLI logic
	params := service.FlowParameters{
		Namespace:      "test",
		Duration:       time.Second,
		Step:           time.Second,
		RangeVectorDur: time.Second,
	}
	run(mf, params)

	// Restore stdout
	w.Close()
	os.Stdout = old

	// Read output
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Verify output contains expected strings
	if !strings.Contains(output, "⏳ web: fetching") {
		t.Errorf("Missing progress message in output")
	}
	if !strings.Contains(output, "🚨 web: INEFFECTIVE") {
		t.Errorf("Missing result in output")
	}
	if !strings.Contains(output, "📊 Final Report:") {
		t.Errorf("Missing final report header")
	}
}

func TestRun_NoServices(t *testing.T) {
	mf := &MockFlow{
		RunAsyncFunc: func(ctx context.Context, params service.FlowParameters, pCh chan<- service.ProgressMessage, rCh chan<- service.ResultMessage) {
			// Simulate "no services found"
			pCh <- service.ProgressMessage{Status: "completed", Error: "No service found"}
			close(pCh)
			close(rCh)
		},
	}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Run CLI logic
	params := service.FlowParameters{
		Namespace:      "test",
		Duration:       time.Second,
		Step:           time.Second,
		RangeVectorDur: time.Second,
	}
	run(mf, params)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	if !strings.Contains(output, "No service found") {
		t.Errorf("Expected 'No service found' in output")
	}
}
