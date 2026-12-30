package main

import (
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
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

const usage = "usage: mutavance version | mutavance run <policy-dir> [--engine opa] [--format text|json] [--min-score N] [--workers N] [--timeout 30s] [--verbose] [--details]"

// runFlags holds the parsed arguments of the run command.
type runFlags struct {
	dir      string
	engine   string
	format   string
	minScore float64
	workers  int
	timeout  time.Duration
	verbose  bool
	details  bool
}

// parseRun parses the arguments after "run". Flags may come before or after
// the policy directory.
func parseRun(args []string) (runFlags, error) {
	var f runFlags
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&f.engine, "engine", "opa", "policy engine")
	fs.StringVar(&f.format, "format", "text", "text or json")
	fs.Float64Var(&f.minScore, "min-score", 0, "exit 1 if the mutation score is below this percentage")
	fs.IntVar(&f.workers, "workers", runtime.NumCPU(), "parallel mutants")
	fs.DurationVar(&f.timeout, "timeout", 30*time.Second, "per-mutant timeout")
	fs.BoolVar(&f.verbose, "verbose", false, "log progress to stderr")
	fs.BoolVar(&f.details, "details", false, "list the tests that ran and the reason for every mutant (text format)")

	// flag stops at the first non-flag argument, so parse again after each one.
	var dirs []string
	for {
		if err := fs.Parse(args); err != nil {
			return f, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		dirs = append(dirs, args[0])
		args = args[1:]
	}
	if len(dirs) != 1 {
		return f, fmt.Errorf("expected one policy directory, got %d", len(dirs))
	}
	f.dir = dirs[0]
	if f.format != "text" && f.format != "json" {
		return f, fmt.Errorf("unknown format %q, want text or json", f.format)
	}
	if _, ok := engines[f.engine]; !ok {
		return f, fmt.Errorf("unknown engine %q", f.engine)
	}
	return f, nil
}

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println("mutavance", versionString())
		return
	}
	if len(os.Args) < 2 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	f, err := parseRun(os.Args[2:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	e := engines[f.engine]
	var logger *slog.Logger
	if f.verbose {
		logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
		logger.Info("starting", "engine", f.engine, "dir", f.dir, "format", f.format, "min-score", f.minScore)
	}
	p, err := e.Load(f.dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	r, err := core.Run(context.Background(), p, core.Options{Workers: f.workers, Timeout: f.timeout, Logger: logger})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}

	if f.format == "json" {
		if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
	} else if f.details {
		printDetails(r)
	} else {
		fmt.Printf("Mutants: %d   Killed: %d   Survived: %d   Invalid: %d\nScore: %.0f%%\n",
			r.Total, r.Killed, r.Survived, r.Invalid, r.Score)
		printTimedOut(r)
		if r.Survived > 0 {
			fmt.Println("\nSurvivors (no test failed):")
			for _, o := range byLocation(r.Outcomes) {
				if o.Status == "survived" {
					fmt.Printf("  %s:%d  %s\n", o.File, o.Line, o.Desc)
				}
			}
		}
	}
	if r.Score < f.minScore {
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
		for _, o := range byLocation(r.Outcomes) {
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

// byLocation returns the outcomes sorted by file and line, for the text
// report. The JSON report keeps mutation-site order.
func byLocation(out []core.Outcome) []core.Outcome {
	sorted := slices.Clone(out)
	slices.SortStableFunc(sorted, func(a, b core.Outcome) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return sorted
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
