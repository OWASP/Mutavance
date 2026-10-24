package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cvas22/policy-mutation-test/internal/core"
	"github.com/cvas22/policy-mutation-test/internal/engine"
)

// fake is a Project whose per-mutation results are scripted by Site number.
type fake struct {
	baselineErr error
	statuses    []engine.Status
	runErr      map[int]error
}

func (f fake) Baseline(context.Context) error { return f.baselineErr }

func (f fake) Mutations() []engine.Mutation {
	out := make([]engine.Mutation, len(f.statuses))
	for i := range out {
		out[i] = engine.Mutation{File: "p.rego", Line: i + 1, Site: i}
	}
	return out
}

func (f fake) Run(_ context.Context, m engine.Mutation) (engine.Status, error) {
	return f.statuses[m.Site], f.runErr[m.Site]
}

var opts = core.Options{Workers: 3, Timeout: time.Second}

func TestScoreCountsKilledOverKilledPlusSurvived(t *testing.T) {
	r, err := core.Run(context.Background(), fake{statuses: []engine.Status{
		engine.Killed, engine.Killed, engine.Killed, engine.Survived, engine.Invalid,
	}}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 5 || r.Killed != 3 || r.Survived != 1 || r.Invalid != 1 {
		t.Fatalf("unexpected counts: %+v", r)
	}
	if r.Score != 75 {
		t.Errorf("score = %v, want 75 (invalid mutants must not count)", r.Score)
	}
}

func TestOutcomesKeepMutationOrder(t *testing.T) {
	r, _ := core.Run(context.Background(), fake{statuses: []engine.Status{
		engine.Killed, engine.Survived, engine.Killed, engine.Survived,
	}}, opts)
	for i, o := range r.Outcomes {
		if o.Site != i {
			t.Errorf("outcome %d has site %d", i, o.Site)
		}
	}
}

func TestRunErrorIsCountedAsInvalid(t *testing.T) {
	r, _ := core.Run(context.Background(), fake{
		statuses: []engine.Status{engine.Killed},
		runErr:   map[int]error{0: errors.New("boom")},
	}, opts)
	if r.Invalid != 1 || r.Killed != 0 {
		t.Fatalf("want the errored mutant counted invalid, got %+v", r)
	}
}

func TestBaselineFailureStopsTheRun(t *testing.T) {
	_, err := core.Run(context.Background(), fake{baselineErr: errors.New("tests fail")}, opts)
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestNoMutantsGivesZeroScore(t *testing.T) {
	r, err := core.Run(context.Background(), fake{}, opts)
	if err != nil || r.Score != 0 || r.Total != 0 {
		t.Fatalf("got %+v, %v", r, err)
	}
}
