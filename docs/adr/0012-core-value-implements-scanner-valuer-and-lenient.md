# The core's codice fiscale value implements `sql.Scanner` and `driver.Valuer`; `Lenient` reads invalid stored values as not valid

PHP's cast reads invalid stored data as `null`, so that legacy rows never stop a model from loading, and refuses to write invalid data. Laravel for Go models map fields through `database/sql`, so a field type that implements `sql.Scanner` and `driver.Valuer` works in any `database/sql` code, framework models included. The core can do this with the standard library alone, so it needs no adapter column type and the core doesn't depend on the framework (ADR-0008).

The plain `CodiceFiscale` value stays strict: scanning an invalid value is an error, and writing stores the same normalized form PHP does, so a shared database reads identically from PHP, Rust and Go. `Lenient` is a separate core type wrapping the same value: scanning an invalid stored value gives a not-valid `Lenient` and no error, so the model still loads. `Lenient` is shaped like `sql.NullString`: a `Valid` flag plus the `CodiceFiscale` value. On the read side NULL, a non-text value and an invalid string all give a not-valid `Lenient` with no error. On the write side a not-valid `Lenient` is stored as NULL, whatever its value field holds, and a valid one is stored in the same normalized form as the strict type. Writing never produces an invalid string: the zero `CodiceFiscale` is refused with an error, as PHP's cast refuses invalid data, and a strict field never stores NULL (scanning NULL into one is an error; use `*CodiceFiscale` or `Lenient` for a nullable column). The distinction lives in the type, the same way the Rust adapter's `LenientCodiceFiscaleColumn` expresses it, and not in a flag.

## Considered Options

- **An adapter-owned column type, as in Rust**: Rust needs it because of the orphan rule on the framework's `Decode`/`Value` traits. Go has no such rule, and the standard interfaces already suffice, so a wrapper would only add a second type for users to learn.
- **One type with a lenient mode switch**: a flag set at scan time would have to be remembered by the value, and a strict field could silently become lenient. Two types make the choice visible in the model struct.
- **Make the plain value lenient**: rejected, a strict value is what a caller expects after `Parse`, and a silent not-valid state would hide bad input.

## Consequences

The SQL round-trip test runs against in-memory SQLite in a separate test-only module, so the driver never becomes a requirement of the core (see `AGENTS.md`).
