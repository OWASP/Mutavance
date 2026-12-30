package opa

import (
	"fmt"

	"github.com/open-policy-agent/opa/v1/ast"
)

// mutation is one possible change to a module. apply rewrites the module the
// mutation was found in, so find must be called on the copy that will be changed.
type mutation struct {
	line  int
	desc  string
	apply func()
}

// operator finds every place in a module where it can make one kind of change.
type operator struct {
	name string
	find func(*ast.Module) []mutation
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

// swaps maps a string builtin to the one that checks the opposite end.
var swaps = map[string]*ast.Builtin{
	"startswith": ast.EndsWith,
	"endswith":   ast.StartsWith,
}

var memberships = map[string]bool{"internal.member_2": true, "internal.member_3": true}

func opName(e *ast.Expr) string {
	if r := e.Operator(); r != nil {
		return r.String()
	}
	return ""
}

func rowOf(l *ast.Location) int {
	if l == nil {
		return 0
	}
	return l.Row
}

func exprs(m *ast.Module) []*ast.Expr {
	var out []*ast.Expr
	ast.WalkExprs(m, func(e *ast.Expr) bool {
		out = append(out, e)
		return false
	})
	return out
}

// setOperator replaces the function being called by e.
func setOperator(e *ast.Expr, b *ast.Builtin) {
	t := e.Terms.([]*ast.Term)
	nt := ast.NewTerm(b.Ref())
	nt.Location = t[0].Location
	t[0] = nt
}

var operators = []operator{
	{"flip-comparison", func(m *ast.Module) []mutation {
		var out []mutation
		for _, e := range exprs(m) {
			from := opName(e)
			to := flips[from]
			if to == nil {
				continue
			}
			out = append(out, mutation{rowOf(e.Location), fmt.Sprintf("replaced %s with %s", from, to.Name),
				func() { setOperator(e, to) }})
		}
		return out
	}},
	{"remove-not", func(m *ast.Module) []mutation {
		var out []mutation
		for _, e := range exprs(m) {
			if e.Negated {
				out = append(out, mutation{rowOf(e.Location), "removed `not`", func() { e.Negated = false }})
			}
		}
		return out
	}},
	{"change-constant", func(m *ast.Module) []mutation {
		var out []mutation
		for _, e := range exprs(m) {
			if flips[opName(e)] == nil {
				continue
			}
			terms, ok := e.Terms.([]*ast.Term)
			if !ok {
				continue
			}
			for i := 1; i < len(terms); i++ {
				nt := changedConstant(terms[i])
				if nt == nil {
					continue
				}
				desc := fmt.Sprintf("changed constant %s to %s", terms[i], nt)
				out = append(out, mutation{rowOf(e.Location), desc, func() {
					t := e.Terms.([]*ast.Term)
					nt.Location = t[i].Location
					t[i] = nt
				}})
			}
		}
		return out
	}},
	{"remove-condition", func(m *ast.Module) []mutation {
		var out []mutation
		ast.WalkRules(m, func(r *ast.Rule) bool {
			if r.Default || len(r.Body) < 2 {
				return false
			}
			for j, c := range r.Body {
				if definesVariable(c) {
					continue
				}
				out = append(out, mutation{rowOf(c.Location), fmt.Sprintf("removed condition `%s`", c),
					func() { r.Body = append(r.Body[:j:j], r.Body[j+1:]...) }})
			}
			return false
		})
		return out
	}},
	{"remove-rule", func(m *ast.Module) []mutation {
		var out []mutation
		for i, r := range m.Rules {
			if r.Default {
				continue
			}
			out = append(out, mutation{rowOf(r.Location), fmt.Sprintf("removed rule `%s`", r.Head.Ref()),
				func() { m.Rules = append(m.Rules[:i:i], m.Rules[i+1:]...) }})
		}
		return out
	}},
	{"change-default", func(m *ast.Module) []mutation {
		var out []mutation
		for _, r := range m.Rules {
			if !r.Default || r.Head.Value == nil {
				continue
			}
			b, ok := r.Head.Value.Value.(ast.Boolean)
			if !ok {
				continue
			}
			desc := fmt.Sprintf("changed default of %s from %t to %t", r.Head.Ref(), bool(b), !bool(b))
			out = append(out, mutation{rowOf(r.Location), desc, func() {
				nt := ast.BooleanTerm(!bool(b))
				nt.Location = r.Head.Value.Location
				r.Head.Value = nt
			}})
		}
		return out
	}},
	{"swap-string-check", func(m *ast.Module) []mutation {
		var out []mutation
		for _, e := range exprs(m) {
			from := opName(e)
			to := swaps[from]
			if to == nil {
				continue
			}
			out = append(out, mutation{rowOf(e.Location), fmt.Sprintf("replaced %s with %s", from, to.Name),
				func() { setOperator(e, to) }})
		}
		return out
	}},
	{"negate-membership", func(m *ast.Module) []mutation {
		var out []mutation
		for _, e := range exprs(m) {
			if memberships[opName(e)] && !e.Negated {
				out = append(out, mutation{rowOf(e.Location), "negated `in` check", func() { e.Negated = true }})
			}
		}
		return out
	}},
}

// definesVariable reports whether e introduces a variable that later
// expressions rely on. Removing it only produces a policy that does not compile.
func definesVariable(e *ast.Expr) bool {
	if _, ok := e.Terms.(*ast.SomeDecl); ok {
		return true
	}
	return opName(e) == "assign"
}

// changedConstant returns a replacement for a number, string or boolean term, or nil.
func changedConstant(t *ast.Term) *ast.Term {
	switch v := t.Value.(type) {
	case ast.Number:
		if n, ok := v.Int(); ok {
			return ast.IntNumberTerm(n + 1)
		}
		if f, ok := v.Float64(); ok {
			return ast.FloatNumberTerm(f + 1)
		}
	case ast.String:
		return ast.StringTerm(string(v) + "_mutated")
	case ast.Boolean:
		return ast.BooleanTerm(!bool(v))
	}
	return nil
}

type site struct {
	index int
	line  int
	op    operator
	desc  string
}

// sites lists every mutation of m in a stable order: by operator, then by position.
func sites(m *ast.Module) []site {
	var out []site
	for _, op := range operators {
		for _, mu := range op.find(m) {
			out = append(out, site{index: len(out), line: mu.line, op: op, desc: mu.desc})
		}
	}
	return out
}

// apply mutates the n-th site of m in place and reports whether it was found.
func apply(m *ast.Module, n int) bool {
	idx := 0
	for _, op := range operators {
		ms := op.find(m)
		if n < idx+len(ms) {
			ms[n-idx].apply()
			return true
		}
		idx += len(ms)
	}
	return false
}
