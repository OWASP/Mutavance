// Package core runs every mutation through an engine and scores the result.
package core

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/cvas22/policy-mutation-test/internal/engine"
)

type Outcome struct {
	engine.Mutation
	Status string `json:"status"`
}

type Report struct {
	Total    int       `json:"total"`
	Killed   int       `json:"killed"`
	Survived int       `json:"survived"`
	Invalid  int       `json:"invalid"`
	Score    float64   `json:"score"` // killed / (killed + survived), as a percentage
	Outcomes []Outcome `json:"outcomes"`
}

// Options controls how mutants are run.
type Options struct {
	Workers int
	Timeout time.Duration
	Logger  *slog.Logger // optional; nil discards logs
}

func Run(ctx context.Context, p engine.Project, opts Options) (*Report, error) {
	log := opts.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	log.Info("running baseline tests")
	if err := p.Baseline(ctx); err != nil {
		return nil, err
	}
	muts := p.Mutations()
	out := make([]Outcome, len(muts))
	log.Info("generated mutants", "count", len(muts), "workers", max(opts.Workers, 1), "timeout", opts.Timeout)

	workers := max(opts.Workers, 1)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				start := time.Now()
				mctx, cancel := context.WithTimeout(ctx, opts.Timeout)
				st, err := p.Run(mctx, muts[i])
				cancel()
				if err != nil {
					st = engine.Invalid
					log.Warn("mutant invalid", "file", muts[i].File, "line", muts[i].Line, "desc", muts[i].Desc, "err", err)
				}
				out[i] = Outcome{Mutation: muts[i], Status: st.String()}
				log.Info("mutant done", "n", i+1, "of", len(muts), "status", out[i].Status,
					"file", muts[i].File, "line", muts[i].Line, "desc", muts[i].Desc, "took", time.Since(start).Round(time.Millisecond))
			}
		}()
	}
	for i := range muts {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	r := &Report{Total: len(out), Outcomes: out}
	for _, o := range out {
		switch o.Status {
		case "killed":
			r.Killed++
		case "survived":
			r.Survived++
		default:
			r.Invalid++
		}
	}
	if n := r.Killed + r.Survived; n > 0 {
		r.Score = 100 * float64(r.Killed) / float64(n)
	}
	return r, nil
}
