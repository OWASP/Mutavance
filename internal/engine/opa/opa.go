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

func (p *project) Baseline(ctx context.Context) error {
	st, err := p.runTests(ctx, p.mods)
	if err != nil {
		return err
	}
	if st != engine.Survived {
		return fmt.Errorf("tests fail on the unmodified policies; fix them before mutating")
	}
	return nil
}

func (p *project) Run(ctx context.Context, m engine.Mutation) (engine.Status, error) {
	mods := make(map[string]*ast.Module, len(p.mods))
	for f, mod := range p.mods {
		mods[f] = mod
	}
	cp := p.mods[m.File].Copy()
	if !apply(cp, m.Site) {
		return engine.Invalid, fmt.Errorf("site %d not found in %s", m.Site, m.File)
	}
	mods[m.File] = cp
	return p.runTests(ctx, mods)
}

// runTests reports Survived when all tests pass, Killed when any fails or
// errors, and Invalid when the modules do not compile.
func (p *project) runTests(ctx context.Context, mods map[string]*ast.Module) (engine.Status, error) {
	ch, err := tester.NewRunner().SetModules(mods).RunTests(ctx, nil)
	if err != nil {
		return engine.Invalid, nil
	}
	status := engine.Survived
	for r := range ch {
		if r.Fail || r.Error != nil {
			status = engine.Killed
		}
	}
	if ctx.Err() != nil {
		return engine.Killed, nil // a mutant that hangs the tests counts as noticed
	}
	return status, nil
}
