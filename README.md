<p align="center">
  <img src="assets/logo-wordmark.svg" alt="policy-mutation-test" width="560">
</p>

[![CI](https://github.com/cvas22/policy-mutation-test/actions/workflows/ci.yml/badge.svg)](https://github.com/cvas22/policy-mutation-test/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

Mutation testing for policy-as-code. It makes small deliberate mistakes in your
policies, such as flipping `==` to `!=` or removing a `not`, and runs your existing
tests against each broken copy. Every change your tests fail to notice points to a
missing test.

> **Status: early prototype.** Rego (OPA) only, two mutation operators, tested on
> small sample policies. It has not been run against real-world policy repositories
> yet. Expect rough edges and breaking changes.

## Why

Passing policy tests only show that the cases you wrote work. They do not show
whether the tests would catch a policy that was weakened. Mutation testing is a
well-known technique for ordinary code; this project applies it to policy
languages.

## Community and adoption

- **Questions and bugs:** [open an issue](https://github.com/cvas22/policy-mutation-testing/issues/new). Include the command you ran and `decascan --version`.
- **Contributing:** see [CONTRIBUTING.md](https://github.com/cvas22/policy-mutation-testing/blob/main/CONTRIBUTING.md).
- **Star the repo** if it's useful. Stars are how other teams find it.
- **Want to be featured as an adopter or user?** [Raise a request!](https://github.com/cvas22/policy-mutation-testing/issues/new?title=Adopter%3A+) Or see [ADOPTERS.md](https://github.com/cvas22/policy-mutation-testing/blob/main/ADOPTERS.md).

## Quick start

Requires Go 1.26 or newer. No `opa` binary is needed; OPA is built in.

```
go install github.com/cvas22/policy-mutation-test/cmd/policy-mutation-test@latest
policy-mutation-test run ./policies
```

Or from a checkout:

```
make build
./policy-mutation-test run testdata/document-access-weak-tests
```

Example output:

```
Mutants: 5   Killed: 1   Survived: 4   Invalid: 0
Score: 20%

Survivors (no test failed):
  document_access.rego:10  replaced equal with neq
  document_access.rego:11  replaced equal with neq
  document_access.rego:12  removed `not`
  document_access.rego:15  replaced gt with lte
```

Each survivor is a change that left every test green. Add a test that exercises that
line and the survivor disappears.

## Usage

```
policy-mutation-test run <policy-dir> [flags]

  --engine     policy engine (default "opa")
  --format     text or json (default "text")
  --min-score  exit with status 1 if the score is below this percentage
  --workers    mutants to run in parallel (default: number of CPUs)
  --timeout    per-mutant timeout (default 30s)
```

Exit status: `0` success, `1` score below `--min-score`, `2` usage or load error.

### JSON output

`--format json` prints one JSON object, which is easier to feed into CI dashboards:

```json
{
  "total": 5, "killed": 1, "survived": 4, "invalid": 0, "score": 20,
  "outcomes": [
    {"file": "document_access.rego", "line": 10, "operator": "flip-comparison",
     "desc": "replaced equal with neq", "site": 1, "status": "survived"}
  ]
}
```

`status` is `killed`, `survived` or `invalid`. `site` is the index of the mutation
site within `file`. Paths are printed as given on the command line.

### Using it in CI

Fail the build when the tests are too weak:

```
policy-mutation-test run ./policies --min-score 80
```

Rego files must use v1 syntax (`if`, `contains`). Tests are the usual `test_*` rules
in `*_test.rego` files. The tests must pass on the unmodified policies, otherwise the
run stops with an error.

## How it works

1. Parse every `.rego` file with OPA's own parser.
2. Run the tests once on the original policies as a baseline.
3. For each mutation site, copy the syntax tree, change that one node, and run the
   tests in-process.
4. A mutant is **killed** if any test fails or errors (or times out), **survived** if
   all tests pass, and **invalid** if the result does not compile.
5. Score is `killed / (killed + survived)`.

Current mutation operators:

| Operator | Change |
|---|---|
| `flip-comparison` | `==`/`!=`, `<`/`>=`, `>`/`<=` |
| `remove-not` | drops a `not` |

Some mutants may behave identically to the original policy (equivalent mutants). Those
show up as survivors that no test could ever catch; ignore them.

## Known limitations

- Rego only, and only Rego v1 syntax.
- Only comparison flips and `not` removal are mutated. Rules, constants and boolean
  logic are not touched yet.
- Each mutant runs the whole test suite; there is no per-test selection, so large
  policy sets take longer.
- Policies are evaluated with OPA's real built-ins, including ones that can read the
  environment or call the network. Run on trusted policies only.
- Validated so far only on the small samples in `testdata/`, not on real policy repos.

## Project layout

```
cmd/policy-mutation-test/   command-line entry point
internal/core/              runs mutants in parallel and computes the score
internal/engine/            the adapter interface every policy language implements
internal/engine/opa/        Rego adapter and mutation operators
testdata/                   sample policies with strong and weak test suites
```

## Adding a policy engine

Implement `engine.Engine` and `engine.Project` from `internal/engine/engine.go`,
register the engine in `cmd/policy-mutation-test/main.go`, and add a strong and a weak
sample under `testdata/` with a test that checks the expected scores. See
[CONTRIBUTING.md](CONTRIBUTING.md).

## Roadmap

- More Rego mutation operators (drop a condition, change a constant).
- Kyverno, Conftest/Gatekeeper and Cedar adapters.
- Engine auto-detection and a SARIF output format.
- Prebuilt release binaries and a GitHub Action.

## Community

Questions, bugs and ideas go in [issues](https://github.com/cvas22/policy-mutation-test/issues).
If the project is useful to you, a star on the repository helps others find it.

Want to be featured as an adopter or user? [Raise an issue](https://github.com/cvas22/policy-mutation-test/issues/new?template=adopter.md).

## Contributing

Issues and pull requests are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md)
and the [Code of Conduct](CODE_OF_CONDUCT.md). To report a vulnerability, see
[SECURITY.md](SECURITY.md).

## Maintainers

See [MAINTAINERS.md](MAINTAINERS.md).

## License

Apache License 2.0. See [LICENSE](LICENSE).
