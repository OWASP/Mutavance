package main

import (
	"strings"
	"testing"

	"github.com/OWASP/Mutavance/internal/core"
	"github.com/OWASP/Mutavance/internal/engine"
)

func TestParseRunAcceptsFlagsOnEitherSide(t *testing.T) {
	for _, args := range [][]string{
		{"./policies", "--min-score", "80", "--format", "json"},
		{"--min-score", "80", "--format", "json", "./policies"},
		{"--min-score", "80", "./policies", "--format", "json"},
	} {
		f, err := parseRun(args)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if f.dir != "./policies" || f.minScore != 80 || f.format != "json" {
			t.Errorf("%v: got %+v", args, f)
		}
	}
}

func TestParseRunRejectsBadInput(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"./policies", "--format", "xml"}, `unknown format "xml"`},
		{[]string{"./policies", "--engine", "foo"}, `unknown engine "foo"`},
		{[]string{}, "expected one policy directory, got 0"},
		{[]string{"a", "b"}, "expected one policy directory, got 2"},
		{[]string{"./policies", "--nope"}, "flag provided but not defined"},
	} {
		_, err := parseRun(tc.args)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestByLocationSortsByFileThenLine(t *testing.T) {
	at := func(file string, line, site int) core.Outcome {
		return core.Outcome{Mutation: engine.Mutation{File: file, Line: line, Site: site}}
	}
	in := []core.Outcome{at("b.rego", 1, 0), at("a.rego", 12, 1), at("a.rego", 3, 2), at("a.rego", 12, 3)}
	got := byLocation(in)
	want := []int{2, 1, 3, 0} // sites, in file/line order; ties keep site order
	for i, o := range got {
		if o.Site != want[i] {
			t.Fatalf("order = %v, want sites %v", got, want)
		}
	}
	if in[0].Site != 0 {
		t.Error("byLocation must not reorder its input, the JSON report uses it")
	}
}
