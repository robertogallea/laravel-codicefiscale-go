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
- The adapter's `go.mod` requires the core at the version it will release against (`require github.com/robertogallea/laravel-codicefiscale-go/codicefiscale v0.1.0`) and has no `replace`. While that version is unpublished, `go.work` carries a workspace-only `replace ... v0.1.0 => ./codicefiscale`: without it every `go` command in workspace mode fails trying to read the unpublished version's `go.mod`. A `go.work` replace is never part of a published module, so it does not change what consumers resolve. When the core version in the require changes, update that `go.work` line to the new version (or drop it once the version is published and cached). With it, `go.sum` and `go.work.sum` need no entry for the unpublished core and the workspace copy is what builds. The adapter's `go.sum` gets the core's checksums at release step 4 below.
- The adapter's non-test build must import no database driver (`.github/scripts/no-db-driver.sh`, run in CI; it greps `go list -deps ./...` for known driver paths). The framework offers each driver as an opt-in package (`go.laravel.com/db/sqlite`, ...), so importing `go.laravel.com` alone pulls none. Adapter tests that need SQLite import `go.laravel.com/db/sqlite` in `_test.go` files only. If the framework's `go.mod` starts requiring another driver, add its path to the script.
- Model fields: `codicefiscale.CodiceFiscale` (strict), `*codicefiscale.CodiceFiscale` (nullable column) and `codicefiscale.Lenient` (never fails a row) are used as they are in a Laravel for Go model struct; they implement `sql.Scanner`/`driver.Valuer` (ADR-0012) and the adapter adds no column type. `model_test.go` proves it on in-memory SQLite. A strict field cannot hold NULL or the zero value; a corrupt stored value fails to load into it, and reads as not valid in `Lenient`.
- Documentation: the root `README.md` is an overview with no Go code; `codicefiscale/README.md` (core) and `ADAPTER.md` (adapter) hold the examples. Every Go code block in them, and in the agent skill, must be the body of an `Example…` function in that module's `example_test.go` (the adapter's skill may also use the core's examples), imports optional. `readme_test.go` in each module enforces it. Edit the `Example` function, then copy its body into the Markdown block verbatim, including the `// Output:` comment; an example that needs a running app or files has no `// Output:` and is only compiled. An `Example` that names no exported identifier is `Example_something`, or `go vet` rejects it. Package doc comments stay short and point at the READMEs, since Go cannot embed a README into them.
- The agent skill, `skills/using-laravel-codicefiscale/SKILL.md`, is embedded as `laravelcf.Skill` and installed by `codice-fiscale:install-skill`. It describes the Go API only, in the glossary's terms. **Update it whenever the public API of either module changes** (a renamed, added or removed exported identifier, option, env variable or command flag), and keep its description in step. `install_skill_test.go` checks it has no PHP syntax and uses the glossary's terms.
- `laravelcf.FakeCodiceFiscale` may use only `factory.Faker`'s public methods, so that seeding the faker keeps it reproducible; keep it on top of the core's `faker` subpackage.
- Laravel for Go (`go.laravel.com`) is a beta: read its source and bundled `docs/*.md` from the module cache (`$(go env GOMODCACHE)/go.laravel.com@<version>/`) rather than trusting memory.
- Read `CONTEXT.md` and the relevant `docs/adr/*.md` before making domain-level changes; see `docs/agents/domain.md` for the consumer rules. Use the glossary's terms exactly.
- The glossary is shared by the PHP, Rust and Go packages. A change to a term is made in all three `CONTEXT.md` files. This is a rule for maintainers, not enforced by CI.
- Commit messages never mention authors: no `Co-Authored-By:` trailers or similar attribution lines.

## Releasing

Tags are `codicefiscale/vX.Y.Z` (core) and `vX.Y.Z` (adapter). The compatibility table in `README.md` must name the versions. Order:

1. Merge to `main`; CI is green.
2. Tag and push the core: `git tag codicefiscale/vX.Y.Z && git push origin codicefiscale/vX.Y.Z`.
3. Wait for the module proxy: `GOWORK=off go list -m github.com/robertogallea/laravel-codicefiscale-go/codicefiscale@vX.Y.Z` (run from the repo root) must succeed. The proxy can cache a miss for a few minutes, so retry rather than re-tag. `sum.golang.org` lags the proxy: after the v0.1.0 core tag it returned 404 for about 8 minutes, so `go get` and `go mod tidy` in step 4 fail on the checksum lookup until it catches up. Wait and retry; do not re-tag and do not set `GONOSUMDB`/`GOFLAGS=-insecure` to get past it.
4. Make sure the adapter's `go.mod` requires that version (`GOWORK=off go get github.com/robertogallea/laravel-codicefiscale-go/codicefiscale@vX.Y.Z`), then `GOWORK=off go mod tidy` and commit `go.mod` and `go.sum`. There must be no `replace`. If you ever served the core from a local fake proxy or `file://` `GOPROXY` to rehearse, purge that module from the cache first (`go clean -modcache`, or delete `$(go env GOMODCACHE)/cache/download/github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/@v/` and the extracted `codicefiscale@vX.Y.Z` directory): a stale entry has a different hash from the real tag and fails with a checksum mismatch against `sum.golang.org`. Update the `go.work` replace line to the same version if you keep working in the workspace.
5. Run the gate: `.github/scripts/adapter-gowork-off.sh` (CI job `adapter-gowork-off`). It runs `go mod tidy -diff`, `go build`, `go vet` and `go test -race` with `GOWORK=off`, so the adapter is tested against the published core, not the workspace copy. It skips with a notice while the required core version is not on the proxy, and fails on a `v*` tag push in that case. Do not tag the adapter until it has actually run and passed, not skipped.
6. Tag and push the adapter: `git tag vX.Y.Z && git push origin vX.Y.Z`.
7. Confirm on pkg.go.dev that both modules show the new version (request it with `GOPROXY=https://proxy.golang.org go list -m github.com/robertogallea/laravel-codicefiscale-go@vX.Y.Z` if it is slow).

`codicefiscale/internal/sqltest` is never tagged or published: it is a nested module, and a nested module's directory is excluded from its parent's zip (`golang.org/x/mod/zip` drops any subdirectory with a `go.mod`). The same rule keeps `codicefiscale/` out of the adapter's zip. Checked with `modzip.CreateFromDir`: neither zip contains `sqltest` or a nested `go.mod`.

## Agent skills

### Issue tracker

Issues live on GitHub (`robertogallea/laravel-codicefiscale-go`), via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
