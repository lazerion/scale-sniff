package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/lazerion/scale-sniff/internal/analysis"
	"github.com/lazerion/scale-sniff/internal/config"
	"github.com/lazerion/scale-sniff/internal/discovery"
	"github.com/lazerion/scale-sniff/internal/metric"
	"github.com/lazerion/scale-sniff/internal/service"
	"go.uber.org/fx"
)

func main() {
	parser := &Parser{}
	flowParams, overrides := parser.parse()
	app := fx.New(
		fx.NopLogger,
		fx.Supply(
			flowParams, overrides,
		),
		config.Module,
		discovery.Module,
		analysis.Module,
		metric.Module,
		service.Module,
		fx.Provide(NewRunner),
		fx.Invoke(func(r *Runner) {
			r.Run()
		}),
	)
	if err := app.Start(context.Background()); err != nil {
		root := errors.Unwrap(err)
		for errors.Unwrap(root) != nil {
			root = errors.Unwrap(root)
		}

		log.Printf("❌ %v\n", root)
		os.Exit(1)
	}
}
