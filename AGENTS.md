# AGENTS.md

Guidance for AI coding agents working in this repository.

## Project

`robertogallea/laravel-codicefiscale-go` is the Go port of the PHP package `robertogallea/laravel-codicefiscale` 3.x: Italian codice fiscale parsing, generation and validation. It is one repository with two Go modules (ADR-0008): the framework-agnostic core `codicefiscale/` (package `codicefiscale`, no third-party dependency) and the thin Laravel for Go adapter at the repo root (package `laravelcf`). The spec is issue #1.

## Conventions

- Go floors: the core builds on Go 1.23 (checked with `GOTOOLCHAIN=go1.23.0`); the adapter needs Go 1.27, the framework's.
- Behavioural parity with PHP 3.3.0 at `a66afc919befbb6b8e5a038d39ee76759959687c` is a hard requirement, proven by the golden corpus under `codicefiscale/testdata/golden/` (ADR-0009). The corpus is exported from the PHP repo; never edit it by hand, regenerate it. When a hand-written test and the corpus disagree, the corpus wins.
- Tests go through each module's public API, in external `_test` packages.
- The core's non-test build must have no third-party requirements, and the core never does network I/O or reads a clock.
- Before committing, from the repo root and for each module that exists (`codicefiscale/` and the root adapter module), all of these must pass:
  - `gofmt -l .` prints nothing
  - `go vet ./...`
  - `~/go/bin/staticcheck ./...`
  - `go test -race ./...`
  - core only: `GOTOOLCHAIN=go1.23.0 go build ./...`, `GOOS=wasip1 GOARCH=wasm go build ./...` and `GOOS=js GOARCH=wasm go build ./...`
- The core's `database/sql` round-trip test lives in the separate test-only module `codicefiscale/internal/sqltest`, because its driver, `modernc.org/sqlite`, needs a newer Go than the core's 1.23 floor. It is in `go.work`, so it only builds in workspace mode and has no `require` of the core; that module is the only place the driver appears, so `GOWORK=off go list -m all` in `codicefiscale/` lists the core alone, and `go list -m all` with the workspace lists the driver. Run the same gates there as for the other modules.
- The adapter's non-test build must import no database driver (`.github/scripts/no-db-driver.sh`, run in CI; it greps `go list -deps ./...` for known driver paths). The framework offers each driver as an opt-in package (`go.laravel.com/db/sqlite`, ...), so importing `go.laravel.com` alone pulls none. Adapter tests that need SQLite import `go.laravel.com/db/sqlite` in `_test.go` files only. If the framework's `go.mod` starts requiring another driver, add its path to the script.
- Model fields: `codicefiscale.CodiceFiscale` (strict), `*codicefiscale.CodiceFiscale` (nullable column) and `codicefiscale.Lenient` (never fails a row) are used as they are in a Laravel for Go model struct; they implement `sql.Scanner`/`driver.Valuer` (ADR-0012) and the adapter adds no column type. `model_test.go` proves it on in-memory SQLite. A strict field cannot hold NULL or the zero value; a corrupt stored value fails to load into it, and reads as not valid in `Lenient`.
- Laravel for Go (`go.laravel.com`) is a beta: read its source and bundled `docs/*.md` from the module cache (`$(go env GOMODCACHE)/go.laravel.com@<version>/`) rather than trusting memory.
- Read `CONTEXT.md` and the relevant `docs/adr/*.md` before making domain-level changes; see `docs/agents/domain.md` for the consumer rules. Use the glossary's terms exactly.
- The glossary is shared by the PHP, Rust and Go packages. A change to a term is made in all three `CONTEXT.md` files. This is a rule for maintainers, not enforced by CI.
- Commit messages never mention authors: no `Co-Authored-By:` trailers or similar attribution lines.

## Agent skills

### Issue tracker

Issues live on GitHub (`robertogallea/laravel-codicefiscale-go`), via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
