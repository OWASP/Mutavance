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

func (f fake) Baseline(context.Context) ([]string, error) {
	return []string{"pkg.test_a", "pkg.test_b"}, f.baselineErr
}

func (f fake) Mutations() []engine.Mutation {
	out := make([]engine.Mutation, len(f.statuses))
	for i := range out {
		out[i] = engine.Mutation{File: "p.rego", Line: i + 1, Site: i}
	}
	return out
}

func (f fake) Run(_ context.Context, m engine.Mutation) (engine.Result, error) {
	st := f.statuses[m.Site]
	res := engine.Result{Status: st, Reason: "reason " + st.String()}
	if st == engine.Killed {
		res.KilledBy = []string{"pkg.test_a"}
	}
	return res, f.runErr[m.Site]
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

func TestReportCarriesTestsAndPerMutantDetails(t *testing.T) {
	r, err := core.Run(context.Background(), fake{statuses: []engine.Status{engine.Killed, engine.Survived}}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Tests) != 2 || r.Tests[0] != "pkg.test_a" {
		t.Errorf("tests = %v, want the baseline test names", r.Tests)
	}
	if o := r.Outcomes[0]; len(o.KilledBy) != 1 || o.KilledBy[0] != "pkg.test_a" || o.Reason != "reason killed" {
		t.Errorf("killed outcome lacks details: %+v", o)
	}
	if o := r.Outcomes[1]; len(o.KilledBy) != 0 || o.Reason != "reason survived" {
		t.Errorf("survived outcome has wrong details: %+v", o)
	}
}
