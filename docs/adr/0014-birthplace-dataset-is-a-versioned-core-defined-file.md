# The birthplace dataset is a versioned JSON file defined by the core, byte-compatible with the Rust port's format v1

The PHP package stores birthplaces in a dedicated SQLite file that it queries on every call (PHP ADR-0004/0005). In the Go port the repository lives in memory (ADR-0010), so the stored dataset is only persistence. Laravel for Go packages should not touch the app's database, which PHP ADR-0004 forbids anyway. The dataset is therefore one JSON file whose format is defined and versioned by the core. Its header holds the format version, each source's download date, and the PHP parity version. It is written atomically with a temp file and rename, which is also the adapter's reload trigger. The core can load and save it, so non-Laravel users get the same pipeline. The adapter's default location is `storage/app/codicefiscale/places.json`, overridden by `CODICEFISCALE_DATASET_PATH`.

The Go core reads and writes the **same format v1** as the Rust core: same header, same field order, no HTML escaping of the output, so a file built by either port loads in the other and saving a loaded file again gives identical bytes. That is checked against a dataset the Rust port builds from the PHP fixtures, which is committed as testdata (ADR-0009). Loading a file with an unknown format version fails with a clear error.

## Considered Options

- **SQLite with PHP's two-table schema**: would let a PHP app and a Go app share one file, but adds a DB driver dependency to the core for data that is never queried in place.
- **Tables in the app's DB**: rejected for the same reason as in PHP ADR-0004.
- **A Go-specific format such as `encoding/gob`**: smaller and faster to load, but unreadable by the other ports and not diffable.
- **Let `encoding/json` write its defaults**: it escapes `<`, `>` and `&` as `<` and friends, which would make the bytes differ from the Rust output for no gain; the encoder disables HTML escaping.
