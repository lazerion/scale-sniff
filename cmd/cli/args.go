package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/lazerion/scale-sniff/internal/config"
	"github.com/lazerion/scale-sniff/internal/service"
)

type Parser struct {
}

func (p *Parser) parse() (service.FlowParameters, config.CLIOverrides) {
	fs := flag.NewFlagSet("scale-sniff", flag.ExitOnError)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Options:")
		fs.PrintDefaults()
	}

	namespace := fs.String("namespace", "default", "Kubernetes namespace")
	duration := fs.String("duration", "24h", "Analysis window")
	step := fs.String("step", "5m", "Sample resolution")
	rangeVec := fs.String("range-vector", "5m", "Rate range vector")
	promURL := fs.String("prometheus-base-url", "", "Prometheus base URL")
	hfModel := fs.String("hf-model", "google/gemma-2-2b-it", "HuggingFace model override")
	hfURL := fs.String("hf-url", "https://router.huggingface.co/v1/chat/completions", "HuggingFace API URL")
	hfToken := fs.String("hf-token", "", "HuggingFace API token")
	confPath := fs.String("config-path", "./internal/config", "Configuration file path (config.yaml should be under that!)")

	help := fs.Bool("help", false, "Show help")
	h := fs.Bool("h", false, "Show help")

	err := fs.Parse(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}

	if *help || *h {
		fs.Usage()
		os.Exit(0)
	}

	// Validate or process flags
	dur, err := time.ParseDuration(*duration)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid -duration: %v\n", err)
		fs.Usage()
		os.Exit(2)
	}

	stp, err := time.ParseDuration(*step)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid -step: %v\n", err)
		fs.Usage()
		os.Exit(2)
	}

	rv, err := time.ParseDuration(*rangeVec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid -range-vector: %v\n", err)
		fs.Usage()
		os.Exit(2)
	}

	params := service.FlowParameters{
		Namespace:      *namespace,
		Duration:       dur,
		Step:           stp,
		RangeVectorDur: rv,
	}

	overrides := config.CLIOverrides{
		HFURL:             *hfURL,
		HFToken:           *hfToken,
		HFModel:           *hfModel,
		PrometheusBaseURL: *promURL,
		ConfigPath:        *confPath,
	}
	return params, overrides
}
