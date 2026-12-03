# Two modules in one repo: a core with no third-party dependency and a thin Laravel for Go adapter

The PHP package keeps a framework-agnostic core namespace and a Laravel layer in one Composer package (PHP ADR-0002). The Go port splits these into two Go modules in one repository. The core, `github.com/robertogallea/laravel-codicefiscale-go/codicefiscale` (package `codicefiscale`), has no framework dependency and no third-party dependency at all, so its non-test build has no requirements: parsing, generation, validation, matching, omocodia and the `BirthPlaceRepository` contract. The adapter, `github.com/robertogallea/laravel-codicefiscale-go` (package `laravelcf`), integrates it with Laravel for Go (`go.laravel.com`). The core is useful on its own (`net/http` services, CLIs, WASM), and Laravel for Go shipped its first beta on 2026-12-02, so its API will keep changing. Keeping it out of the core means framework churn only forces releases of the adapter.

A committed `go.work` ties the modules together for development; no `go.mod` has a `replace` directive (`go.work` carries one workspace-only line for the unpublished core version, see `AGENTS.md`). Tags are `codicefiscale/vX.Y.Z` for the core and `vX.Y.Z` for the adapter. A release tags the core, bumps the adapter's requirement, then tags the adapter. CI also runs the adapter with `GOWORK=off` before a release, so it is tested against the published core and not the workspace copy. The core starts at v0.1.0 and goes to 1.0 once its API settles; the adapter stays 0.x and follows `go.laravel.com`.

The core's Go floor is 1.23 (range-over-func iterators, `math/rand/v2`), checked in CI together with builds for `wasip1/wasm` and `js/wasm`. The adapter needs Go 1.27, the framework's floor.

## Considered Options

- **One module, framework imported by the root package**: fewer moving parts, but every core user would download the framework and its dependencies, and core semver would be tied to the framework's churn.
- **Two repositories**: cleaner module boundaries, but the golden corpus, glossary and ADRs would have to be kept in step across repos, and a change touching both modules would need two pull requests.
- **Two modules in one repo with `replace` directives**: works locally, but `replace` is ignored by consumers and hides version mismatches that `go.work` plus the `GOWORK=off` run in CI would catch.
