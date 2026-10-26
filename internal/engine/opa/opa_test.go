package opa_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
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

func TestReportExplainsEachOutcome(t *testing.T) {
	r := run(t, "../../../testdata/document-access-weak-tests")
	want := []string{"documents.access_test.test_admin_allowed", "documents.access_test.test_guest_denied"}
	if len(r.Tests) != 2 || r.Tests[0] != want[0] || r.Tests[1] != want[1] {
		t.Errorf("tests = %v, want %v", r.Tests, want)
	}
	seen := map[string]bool{}
	for _, o := range r.Outcomes {
		seen[o.Status] = true
		switch o.Status {
		case "killed":
			if len(o.KilledBy) == 0 || !strings.Contains(o.Reason, "failed") {
				t.Errorf("killed mutant at line %d lacks failing tests or reason: %+v", o.Line, o)
			}
		case "survived":
			if len(o.KilledBy) != 0 || o.Reason != "all 2 tests still passed" {
				t.Errorf("survived mutant at line %d has wrong details: %+v", o.Line, o)
			}
		}
	}
	if !seen["killed"] || !seen["survived"] {
		t.Errorf("want both killed and survived mutants, saw %v", seen)
	}
}

func TestBaselineFailureNamesTheFailingTests(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "p.rego", "package p\n\nallow if input.x == 1\n")
	write(t, dir, "p_test.rego", "package p_test\n\nimport data.p\n\ntest_fails if p.allow with input as {\"x\": 2}\n")
	proj, err := opa.Engine{}.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = proj.Baseline(context.Background())
	if err == nil || !strings.Contains(err.Error(), "p_test.test_fails") {
		t.Fatalf("want an error naming test_fails, got %v", err)
	}
}

func TestBaselineWithoutTestsIsAnError(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "p.rego", "package p\n\nallow if input.x == 1\n")
	proj, err := opa.Engine{}.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := proj.Baseline(context.Background()); err == nil || !strings.Contains(err.Error(), "no tests") {
		t.Fatalf("want a no-tests error, got %v", err)
	}
}
