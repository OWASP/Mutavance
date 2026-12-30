package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/OWASP/Mutavance/internal/core"
	"github.com/OWASP/Mutavance/internal/engine"
	"github.com/OWASP/Mutavance/internal/engine/opa"
)

// version is set at release time with -ldflags "-X main.version=...".
var version string

var engines = map[string]engine.Engine{
	"opa": opa.Engine{},
}

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println("mutavance", versionString())
		return
	}
	if len(os.Args) < 3 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, "usage: mutavance version | mutavance run <policy-dir> [--engine opa] [--format text|json] [--min-score N] [--workers N] [--timeout 30s] [--verbose] [--details]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	eng := fs.String("engine", "opa", "policy engine")
	format := fs.String("format", "text", "text or json")
	minScore := fs.Float64("min-score", 0, "exit 1 if the mutation score is below this percentage")
	workers := fs.Int("workers", runtime.NumCPU(), "parallel mutants")
	timeout := fs.Duration("timeout", 30*time.Second, "per-mutant timeout")
	verbose := fs.Bool("verbose", false, "log progress to stderr")
	details := fs.Bool("details", false, "list the tests that ran and the reason for every mutant (text format)")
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
	} else if *details {
		printDetails(r)
	} else {
		fmt.Printf("Mutants: %d   Killed: %d   Survived: %d   Invalid: %d\nScore: %.0f%%\n",
			r.Total, r.Killed, r.Survived, r.Invalid, r.Score)
		printTimedOut(r)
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

// printDetails writes the full text report: the tests that ran on the
// unmodified policies, then every mutant grouped by outcome with the reason.
func printDetails(r *core.Report) {
	fmt.Printf("Tests run on the unmodified policies (%d, all passing):\n", len(r.Tests))
	for _, t := range r.Tests {
		fmt.Println("  " + t)
	}
	fmt.Printf("\nMutants: %d   Killed: %d   Survived: %d   Invalid: %d\nScore: %.0f%%\n",
		r.Total, r.Killed, r.Survived, r.Invalid, r.Score)
	printTimedOut(r)
	for _, g := range []struct{ status, title string }{
		{"killed", "Killed (a test noticed the change)"},
		{"survived", "Survived (no test failed: missing or weak test)"},
		{"invalid", "Invalid (could not be run, not scored)"},
		{"timeout", "Timed out (not scored, raise --timeout)"},
	} {
		first := true
		for _, o := range r.Outcomes {
			if o.Status != g.status {
				continue
			}
			if first {
				fmt.Printf("\n%s:\n", g.title)
				first = false
			}
			fmt.Printf("  %s:%d  %s [%s]\n", o.File, o.Line, o.Desc, o.Operator)
			if len(o.KilledBy) > 0 {
				fmt.Printf("      failed tests: %s\n", strings.Join(o.KilledBy, ", "))
			}
			if o.Reason != "" {
				fmt.Printf("      %s\n", o.Reason)
			}
		}
	}
}

// versionString returns the release version, the module version for
// go install builds, or "dev" for local builds.
func versionString() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

// printTimedOut warns about mutants that hit --timeout. They are left out of
// the score, so a timeout that is too tight can't make weak tests look good.
func printTimedOut(r *core.Report) {
	if r.TimedOut > 0 {
		fmt.Printf("Timed out: %d (not scored; raise --timeout)\n", r.TimedOut)
	}
}
