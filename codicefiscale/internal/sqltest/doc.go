// Package sqltest holds the database/sql round-trip test of the core's SQL
// storage (ADR-0012). It is a module of its own because its SQLite driver,
// modernc.org/sqlite, needs a newer Go than the core's floor and must not
// become a requirement of the core. Nothing imports it.
package sqltest
