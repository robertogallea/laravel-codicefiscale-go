# The birthplace repository is synchronous, takes no `context.Context`, and is served from memory; the adapter reloads it when the data changes

PHP's `BirthPlaceRepository` queries a SQLite file on every call (PHP ADR-0004). In Go the whole birthplace dataset, about 20k rows and read-only between updates, fits in memory, so a lookup never does I/O and has nothing to cancel. The core's repository is therefore a **synchronous interface without `context.Context`**, and the core ships an in-memory implementation. Users can supply their own implementation through the interface. The adapter loads the dataset at boot and, on a framework tick, checks the dataset file and swaps in a freshly loaded repository through an `atomic.Pointer`, so lookups never block. That keeps PHP's "run the update command, and the new data applies without a restart" behaviour.

## Considered Options

- **A repository interface taking `context.Context`**: follows the usual Go habit for anything that may do I/O, but forces a context through every parse, validate and match call for a lookup in memory, and no caller could use it for anything.
- **A synchronous interface with a blocking DB query on each call**: reintroduces a database dependency in the core and blocks goroutines on I/O inside what looks like a pure function.
- **Swap the repository under a mutex**: simpler to read, but every lookup would take the lock; an atomic pointer to an immutable repository costs one load.
