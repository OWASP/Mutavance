package opa

import (
	"fmt"

	"github.com/open-policy-agent/opa/v1/ast"
)

// operator rewrites one expression and describes the change.
type operator struct {
	name  string
	match func(*ast.Expr) bool
	apply func(*ast.Expr)
	desc  func(*ast.Expr) string
}

// flips maps a comparison builtin to the one that inverts it.
var flips = map[string]*ast.Builtin{
	"equal": ast.NotEqual,
	"neq":   ast.Equal,
	"lt":    ast.GreaterThanEq,
	"gte":   ast.LessThan,
	"gt":    ast.LessThanEq,
	"lte":   ast.GreaterThan,
}

func opName(e *ast.Expr) string {
	if r := e.Operator(); r != nil {
		return r.String()
	}
	return ""
}

var operators = []operator{
	{
		name:  "flip-comparison",
		match: func(e *ast.Expr) bool { return flips[opName(e)] != nil },
		apply: func(e *ast.Expr) {
			t := e.Terms.([]*ast.Term)
			nt := ast.NewTerm(flips[opName(e)].Ref())
			nt.Location = t[0].Location
			t[0] = nt
		},
		desc: func(e *ast.Expr) string {
			return fmt.Sprintf("replaced %s with %s", opName(e), flips[opName(e)].Name)
		},
	},
	{
		name:  "remove-not",
		match: func(e *ast.Expr) bool { return e.Negated },
		apply: func(e *ast.Expr) { e.Negated = false },
		desc:  func(*ast.Expr) string { return "removed `not`" },
	},
}

type site struct {
	index int
	line  int
	op    operator
	desc  string
}

// visit walks m in a stable order, calling f for each (expression, operator) match.
func visit(m *ast.Module, f func(idx int, e *ast.Expr, op operator) bool) {
	idx := 0
	stop := false
	ast.WalkExprs(m, func(e *ast.Expr) bool {
		if stop {
			return true
		}
		for _, op := range operators {
			if op.match(e) {
				if f(idx, e, op) {
					stop = true
					return true
				}
				idx++
			}
		}
		return false
	})
}

func sites(m *ast.Module) []site {
	var out []site
	visit(m, func(idx int, e *ast.Expr, op operator) bool {
		line := 0
		if e.Location != nil {
			line = e.Location.Row
		}
		out = append(out, site{index: idx, line: line, op: op, desc: op.desc(e)})
		return false
	})
	return out
}

// apply mutates the n-th site of m in place and reports whether it was found.
func apply(m *ast.Module, n int) bool {
	found := false
	visit(m, func(idx int, e *ast.Expr, op operator) bool {
		if idx == n {
			op.apply(e)
			found = true
			return true
		}
		return false
	})
	return found
}
