package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/cvas22/policy-mutation-test/internal/core"
	"github.com/cvas22/policy-mutation-test/internal/engine"
	"github.com/cvas22/policy-mutation-test/internal/engine/opa"
)

var engines = map[string]engine.Engine{
	"opa": opa.Engine{},
}

func main() {
	if len(os.Args) < 3 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, "usage: policy-mutation-test run <policy-dir> [--engine opa] [--format text|json] [--min-score N] [--workers N] [--timeout 30s] [--verbose]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	eng := fs.String("engine", "opa", "policy engine")
	format := fs.String("format", "text", "text or json")
	minScore := fs.Float64("min-score", 0, "exit 1 if the mutation score is below this percentage")
	workers := fs.Int("workers", runtime.NumCPU(), "parallel mutants")
	timeout := fs.Duration("timeout", 30*time.Second, "per-mutant timeout")
	verbose := fs.Bool("verbose", false, "log progress to stderr")
	dir := os.Args[2]
	if err := fs.Parse(os.Args[3:]); err != nil {
		os.Exit(2)
	}

	e, ok := engines[*eng]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown engine %q\n", *eng)
		os.Exit(2)
	}
	var logger *slog.Logger
	if *verbose {
		logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
		logger.Info("starting", "engine", *eng, "dir", dir, "format", *format, "min-score", *minScore)
	}
	p, err := e.Load(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	r, err := core.Run(context.Background(), p, core.Options{Workers: *workers, Timeout: *timeout, Logger: logger})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}

	if *format == "json" {
		if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
	} else {
		fmt.Printf("Mutants: %d   Killed: %d   Survived: %d   Invalid: %d\nScore: %.0f%%\n",
			r.Total, r.Killed, r.Survived, r.Invalid, r.Score)
		if r.Survived > 0 {
			fmt.Println("\nSurvivors (no test failed):")
			for _, o := range r.Outcomes {
				if o.Status == "survived" {
					fmt.Printf("  %s:%d  %s\n", o.File, o.Line, o.Desc)
				}
			}
		}
	}
	if r.Score < *minScore {
		os.Exit(1)
	}
}
