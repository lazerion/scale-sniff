package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/lazerion/scale-sniff/internal/service"
)

type Runner struct {
	fe service.FlowInterface
	fp service.FlowParameters
}

func NewRunner(fe service.FlowInterface, fp service.FlowParameters) *Runner {
	return &Runner{
		fe: fe,
		fp: fp,
	}
}

func (r *Runner) Run() {
	run(r.fe, r.fp)
}

func run(flowEngine service.FlowInterface, params service.FlowParameters) {
	progressChan := make(chan service.ProgressMessage)
	resultChan := make(chan service.ResultMessage)

	go flowEngine.RunAsync(context.Background(), params, progressChan, resultChan)

	results := make(map[string]service.ResultMessage)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for prog := range progressChan {
			if prog.Error != "" {
				fmt.Printf("⚠️ %s: %s (%s)\n", prog.ServiceName, prog.Status, prog.Error)
			} else {
				fmt.Printf("⏳ %s: %s\n", prog.ServiceName, prog.Status)
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for res := range resultChan {
			results[res.ServiceName] = res
		}
	}()

	wg.Wait()

	if len(results) == 0 {
		return
	}
	// Print final report
	fmt.Println("\n📊 Final Report:")
	for svc, res := range results {
		if res.Analysis.Ineffective == nil {
			fmt.Printf("❓ %s: Inconclusive — %s\n", svc, res.Analysis.Reason)
		} else if *res.Analysis.Ineffective {
			fmt.Printf("🚨 %s: INEFFECTIVE — %s\n", svc, res.Analysis.Reason)
			fmt.Printf("💡 Recommendation: %s\n", res.Analysis.Recommendation)
		} else {
			fmt.Printf("✅ %s: Efficient\n", svc)
		}
	}
}
