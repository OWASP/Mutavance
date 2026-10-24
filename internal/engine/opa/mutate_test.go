package opa

import (
	"testing"

	"github.com/open-policy-agent/opa/v1/ast"
)

const sample = `package p

allow if input.role == "admin"

allow if {
	input.size > 10
	not input.locked
}
`

func parse(t *testing.T) *ast.Module {
	t.Helper()
	m, err := ast.ParseModuleWithOpts("p.rego", sample, ast.ParserOptions{RegoVersion: ast.RegoV1})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func operatorNames(m *ast.Module) []string {
	var out []string
	ast.WalkExprs(m, func(e *ast.Expr) bool {
		if r := e.Operator(); r != nil {
			out = append(out, r.String())
		}
		return false
	})
	return out
}

func TestSitesFindsComparisonsAndNegation(t *testing.T) {
	got := sites(parse(t))
	want := []string{"flip-comparison", "flip-comparison", "remove-not"}
	if len(got) != len(want) {
		t.Fatalf("got %d sites, want %d: %+v", len(got), len(want), got)
	}
	for i, s := range got {
		if s.op.name != want[i] {
			t.Errorf("site %d: got %s, want %s", i, s.op.name, want[i])
		}
		if s.index != i {
			t.Errorf("site %d has index %d", i, s.index)
		}
		if s.line == 0 {
			t.Errorf("site %d has no line number", i)
		}
	}
}

func TestApplyFlipsOnlyTheChosenSite(t *testing.T) {
	m := parse(t)
	if !apply(m, 1) {
		t.Fatal("site 1 not found")
	}
	got := operatorNames(m)
	want := []string{"equal", "lte"} // second comparison flipped from gt to lte
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Errorf("expected operator %q after mutation, got %v", w, got)
		}
	}
}

func TestApplyRemovesNot(t *testing.T) {
	m := parse(t)
	if !apply(m, 2) {
		t.Fatal("site 2 not found")
	}
	if n := len(sites(m)); n != 2 {
		t.Errorf("expected the negation site to disappear, %d sites remain", n)
	}
}

func TestApplyOutOfRange(t *testing.T) {
	if apply(parse(t), 99) {
		t.Error("apply reported success for a site that does not exist")
	}
}

func TestApplyDoesNotTouchOriginalCopy(t *testing.T) {
	orig := parse(t)
	before := len(sites(orig))
	cp := orig.Copy()
	apply(cp, 2)
	if len(sites(orig)) != before {
		t.Error("mutating a copy changed the original module")
	}
}
