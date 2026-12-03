# Test data

`golden/` is the golden corpus (ADR-0009): `structural.json`, `domain.json` and the PHP `fixtures/` the domain cases are built from.

It is exported from the PHP package `robertogallea/laravel-codicefiscale` 3.3.0 at commit `a66afc919befbb6b8e5a038d39ee76759959687c` (see each file's `header`), by `tools/golden-corpus/export.php` in the PHP repository, and copied here unchanged.

Never edit these files by hand. To change what parity means, regenerate them from PHP and copy the result over.

## `places.json`

The birthplace dataset (ADR-0014) the domain golden sections run against, so a test needs no source parser. It is built by the Rust port's core from the PHP fixtures in `golden/fixtures/`, never by this module, and is not edited by hand.

It was produced by `build_places.rs`, a throwaway Cargo program (edition 2024) that calls `sources::build_dataset` of the Rust crate `codicefiscale` (feature `sources`, Rust repository at commit `411aff0`) on the four fixtures, with every download date set to `2026-11-16`, as the Rust adapter's `tests/support/mod.rs` builds it. Its `Cargo.toml` depends on the crate by path:

```toml
[dependencies]
codicefiscale = { path = "<rust repo>/crates/codicefiscale", features = ["sources"] }
```

Run it as `cargo run -- places.json`. The file has 563 domestic and 285 foreign records, written by `serde_json::to_string`: compact, with no trailing newline (`.gitattributes` keeps git from changing line endings).

`TestDatasetRoundTripIsByteIdentical` loads it and saves it again and requires identical bytes: the cross-port format check. `TestGoldenDataset` pins its records, in order, to the `dataset` section of `golden/domain.json`.
