package main

import (
	"os"
	"testing"
	"time"

	"github.com/lazerion/scale-sniff/internal/config"
)

func TestParserParse(t *testing.T) {
	// Save and restore original args
	origArgs := os.Args
	defer func() { os.Args = origArgs }()

	os.Args = []string{
		"scale-sniff",
		"-namespace", "custom-ns",
		"-duration", "48h",
		"-step", "10m",
		"-range-vector", "15m",
		"-prometheus-base-url", "http://prom.test",
		"-hf-model", "mistral-7b",
		"-hf-url", "http://hf.test",
		"-hf-token", "secret123",
		"-config-path", "/etc/scale-sniff",
	}

	p := &Parser{}
	params, overrides := p.parse()

	// -------- Validate FlowParameters --------
	if params.Namespace != "custom-ns" {
		t.Errorf("expected namespace=custom-ns, got=%s", params.Namespace)
	}

	if params.Duration != 48*time.Hour {
		t.Errorf("expected duration=48h, got=%v", params.Duration)
	}

	if params.Step != 10*time.Minute {
		t.Errorf("expected step=10m, got=%v", params.Step)
	}

	if params.RangeVectorDur != 15*time.Minute {
		t.Errorf("expected range-vector=15m, got=%v", params.RangeVectorDur)
	}

	// -------- Validate CLIOverrides --------
	expectedOverrides := config.CLIOverrides{
		PrometheusBaseURL: "http://prom.test",
		HFModel:           "mistral-7b",
		HFURL:             "http://hf.test",
		HFToken:           "secret123",
		ConfigPath:        "/etc/scale-sniff",
	}

	if overrides != expectedOverrides {
		t.Errorf("expected overrides=%+v, got=%+v", expectedOverrides, overrides)
	}
}
