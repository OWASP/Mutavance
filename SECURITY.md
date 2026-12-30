# Security Policy

## Supported versions

This project is a pre-1.0 prototype. Only the latest commit on `main` receives fixes.

## Reporting a vulnerability

Please do not open a public issue for security problems.

1. Use GitHub's private vulnerability reporting: open the **Security** tab of this
   repository and choose **Report a vulnerability**.
2. If that option is not shown, contact a maintainer from [MAINTAINERS.md](MAINTAINERS.md)
   through their GitHub profile and ask for a private channel. Do not post details publicly.

Include what you found, how to reproduce it, and the affected version. You should get
an acknowledgement within a week. Fixes land on `main` and are noted in the
[changelog](CHANGELOG.md).

## Scope notes

The tool reads policy files and runs their tests. It evaluates policies with OPA,
which can execute built-in functions that read the environment or make network calls
(for example `http.send`). Run it only on policies you trust, ideally in a sandboxed CI job.

## OWASP

Mutavance is an OWASP project. You can also report through the
[OWASP vulnerability disclosure process](https://owasp.org/security). Don't open a public
GitHub issue, post on Slack, or discuss a finding on social media while it's still unfixed.

This project voluntarily documents its security practices. This information is provided
"as is", without warranties or guarantees. See the project's license for more details.
The maintainers and contributors have no obligations under the EU CRA, are not
Manufacturers, Importers, or Economic Operators, assume no financial, contractual, or legal
liability, and do not provide CRA compliance assurances. Anyone incorporating this software
into commercial products remains solely responsible for such products, including regulatory
compliance, risk assessment, and vulnerability management.
