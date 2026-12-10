# Contributing to sygkro

Thank you for your interest in contributing to sygkro. Bug reports, feature requests and pull requests are all welcome.

By contributing, you agree that your contributions are licensed under the MIT License in the [LICENSE file](LICENSE.md).

- [Reporting issues](#reporting-issues)
- [Setting up](#setting-up)
- [Making a change](#making-a-change)
- [Tests](#tests)
- [Commit messages](#commit-messages)
- [Pull requests](#pull-requests)
- [Dependencies](#dependencies)
- [Releases](#releases)

## Reporting issues

- Search the existing issues first.
- For a bug, include what you ran, what you expected, what happened, and the output of `sygkro version`, your OS and your Git version.
- For a security vulnerability, do not open an issue. See [SECURITY.md](SECURITY.md).

## Setting up

You need [Go](https://go.dev/) (the version in `go.mod`, or any recent Go, which fetches that version by itself) and Git. That is enough to build and test:

```bash
git clone https://github.com/<your-username>/sygkro.git
cd sygkro
go build ./...
go test ./...
```

### Optional: Devbox

The repository has a [Devbox](https://www.jetify.com/devbox) configuration (`devbox.json`) with the tool versions CI uses: Go, golangci-lint, actionlint and lefthook. With Devbox installed:

```bash
devbox shell        # a shell with the tools on PATH
devbox run check    # every check CI runs, except the vulnerability scan
```

### Optional: git hooks

[lefthook](https://lefthook.dev/) hooks check the commit message, run `gofmt` and `go vet` before a commit, and run the short tests before a push. Install them with `lefthook install` (or `devbox run hooks`).

## Making a change

1. Fork the repository and create a branch with a descriptive name.
2. Make your change. Follow the patterns already in the code, and run `gofmt`.
3. Add or update tests.
4. Update the README if behaviour that users see has changed.
5. Open a pull request.

For a large change, open an issue first to discuss it.

## Tests

Behaviour you can see from the command line is tested with scenario tests in `cmd/`. A scenario builds a real template repository, creates a real project from it and runs the real commands, using the helpers in `internal/testutil`:

```go
func TestSync_MergesNonOverlappingEdits(t *testing.T) {
    tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "a\nb\nc\nd\ne\n"})
    p := testutil.Create(t, tpl)
    p.Write("app.txt", "a-mine\nb\nc\nd\ne\n")
    tpl.Commit("v2", testutil.Files{"app.txt": "a\nb\nc\nd\ne-theirs\n"})

    p.Sync().RequireOK()

    p.AssertFile("app.txt", "a-mine\nb\nc\nd\ne-theirs\n")
}
```

Tests run offline and ignore your global git configuration. Scenario tests change the working directory, so they must not call `t.Parallel()`. `go test -short ./...` skips the one test that builds the binary.

## Commit messages

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). The changelog and the next version number are generated from them, so the format matters:

```text
<type>(<optional scope>): <description>
```

| Type                                                                | Effect on the next release                    |
| ------------------------------------------------------------------- | --------------------------------------------- |
| `fix`                                                               | Patch release                                 |
| `feat`                                                              | Minor release                                 |
| `feat!`, `fix!` (a breaking change)                                 | Minor release before 1.0, major release after |
| `docs`, `style`, `refactor`, `perf`, `test`, `chore`, `ci`, `build` | No release by themselves                      |

Pull requests are merged by rebase, so every commit in the pull request lands on `main` and needs a valid message.

## Pull requests

CI runs these checks on every pull request. You can run the same commands locally:

| Check             | Command                                                  |
| ----------------- | -------------------------------------------------------- |
| Formatting        | `gofmt -l .` (prints nothing when the code is formatted) |
| Tidy modules      | `go mod tidy -diff`                                      |
| Vet and tests     | `go vet ./...` and `go test -race ./...`                 |
| Lint              | `golangci-lint run` (configured in `.golangci.yml`)      |
| Vulnerabilities   | `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`  |
| Dependency review | Runs on GitHub only                                      |

In the description, say what you changed and why, and link any issue it fixes. Keep each pull request to one change.

## Dependencies

[Renovate](https://docs.renovatebot.com/) proposes dependency updates (`renovate.json`). It waits until a release is 14 days old, except for fixes for known vulnerabilities. In workflows, pin GitHub Actions to a full commit SHA with the version in a comment.

## Releases

Releases are automated with [release-please](https://github.com/googleapis/release-please):

1. Every push to `main` opens or updates a release pull request with the next version and the changelog.
2. Merging that pull request creates the tag and a draft release.
3. The release workflow tests the code, builds the binaries with `scripts/build-release.sh`, attests their provenance, attaches them and their checksums to the draft, and publishes it.

If the build fails, the release stays a draft. Fix the cause and re-run the failed jobs of that workflow run.

Be respectful and constructive in all interactions.
