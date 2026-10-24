# Contributing

Thanks for your interest in improving policy-mutation-test.

## Development setup

You need Go 1.26 or newer.

```
git clone https://github.com/cvas22/policy-mutation-test
cd policy-mutation-test
make test
```

Useful targets: `make build`, `make test`, `make vet`, `make fmt`, `make check`
(everything CI runs).

## Making a change

1. Open an issue first for anything larger than a small fix, so the approach can be
   agreed before you write code.
2. Create a branch, make your change, and add or update tests.
3. Run `make check`. CI runs the same checks.
4. Open a pull request that explains what changed and why.

## Sign your commits (DCO)

This project uses the [Developer Certificate of Origin](https://developercertificate.org/).
Add a sign-off line to every commit with `git commit -s`:

```
Signed-off-by: Your Name <you@example.com>
```

## Adding a mutation operator (Rego)

Operators live in `internal/engine/opa/mutate.go`. An operator says which expressions
it applies to (`match`), how to change one (`apply`), and how to describe the change
(`desc`). Add it to the `operators` list and cover it in `mutate_test.go`.

## Adding a policy engine

1. Create `internal/engine/<name>/` implementing `engine.Engine` and `engine.Project`
   (see `internal/engine/engine.go`). `Project.Run` must be safe for concurrent use and
   must not modify the files on disk.
2. Register it in the `engines` map in `cmd/policy-mutation-test/main.go`.
3. Add two samples under `testdata/`: one whose tests kill every mutant and one whose
   tests leave known survivors, plus a test asserting those results.
4. Document the engine in the README.

## Reporting bugs and requesting features

Use the issue templates. For a false result (a survivor that no test could catch, or a
mutant wrongly counted as killed), include the policy, the tests and the command you ran.
