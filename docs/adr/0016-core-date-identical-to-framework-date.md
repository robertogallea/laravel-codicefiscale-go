# The core has its own `Date` type, with the same fields as `go.laravel.com/date.Date`

Birth dates, reference dates and era boundaries are civil dates, and `time.Time` is the wrong tool: it carries a time of day and a location, and comparing or serializing it invites time-zone bugs. The core cannot import `go.laravel.com/date` (ADR-0008), so it defines `codicefiscale.Date`, a struct with exactly the framework type's fields: `Year int`, `Month time.Month` and `Day int`. Go allows a plain type conversion between struct types with identical underlying types, so the adapter hands framework dates to the core and back without a helper or a copy. An adapter test pins that the conversion compiles, so a framework change to the struct fails the build there and not in an app.

The core never reads a clock: every operation that depends on "today" takes an explicit reference date, as in the golden corpus (ADR-0009).

## Considered Options

- **`time.Time` in the public API**: familiar, but every comparison would have to normalize the time of day and zone, and a `Date` serialized in a local zone could shift by a day.
- **The framework's `date.Date` in the core**: removes the duplicate type but breaks the core's no-dependency rule (ADR-0008).
- **A distinct type with its own conversion functions**: the adapter would need a helper in every place that passes a date, and the two types could drift apart unnoticed. Identical fields make drift a compile error.
