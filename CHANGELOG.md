# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed
- Flags can go before or after the policy directory ([#8]).
- An unknown `--format` is now a usage error (exit 2) instead of falling back to
  text ([#9]).
- The text report lists survivors by file and line ([#11]).

### Fixed
- README example output matches what the tool prints today ([#10]).
- A `--timeout` that was too short counted every mutant as killed and reported a
  100% score. Timed-out mutants now get their own `timeout` status and aren't
  scored, and the run stops if the baseline tests don't fit in the timeout ([#7]).

## [0.1.1] - 2026-12-30

### Added
- Prebuilt binaries for Linux, macOS and Windows (amd64 and arm64) on each release.
- `mutavance version` command.
- Daily workflow that saves traffic, download and star counts to the `traffic` branch.

## [0.1.0] - 2026-12-30

First release, now as an OWASP project at github.com/OWASP/Mutavance.

### Added
- `run` command with the OPA/Rego engine. OPA is built in, no `opa` binary needed.
- Eight mutation operators: `flip-comparison`, `remove-not`, `change-constant`,
  `remove-condition`, `remove-rule`, `change-default`, `swap-string-check` and
  `negate-membership`.
- Rego v1 and legacy v0 syntax.
- Text and JSON reports, `--min-score` exit status, parallel execution and timeouts.
- `--verbose` progress logging and `--details` to show which tests ran and why each
  mutant was killed, survived or invalid.
- Strong and weak sample policies with known-answer tests.
- Project files: license, README, contributing guide, code of conduct, security
  policy, maintainers, CODEOWNERS, issue and PR templates, CI and dependabot.

### Changed
- Module path is now `github.com/OWASP/Mutavance`.

[Unreleased]: https://github.com/OWASP/Mutavance/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/OWASP/Mutavance/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/OWASP/Mutavance/releases/tag/v0.1.0
[#7]: https://github.com/OWASP/Mutavance/issues/7
[#8]: https://github.com/OWASP/Mutavance/issues/8
[#9]: https://github.com/OWASP/Mutavance/issues/9
[#10]: https://github.com/OWASP/Mutavance/issues/10
[#11]: https://github.com/OWASP/Mutavance/issues/11
