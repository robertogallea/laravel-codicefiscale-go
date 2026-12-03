#!/usr/bin/env bash
# Builds and tests the adapter with GOWORK=off, against the core version its
# go.mod requires, so it is checked against the published core and not the
# workspace copy. Run from the repository root.
#
# The check can only pass once codicefiscale/vX.Y.Z is tagged and on the module
# proxy. Until then it skips with a notice and exits 0, unless
# REQUIRE_PUBLISHED_CORE=1 (set on adapter tag pushes), where a missing core
# fails the job: the adapter must never be tagged before its core is public.
set -euo pipefail

core=github.com/robertogallea/laravel-codicefiscale-go/codicefiscale
export GOWORK=off

version="$(go mod edit -json | jq -r --arg m "$core" '.Require[]? | select(.Path == $m) | .Version')"
if [ -z "$version" ]; then
  echo "::error::go.mod has no require of ${core}" >&2
  exit 1
fi

if ! go list -m "${core}@${version}" >/dev/null 2>&1; then
  missing="${core}@${version} is not on the module proxy yet"
  if [ "${REQUIRE_PUBLISHED_CORE:-0}" = 1 ]; then
    echo "::error::${missing}, so the adapter cannot be tagged. Tag codicefiscale/${version}, wait for the proxy, then re-run." >&2
    exit 1
  fi
  echo "::notice::${missing}; skipping the GOWORK=off check. Tag codicefiscale/${version}, wait for the proxy, then re-run."
  exit 0
fi

echo "Checking the adapter against ${core}@${version}"
go mod tidy -diff
go build ./...
go vet ./...
go test -race ./...
