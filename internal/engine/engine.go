// Package engine defines the adapter interface that each policy language implements.
package engine

import "context"

// Status is the outcome of running the test suite against one mutant.
type Status int

const (
	// Survived means every test still passed: the suite has a blind spot.
	Survived Status = iota
	// Killed means at least one test failed or errored: the change was noticed.
	Killed
	// Invalid means the mutant did not compile and says nothing about the tests.
	Invalid
)

func (s Status) String() string {
	return [...]string{"survived", "killed", "invalid"}[s]
}

// Result describes what happened when the tests ran against one mutant.
type Result struct {
	Status   Status
	KilledBy []string // tests that failed or errored
	Reason   string   // why the status was reached, in one line
}

// Mutation identifies one small change to one policy file.
type Mutation struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Operator string `json:"operator"`
	Desc     string `json:"desc"`
	Site     int    `json:"site"` // index of the mutation site within File
}

// Engine loads a directory of policies and tests for one policy language.
type Engine interface {
	Name() string
	Load(dir string) (Project, error)
}

// Project is a loaded set of policies. Run must be safe for concurrent use.
type Project interface {
	// Baseline runs the unmodified tests and returns their names. It errors,
	// naming the failures, if they do not all pass.
	Baseline(ctx context.Context) ([]string, error)
	// Mutations lists every mutant that can be generated, in a stable order.
	Mutations() []Mutation
	// Run applies one mutation to a private copy and runs the tests against it.
	Run(ctx context.Context, m Mutation) (Result, error)
}
