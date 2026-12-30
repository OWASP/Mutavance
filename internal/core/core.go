// Package core runs every mutation through an engine and scores the result.
package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/OWASP/Mutavance/internal/engine"
)

type Outcome struct {
	engine.Mutation
	Status   string   `json:"status"`
	KilledBy []string `json:"killed_by,omitempty"`
	Reason   string   `json:"reason,omitempty"`
}

type Report struct {
	Tests    []string  `json:"tests"` // tests that passed on the unmodified policies
	Total    int       `json:"total"`
	Killed   int       `json:"killed"`
	Survived int       `json:"survived"`
	Invalid  int       `json:"invalid"`
	TimedOut int       `json:"timed_out"` // hit --timeout; not scored, like invalid
	Score    float64   `json:"score"`     // killed / (killed + survived), as a percentage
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
	began := time.Now()
	log.Info("running baseline tests")
	tests, err := p.Baseline(ctx)
	if err != nil {
		log.Error("baseline failed", "err", err)
		return nil, err
	}
	took := time.Since(began)
	log.Info("baseline passed", "tests", len(tests), "took", took.Round(time.Millisecond))
	// If the unmodified policies already need longer than the timeout, every
	// mutant would time out and nothing would be measured.
	if took >= opts.Timeout {
		return nil, fmt.Errorf("the tests take %s on the unmodified policies, longer than the %s timeout; raise --timeout",
			took.Round(time.Millisecond), opts.Timeout)
	}
	for _, t := range tests {
		log.Info("baseline test passed", "test", t)
	}
	muts := p.Mutations()
	out := make([]Outcome, len(muts))
	perFile := map[string]int{}
	perOp := map[string]int{}
	for _, m := range muts {
		perFile[m.File]++
		perOp[m.Operator]++
	}
	for f, n := range perFile {
		log.Info("mutation sites", "file", f, "count", n)
	}
	for op, n := range perOp {
		log.Info("mutation operator", "operator", op, "count", n)
	}
	log.Info("generated mutants", "count", len(muts), "workers", max(opts.Workers, 1), "timeout", opts.Timeout)
	var done atomic.Int64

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
				res, err := p.Run(mctx, muts[i])
				timedOut := errors.Is(mctx.Err(), context.DeadlineExceeded)
				cancel()
				if err != nil {
					res.Status = engine.Invalid
					if res.Reason == "" {
						res.Reason = err.Error()
					}
					log.Warn("mutant invalid", "file", muts[i].File, "line", muts[i].Line, "desc", muts[i].Desc, "err", err)
				}
				out[i] = Outcome{Mutation: muts[i], Status: res.Status.String(), KilledBy: res.KilledBy, Reason: res.Reason}
				if timedOut && res.Status == engine.Killed {
					// Rego always terminates, so running out of time says the
					// timeout was too tight, not that a test caught the change.
					out[i].Status = "timeout"
					out[i].KilledBy = nil
				}
				log.Info("mutant done", "done", done.Add(1), "of", len(muts), "status", out[i].Status,
					"operator", muts[i].Operator, "file", muts[i].File, "line", muts[i].Line, "desc", muts[i].Desc,
					"killed_by", strings.Join(out[i].KilledBy, ","), "reason", out[i].Reason,
					"took", time.Since(start).Round(time.Millisecond))
				if out[i].Status == "survived" {
					log.Warn("mutant survived: no test failed", "file", muts[i].File, "line", muts[i].Line, "desc", muts[i].Desc)
				}
			}
		}()
	}
	for i := range muts {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	r := &Report{Tests: tests, Total: len(out), Outcomes: out}
	for _, o := range out {
		switch o.Status {
		case "killed":
			r.Killed++
		case "timeout":
			r.TimedOut++
		case "survived":
			r.Survived++
		default:
			r.Invalid++
		}
	}
	if n := r.Killed + r.Survived; n > 0 {
		r.Score = 100 * float64(r.Killed) / float64(n)
	}
	kills := map[string]int{}
	for _, o := range out {
		for _, t := range o.KilledBy {
			kills[t]++
		}
	}
	for _, t := range tests {
		if kills[t] == 0 {
			log.Warn("test killed no mutants", "test", t)
		} else {
			log.Info("test kill count", "test", t, "killed", kills[t])
		}
	}
	log.Info("run complete", "total", r.Total, "killed", r.Killed, "timed_out", r.TimedOut, "survived", r.Survived, "invalid", r.Invalid,
		"score", fmt.Sprintf("%.0f%%", r.Score), "took", time.Since(began).Round(time.Millisecond))
	return r, nil
}
