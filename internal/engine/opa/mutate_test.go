package opa

import (
	"strings"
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

func TestSitesFindsEveryOperatorInOrder(t *testing.T) {
	got := sites(parse(t))
	want := []string{
		"flip-comparison", "flip-comparison",
		"remove-not",
		"change-constant", "change-constant",
		"remove-condition", "remove-condition",
		"remove-rule", "remove-rule",
	}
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
	if n := len(sites(m)); n != 8 {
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

// mutateFirst applies the first site of the named operator to src and returns the result.
func mutateFirst(t *testing.T, src, op string) string {
	t.Helper()
	m, err := ast.ParseModuleWithOpts("p.rego", src, ast.ParserOptions{RegoVersion: ast.RegoV1})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sites(m) {
		if s.op.name == op {
			if !apply(m, s.index) {
				t.Fatalf("site %d not found", s.index)
			}
			return m.String()
		}
	}
	t.Fatalf("no %s site in %q", op, src)
	return ""
}

func TestNewOperators(t *testing.T) {
	tests := []struct {
		name, op, src string
		want          []string
		notWant       []string
	}{
		{"number", "change-constant", "package p\n\nr if input.n > 100\n", []string{"101"}, []string{"100"}},
		{"string", "change-constant", "package p\n\nr if input.role == \"admin\"\n", []string{"admin_mutated"}, nil},
		{"boolean", "change-constant", "package p\n\nr if input.ok == true\n", []string{"equal(input.ok, false)"}, []string{"equal(input.ok, true)"}},
		{"condition", "remove-condition", "package p\n\nr if {\n\tinput.a == 1\n\tinput.b == 2\n}\n", []string{"input.b"}, []string{"input.a"}},
		{"rule", "remove-rule", "package p\n\nr if input.a == 1\n\ns if input.b == 2\n", []string{"s = true"}, []string{"r = true"}},
		{"default", "change-default", "package p\n\ndefault allow := false\n\nallow if input.a == 1\n", []string{"default allow := true"}, nil},
		{"string check", "swap-string-check", "package p\n\nr if startswith(input.s, \"a\")\n", []string{"endswith"}, []string{"startswith"}},
		{"membership", "negate-membership", "package p\n\nr if input.role in {\"a\", \"b\"}\n", []string{"not"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := mutateFirst(t, tc.src, tc.op)
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("want %q in mutated module:\n%s", w, got)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(got, w) {
					t.Errorf("did not want %q in mutated module:\n%s", w, got)
				}
			}
		})
	}
}

func TestConditionsAreNotRemovedFromSingleExpressionRules(t *testing.T) {
	m, err := ast.ParseModuleWithOpts("p.rego", "package p\n\nr if input.a == 1\n", ast.ParserOptions{RegoVersion: ast.RegoV1})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sites(m) {
		if s.op.name == "remove-condition" {
			t.Errorf("unexpected remove-condition site: %+v", s)
		}
	}
}

func TestConditionsThatDefineVariablesAreNotRemoved(t *testing.T) {
	src := "package p\n\nr if {\n\tx := input.a\n\tsome i\n\tinput.b[i] == x\n}\n"
	m, err := ast.ParseModuleWithOpts("p.rego", src, ast.ParserOptions{RegoVersion: ast.RegoV1})
	if err != nil {
		t.Fatal(err)
	}
	var removed []string
	for _, s := range sites(m) {
		if s.op.name == "remove-condition" {
			removed = append(removed, s.desc)
		}
	}
	if len(removed) != 1 || !strings.Contains(removed[0], "input.b") {
		t.Errorf("want only the comparison to be removable, got %v", removed)
	}
}
