#!/usr/bin/env bash
# Sync third-party dependency versions across every service module and tidy them.
# Run from the server/ directory.
set -u

MODULES="pkg user-storage goods-storage notification-storage message-storage trade-storage payment-storage wallet-storage user-service goods-service notification-service message-service trade-service payment-service wallet-service search-service campusmart_api"

export GOFLAGS=""
export GOSUMDB=${GOSUMDB:-off}

fail=0
for m in $MODULES; do
  [ -f "$m/go.mod" ] || continue
  printf '=== %s ===\n' "$m"
  (cd "$m" && GOWORK=off go mod tidy) || fail=1
done

exit $fail
