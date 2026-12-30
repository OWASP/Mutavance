<p align="center">
  <a href="https://github.com/OWASP/Mutavance">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg" />
      <img src="assets/banner-light.svg" alt="OWASP | Mutavance" width="100%" />
    </picture>
  </a>
</p>

<div align="center">

# OWASP Mutavance

</div>

<p align="center">
  🛡️ <strong>An OWASP project</strong> · mutation testing for <strong>policy-as-code</strong>
</p>

<p align="center">
  <strong>Your policy tests pass. Would they notice if the policy got weaker?</strong><br/>
  Mutavance breaks your policies on purpose and shows every change your tests miss.
</p>

<div align="center">

[![GitHub stars](https://img.shields.io/github/stars/OWASP/Mutavance?style=social)](https://github.com/OWASP/Mutavance) [![GitHub forks](https://img.shields.io/github/forks/OWASP/Mutavance?style=social)](https://github.com/OWASP/Mutavance/fork)

</div>

<p align="center">
  <a href="https://github.com/OWASP/Mutavance"><img src="https://img.shields.io/badge/%E2%AD%90%20Star%20on%20GitHub-OWASP%2FMutavance-f5c518?style=for-the-badge&logo=github&logoColor=white&labelColor=24292f" alt="Star OWASP Mutavance on GitHub" /></a>
  <a href="#-quick-start"><img src="https://img.shields.io/badge/go%20install-mutavance-00add8?style=for-the-badge&logo=go&logoColor=white&labelColor=24292f" alt="go install mutavance" /></a>
  <a href="https://pkg.go.dev/github.com/OWASP/Mutavance"><img src="https://img.shields.io/badge/docs-pkg.go.dev-4f52c8?style=for-the-badge&logo=go&logoColor=white&labelColor=24292f" alt="Go package docs" /></a>
</p>

---

[![CI](https://github.com/OWASP/Mutavance/actions/workflows/ci.yml/badge.svg)](https://github.com/OWASP/Mutavance/actions/workflows/ci.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/OWASP/Mutavance)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/OWASP/Mutavance)](https://goreportcard.com/report/github.com/OWASP/Mutavance)
[![Go Reference](https://pkg.go.dev/badge/github.com/OWASP/Mutavance.svg)](https://pkg.go.dev/github.com/OWASP/Mutavance)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)
[![OWASP](https://img.shields.io/badge/OWASP-Project-000000.svg)](https://owasp.org/)
[![Policy engine](https://img.shields.io/badge/policy%20engine-OPA%20%2F%20Rego-7d9199.svg)](https://www.openpolicyagent.org/)

> **Created and led by [Srinivas Chippagiri](https://github.com/cvas22).** See [MAINTAINERS.md](MAINTAINERS.md).

> **⭐ If Mutavance helps you trust your policy tests, [star the repo](https://github.com/OWASP/Mutavance). Stars are how other teams find it.**

Mutation testing for policy-as-code. It makes small deliberate mistakes in your
policies, such as flipping `==` to `!=` or removing a `not`, and runs your existing
tests against each broken copy. Every change your tests fail to notice points to a
missing test.

> **Status: early prototype.** Rego (OPA) only, eight mutation operators. It has been
> run on the Gatekeeper library's general policies, but expect rough edges and
> breaking changes.

![Usage and results](docs/screenshots/overview.png)

## 🤔 Why

Passing policy tests only show that the cases you wrote work. They do not show
whether the tests would catch a policy that was weakened. Mutation testing is a
well-known technique for ordinary code; this project applies it to policy
languages.

## 🤝 Community and adoption

- **Questions and bugs:** [open an issue](https://github.com/OWASP/Mutavance/issues/new/choose). Include the command you ran and its output.
- **Security reports:** see [SECURITY.md](SECURITY.md) rather than opening a public issue.
- **Contributing:** see [CONTRIBUTING.md](CONTRIBUTING.md).
- **Star the repo** if it's useful. Stars are how other teams find it.
- **Want to be featured as an adopter or user?** [Raise a request!](https://github.com/OWASP/Mutavance/issues/new?template=adopter.md) Or see [ADOPTERS.md](ADOPTERS.md).

## 🚀 Quick start

No `opa` binary is needed; OPA is built in.

Download a prebuilt binary for Linux, macOS or Windows from the
[latest release](https://github.com/OWASP/Mutavance/releases/latest), or install
with Go 1.26 or newer:

```
go install github.com/OWASP/Mutavance/cmd/mutavance@latest
mutavance run ./policies
```

`mutavance version` prints the installed version.

Or from a checkout:

```
make build
./mutavance run testdata/document-access-weak-tests
```

Example output:

```
Mutants: 16   Killed: 4   Survived: 12   Invalid: 0
Score: 25%

Survivors (no test failed):
  testdata/document-access-weak-tests/document_access.rego:9  removed rule `allow`
  testdata/document-access-weak-tests/document_access.rego:10  replaced equal with neq
  testdata/document-access-weak-tests/document_access.rego:10  changed constant "editor" to "editor_mutated"
  testdata/document-access-weak-tests/document_access.rego:10  removed condition `equal(input.role, "editor")`
  testdata/document-access-weak-tests/document_access.rego:11  replaced equal with neq
  testdata/document-access-weak-tests/document_access.rego:11  changed constant "read" to "read_mutated"
  testdata/document-access-weak-tests/document_access.rego:11  removed condition `equal(input.action, "read")`
  testdata/document-access-weak-tests/document_access.rego:12  removed `not`
  testdata/document-access-weak-tests/document_access.rego:12  removed condition `not input.locked`
  testdata/document-access-weak-tests/document_access.rego:15  replaced gt with lte
  testdata/document-access-weak-tests/document_access.rego:15  changed constant 100 to 101
  testdata/document-access-weak-tests/document_access.rego:15  removed rule `too_large`
```

Each survivor is a change that left every test green. Add a test that exercises that
line and the survivor disappears.

### 🧪 Try it in a minute

No checkout needed. After `go install`, make a policy with one happy-path test:

```
mkdir mutavance-try && cd mutavance-try

cat > policy.rego <<'EOF'
package example

default allow := false

allow if {
	input.user.role == "admin"
	input.request.method != "DELETE"
}
EOF

cat > policy_test.rego <<'EOF'
package example

test_admin_can_read if {
	allow with input as {"user": {"role": "admin"}, "request": {"method": "GET"}}
}
EOF

mutavance run .
```

The test passes, but half the mutants survive:

```
Mutants: 8   Killed: 4   Survived: 4   Invalid: 0
Score: 50%

Survivors (no test failed):
  policy.rego:3  changed default of allow from false to true
  policy.rego:6  removed condition `equal(input.user.role, "admin")`
  policy.rego:7  changed constant "DELETE" to "DELETE_mutated"
  policy.rego:7  removed condition `neq(input.request.method, "DELETE")`
```

Nothing checks that non-admins are denied or that DELETE is blocked. Add those two
cases and run it again:

```
cat >> policy_test.rego <<'EOF'

test_non_admin_denied if {
	not allow with input as {"user": {"role": "viewer"}, "request": {"method": "GET"}}
}

test_admin_cannot_delete if {
	not allow with input as {"user": {"role": "admin"}, "request": {"method": "DELETE"}}
}
EOF

mutavance run .
```

```
Mutants: 8   Killed: 8   Survived: 0   Invalid: 0
Score: 100%
```

## 🧰 Usage

```
mutavance run <policy-dir> [flags]    (flags can also go before the directory)

  --engine     policy engine (default "opa")
  --format     text or json (default "text")
  --min-score  exit with status 1 if the score is below this percentage
  --workers    mutants to run in parallel (default: number of CPUs)
  --timeout    per-mutant timeout (default 30s)
  --verbose    log progress to stderr
  --details    list the tests that ran and why each mutant was killed, survived or invalid
```

Exit status: `0` success, `1` score below `--min-score`, `2` usage or load error
(including an unknown `--engine` or `--format`).

The text report lists survivors by file and line.

### JSON output

`--format json` prints one JSON object, which is easier to feed into CI dashboards:

```json
{
  "tests": ["documents.access_test.test_admin_allowed", "documents.access_test.test_guest_denied"],
  "total": 16, "killed": 4, "survived": 12, "invalid": 0, "score": 25,
  "outcomes": [
    {"file": "testdata/document-access-weak-tests/document_access.rego", "line": 10,
     "operator": "flip-comparison", "desc": "replaced equal with neq", "site": 1,
     "status": "survived", "reason": "all 2 tests still passed"}
  ]
}
```

`status` is `killed`, `survived`, `invalid` or `timeout`. `site` is the index of the mutation
site within `file`; outcomes keep site order. `tests` lists the tests that passed
on the unmodified policies, and killed mutants carry `killed_by`. Paths are printed
as given on the command line.

### Using it in CI

Fail the build when the tests are too weak:

```
mutavance run ./policies --min-score 80
```

Rego v1 and legacy v0 syntax are both accepted. Tests are the usual `test_*` rules
in `*_test.rego` files. The tests must pass on the unmodified policies, otherwise the
run stops with an error.

## ⚙️ How it works

1. Parse every `.rego` file with OPA's own parser.
2. Run the tests once on the original policies as a baseline.
3. For each mutation site, copy the syntax tree, change that one node, and run the
   tests in-process.
4. A mutant is **killed** if any test fails or errors, **survived** if all tests pass,
   **invalid** if the result does not compile, and **timeout** if the tests don't
   finish within `--timeout`. Rego always terminates, so a timeout means the limit
   is too tight, not that a test caught the change.
5. Score is `killed / (killed + survived)`. Invalid and timed-out mutants are not
   scored. The run stops with an error if the tests on the unmodified policies
   already take longer than `--timeout`.

Current mutation operators:

| Operator | Change |
|---|---|
| `flip-comparison` | `==`/`!=`, `<`/`>=`, `>`/`<=` |
| `remove-not` | drops a `not` |
| `change-constant` | number +1, string suffixed, boolean negated (inside comparisons) |
| `remove-condition` | drops one condition from a rule with two or more |
| `remove-rule` | drops a non-default rule |
| `change-default` | negates a boolean `default` |
| `swap-string-check` | `startswith` / `endswith` |
| `negate-membership` | negates an `in` / membership check |

Some mutants may behave identically to the original policy (equivalent mutants). Those
show up as survivors that no test could ever catch; ignore them.

## ⚠️ Known limitations

- Rego only.
- Constants are mutated only inside comparisons.
- Each mutant runs the whole test suite; there is no per-test selection, so large
  policy sets take longer.
- Policies are evaluated with OPA's real built-ins, including ones that can read the
  environment or call the network. Run on trusted policies only.
- Validated on the samples in `testdata/` and the Gatekeeper library's `src/general`
  policies, not yet on other real policy repos.

## 🗂️ Project layout

```
cmd/mutavance/              command-line entry point
internal/core/              runs mutants in parallel and computes the score
internal/engine/            the adapter interface every policy language implements
internal/engine/opa/        Rego adapter and mutation operators
testdata/                   sample policies with strong and weak test suites
```

## 🧩 Adding a policy engine

Implement `engine.Engine` and `engine.Project` from `internal/engine/engine.go`,
register the engine in `cmd/mutavance/main.go`, and add a strong and a weak
sample under `testdata/` with a test that checks the expected scores. See
[CONTRIBUTING.md](CONTRIBUTING.md).

## 🗺️ Roadmap

- More Rego mutation operators and fewer equivalent mutants.
- Kyverno, Conftest/Gatekeeper and Cedar adapters.
- Engine auto-detection and a SARIF output format.
- Prebuilt release binaries and a GitHub Action.

## 🙌 Contributing

Issues and pull requests are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md)
and the [Code of Conduct](CODE_OF_CONDUCT.md). To report a vulnerability, see
[SECURITY.md](SECURITY.md).

## 👥 Maintainers

See [MAINTAINERS.md](MAINTAINERS.md).

## 📄 License

Apache License 2.0. See [LICENSE](LICENSE).
