# Security Policy

## Supported versions

This project is a pre-1.0 prototype. Only the latest commit on `main` receives fixes.

## Reporting a vulnerability

Please do not open a public issue for security problems. Use GitHub's private
vulnerability reporting: go to the **Security** tab of this repository and choose
**Report a vulnerability**.

Include what you found, how to reproduce it, and the affected version. You should get
an acknowledgement within a week.

## Scope notes

The tool reads policy files and runs their tests. It evaluates policies with OPA,
which can execute built-in functions that read the environment or make network calls
(for example `http.send`). Run it only on policies you trust, ideally in a sandboxed CI job.
