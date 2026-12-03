# codicefiscale (Go)

Italian *codice fiscale* parsing, generation, validation and omocodia handling for Go, ported from the PHP package [`robertogallea/laravel-codicefiscale`](https://github.com/robertogallea/laravel-codicefiscale) 3.x. The full plan is in the spec, [issue #1](https://github.com/robertogallea/laravel-codicefiscale-go/issues/1).

This repository holds two Go modules (ADR-0008). Each has its own README, and every Go example in them is an `Example` function that `go test` compiles and, where it has an output, checks.

| Module | Purpose | README |
|---|---|---|
| `github.com/robertogallea/laravel-codicefiscale-go/codicefiscale` | Framework-agnostic core. No third-party dependency; builds for `wasip1/wasm` and `js/wasm`. | [`codicefiscale`](codicefiscale/README.md) |
| `github.com/robertogallea/laravel-codicefiscale-go` | Adapter for Laravel for Go (`go.laravel.com` v0.1.x, a beta): package, env config, validation rule, matching rules, the `codice-fiscale:update-places` and `codice-fiscale:install-skill` commands, dataset hot reload and a Faker helper. | [`ADAPTER.md`](ADAPTER.md) |

Start with the adapter README if you use Laravel for Go, and with the core README otherwise. Domain terms are defined in [`CONTEXT.md`](CONTEXT.md); decisions are in [`docs/adr`](docs/adr).

## Parity with PHP

Behaviour matches PHP `robertogallea/laravel-codicefiscale` **3.3.0**, commit `a66afc919befbb6b8e5a038d39ee76759959687c`, the version recorded in the header of the golden corpus in `codicefiscale/testdata/golden/`. Every corpus case is asserted by the Go tests (ADR-0009); regenerating the corpus from PHP is the only way to change what parity means. The core is released independently of the Laravel for Go beta, so a framework change only forces an adapter release.

### Compatibility

| Adapter | Core | `go.laravel.com` | PHP version | PHP commit |
|---|---|---|---|---|
| `v0.1.x` | `codicefiscale/v0.1.x` | `v0.1.x` | 3.3.0 | `a66afc919befbb6b8e5a038d39ee76759959687c` |

### Differences from PHP

- The core never reads a clock: `Parser`, `Validator` and `Matcher` take an explicit reference date. The adapter passes the framework clock's date.
- `codice-fiscale:update-places` has no `--municipalities-only` or `--countries-only`: the dataset is one file built from all four sources and written atomically.
- Sibling matching is one `Matches` rule per field, not a fluent `matching(...)` builder, because a Laravel for Go rule returns one message per rule.
- Message overrides are set in code, through package options, not in a config file, because the framework has none.
- Fake codici fiscali come from a free function over the framework's `Faker` (`laravelcf.FakeCodiceFiscale`), not a Faker provider method.
- The agent skill is installed on request by `codice-fiscale:install-skill`, not discovered by Boost, and there is no upgrade skill.
- Birthplace data is never bundled (ADR-0001); build it with the update command, or with the core's `sources` package.

## Framework version

The adapter is built against `go.laravel.com` **v0.1.1**, a beta, and needs Go 1.27, the framework's floor. The framework has no package auto-discovery, so the package is added to `Packages` by hand. Framework bumps are made by hand, and a breaking framework release brings an adapter minor release. The core builds with Go 1.23.

## Developing

Run `go test ./...` in each module: `codicefiscale/`, `codicefiscale/internal/sqltest` and the repository root. A README code block that is not the body of an `Example` function fails the tests (`readme_test.go` in the core and the adapter), and so does one in the agent skill, `skills/using-laravel-codicefiscale/SKILL.md`. The golden corpus is exported from the PHP repo; never edit it by hand. See [`AGENTS.md`](AGENTS.md) for the conventions in full.

## Releasing

Release order: merge, tag and push `codicefiscale/vX.Y.Z`, wait for the module proxy, make the adapter's `go.mod` require that version, run the `GOWORK=off` check (the `adapter-gowork-off` CI job), tag `vX.Y.Z`, confirm on pkg.go.dev. The exact commands are in [`AGENTS.md`](AGENTS.md).

## License

MIT.
