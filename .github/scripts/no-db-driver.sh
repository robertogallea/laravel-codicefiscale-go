#!/usr/bin/env bash
# Fails if the adapter's non-test build imports a database driver.
# Run from the repository root. The framework offers each driver as an opt-in
# package (go.laravel.com/db/sqlite, ...), so an app that imports only
# go.laravel.com compiles none; the adapter must not opt in for its users.
set -euo pipefail

drivers=(
  github.com/jackc/pgx
  modernc.org/sqlite
  github.com/go-sql-driver/mysql
  github.com/mattn/go-sqlite3
  github.com/lib/pq
)

deps="$(go list -deps ./...)"
found=0
for d in "${drivers[@]}"; do
  if grep -E "^${d}(/|$)" <<<"$deps"; then
    echo "database driver in the adapter's import graph: ${d}" >&2
    found=1
  fi
done
exit "$found"
