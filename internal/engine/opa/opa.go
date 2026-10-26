// Package opa is the Rego adapter. It mutates OPA's parsed syntax tree and runs
// the tests in-process through OPA's tester package.
package opa

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/tester"

	"github.com/cvas22/policy-mutation-test/internal/engine"
)

// Engine implements engine.Engine for Rego.
type Engine struct{}

func (Engine) Name() string { return "opa" }

type project struct {
	mods      map[string]*ast.Module
	mutations []engine.Mutation
}

func (Engine) Load(dir string) (engine.Project, error) {
	p := &project{mods: map[string]*ast.Module{}}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".rego" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		m, err := parseModule(path, string(src))
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		p.mods[path] = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(p.mods) == 0 {
		return nil, fmt.Errorf("no .rego files found in %s", dir)
	}

	files := make([]string, 0, len(p.mods))
	for f := range p.mods {
		if !strings.HasSuffix(f, "_test.rego") {
			files = append(files, f)
		}
	}
	sort.Strings(files)
	for _, f := range files {
		for _, s := range sites(p.mods[f]) {
			p.mutations = append(p.mutations, engine.Mutation{
				File: f, Line: s.line, Operator: s.op.name, Desc: s.desc, Site: s.index,
			})
		}
	}
	return p, nil
}

// parseModule parses src as Rego v1 and falls back to v0 for older policies,
// such as the Gatekeeper library. The error reported is the v1 one.
func parseModule(path, src string) (*ast.Module, error) {
	m, err := ast.ParseModuleWithOpts(path, src, ast.ParserOptions{RegoVersion: ast.RegoV1})
	if err == nil {
		return m, nil
	}
	if m0, err0 := ast.ParseModuleWithOpts(path, src, ast.ParserOptions{RegoVersion: ast.RegoV0}); err0 == nil {
		return m0, nil
	}
	return nil, err
}

func (p *project) Mutations() []engine.Mutation { return p.mutations }

func (p *project) Baseline(ctx context.Context) ([]string, error) {
	res, names := p.runTests(ctx, p.mods)
	switch res.Status {
	case engine.Invalid:
		return nil, fmt.Errorf("the unmodified policies %s", res.Reason)
	case engine.Killed:
		return nil, fmt.Errorf("tests fail on the unmodified policies; fix them before mutating: %s", strings.Join(res.KilledBy, ", "))
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no tests found; add test_ rules in _test.rego files")
	}
	return names, nil
}

func (p *project) Run(ctx context.Context, m engine.Mutation) (engine.Result, error) {
	mods := make(map[string]*ast.Module, len(p.mods))
	for f, mod := range p.mods {
		mods[f] = mod
	}
	cp := p.mods[m.File].Copy()
	if !apply(cp, m.Site) {
		err := fmt.Errorf("site %d not found in %s", m.Site, m.File)
		return engine.Result{Status: engine.Invalid, Reason: err.Error()}, err
	}
	mods[m.File] = cp
	res, _ := p.runTests(ctx, mods)
	return res, nil
}

// runTests reports Survived when all tests pass, Killed when any fails or
// errors, and Invalid when the modules do not compile. It also returns the
// names of the tests that ran.
func (p *project) runTests(ctx context.Context, mods map[string]*ast.Module) (engine.Result, []string) {
	ch, err := tester.NewRunner().SetModules(mods).RunTests(ctx, nil)
	if err != nil {
		return engine.Result{Status: engine.Invalid, Reason: "do not compile: " + firstLine(err.Error())}, nil
	}
	var names, failed []string
	detail := ""
	for r := range ch {
		name := strings.TrimPrefix(r.Package, "data.") + "." + r.Name
		names = append(names, name)
		if r.Fail || r.Error != nil {
			failed = append(failed, name)
			if detail == "" {
				detail = name + " failed"
				if r.Error != nil {
					detail = name + " errored: " + firstLine(r.Error.Error())
				}
			}
		}
	}
	sort.Strings(names)
	sort.Strings(failed)
	if ctx.Err() != nil {
		// A mutant that hangs the tests counts as noticed.
		return engine.Result{Status: engine.Killed, Reason: "timed out before the tests finished"}, names
	}
	if len(failed) > 0 {
		return engine.Result{
			Status:   engine.Killed,
			KilledBy: failed,
			Reason:   fmt.Sprintf("%d of %d tests failed; %s", len(failed), len(names), detail),
		}, names
	}
	return engine.Result{Status: engine.Survived, Reason: fmt.Sprintf("all %d tests still passed", len(names))}, names
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}
