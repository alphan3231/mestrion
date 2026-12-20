# Contributing

Thanks for helping improve Mestrion. Contributions should be focused, tested, and documented.

## Git workflow

- `main` contains releases; `develop` is the integration branch.
- Create `feature/*`, `docs/*`, or `ci/*` branches from `develop`.
- Keep one logical change per commit and use [Conventional Commits](https://www.conventionalcommits.org/), for example `feat(backup): add archive listing` or `docs: explain restore safety`.
- Before each commit, run `make check` (format check, `go vet`, and tests).
- Open pull requests against `develop`; changes intended for a release reach `main` through the project's release flow.

## Local checks

```bash
make check
make lint
```

`make check` is required. `make lint` also runs `golangci-lint` when it is installed.

## Cross-platform CI

Pull requests to `develop` and `main` run the required fast Linux checks (formatting, vet, race tests with coverage, lint, vulnerability scan, backup compatibility, and the Windows installer smoke test). A separate `Test (<os>)` matrix also runs `gofmt`, `go vet`, and the full `go test ./...` suite on `ubuntu-latest`, `macos-latest`, and `windows-latest`; `-race` runs on Linux and macOS, while Windows runs without the race detector.

Tests that need a feature unavailable on a platform call `t.Skip` with the reason (for example, the `install.sh` integration test is Linux-only, some updater fixtures require a Unix shell, and symlink tests skip when the runner cannot create symlinks). To reproduce a matrix failure, run the same command on the named operating system or inspect the failing step, which includes the package and test name. Keep platform-specific paths using `t.TempDir()` and `filepath` so the suite stays portable. `.gitattributes` checks out text files with LF endings on every platform so `gofmt` does not report CRLF differences on Windows.

## Architecture

Read the [architecture overview](docs/architecture.md) for package responsibilities and data flows, and the [architecture decision records](docs/adr/README.md) for the reasoning behind the archive format, credential exclusion, ACP abstraction, updater trust model, and configuration precedence.

Run a bounded backup fuzz session with one target at a time:

```bash
go test ./internal/backup -run='^$' -fuzz='^FuzzScanArchive$' -fuzztime=30s
```

See [fuzz testing and crash triage](docs/security.md#fuzz-testing-and-crash-triage) for the target list and failure workflow.

## Adding an agent

1. Add a profile constructor in `internal/agent/` with its launch command, ACP arguments, skill roots, backup entries, and authentication paths.
2. Add the profile in `agent.All()` in the intended preference order and add accepted names to `agent.Lookup`.
3. Add focused tests for aliases, launch arguments, model/mode normalization, and archive inclusion/exclusion behavior.
4. Update supported-agent and backup documentation in both READMEs and `docs/backup.md`.

Never include authentication files by default. Keep agent-specific commands and behavior behind the existing profile abstraction.

## Adding a language

The current translation helpers live in `internal/i18n`. Add translations consistently wherever `i18n.T`, `i18n.F`, `i18n.N`, `tr`, or `trf` is used. Update language selection and tests so existing locales continue to work, then translate new user-visible CLI/TUI strings before merging them.

## Pull requests

Describe the user-visible change, note compatibility impact, link related issues, and include the exact checks you ran. Add tests for new behavior and update user documentation.

Pull requests and issues are labeled automatically by changed area and Conventional Commit type; see [SUPPORT.md](SUPPORT.md), [GOVERNANCE.md](GOVERNANCE.md), and [docs/good-first-issues.md](docs/good-first-issues.md).
