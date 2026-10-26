package opa_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cvas22/policy-mutation-test/internal/core"
	"github.com/cvas22/policy-mutation-test/internal/engine/opa"
)

func run(t *testing.T, dir string) *core.Report {
	t.Helper()
	p, err := opa.Engine{}.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.Run(context.Background(), p, core.Options{Workers: 2, Timeout: 30 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestStrongSuiteKillsEveryMutant(t *testing.T) {
	r := run(t, "../../../testdata/document-access-full-tests")
	if r.Total == 0 || r.Survived != 0 || r.Invalid != 0 {
		t.Fatalf("want all mutants killed, got %+v", r)
	}
}

func TestWeakSuiteLeavesKnownSurvivors(t *testing.T) {
	r := run(t, "../../../testdata/document-access-weak-tests")
	if r.Total != 16 || r.Killed != 4 || r.Survived != 12 {
		t.Fatalf("want 16 total / 4 killed / 12 survived, got %+v", r)
	}
	wantLines := map[int]bool{9: true, 10: true, 11: true, 12: true, 15: true}
	for _, o := range r.Outcomes {
		if o.Status == "survived" && !wantLines[o.Line] {
			t.Errorf("unexpected survivor at line %d: %s", o.Line, o.Desc)
		}
	}
}

func TestBaselineFailureIsReported(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "p.rego", "package p\n\nallow if input.x == 1\n")
	write(t, dir, "p_test.rego", "package p_test\n\nimport data.p\n\ntest_fails if p.allow with input as {\"x\": 2}\n")
	proj, err := opa.Engine{}.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.Run(context.Background(), proj, core.Options{Workers: 1, Timeout: time.Second}); err == nil {
		t.Fatal("expected an error when tests already fail on the unmodified policy")
	}
}

func TestLegacyV0SyntaxIsMutated(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "p.rego", "package p\n\ndefault allow = false\n\nallow {\n\tinput.role == \"admin\"\n}\n")
	write(t, dir, "p_test.rego", "package p_test\n\nimport data.p\n\ntest_admin {\n\tp.allow with input as {\"role\": \"admin\"}\n}\n")
	r := run(t, dir)
	if r.Total == 0 || r.Killed == 0 || r.Invalid != 0 {
		t.Fatalf("want old-syntax policy mutated with some mutants killed and none invalid, got %+v", r)
	}
}

func TestLoadRejectsEmptyDirectory(t *testing.T) {
	if _, err := (opa.Engine{}).Load(t.TempDir()); err == nil {
		t.Fatal("expected an error for a directory with no .rego files")
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
