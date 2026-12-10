# Security Policy

## Reporting a vulnerability

Please report security vulnerabilities privately. Do not open a public issue:
that would disclose the vulnerability before a fix is available.

Use GitHub's private vulnerability reporting:

1. Go to the [Security tab](https://github.com/faradayfan/sygkro/security) of
   this repository.
2. Click **Report a vulnerability**.
3. Describe the issue, with steps to reproduce it and the affected version
   (`sygkro version`) where you can.

Once a fix is ready, a patched release is cut and the advisory is published.

## Supported versions

sygkro is pre-1.0. Security fixes are made against the latest release only.
Please upgrade to the latest release before reporting, in case the issue is
already fixed.

## Scope

This policy covers the sygkro CLI. sygkro renders templates that you point it
at and runs `git` on your machine. Treat a template like any other code you
download: review it before you use it. The content of third-party templates is
outside the scope of this policy; a way for a template to write outside the
project directory or to run commands is in scope.

## How dependencies are checked

- Every pull request and a daily scheduled run check the code with
  [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), which
  reports known vulnerabilities in the dependencies and the Go standard library
  that sygkro actually calls.
- Dependency updates are proposed by [Renovate](https://docs.renovatebot.com/)
  after a release has been public for 14 days. Fixes for known vulnerabilities
  are proposed immediately.
- GitHub Actions are pinned to full commit SHAs.
