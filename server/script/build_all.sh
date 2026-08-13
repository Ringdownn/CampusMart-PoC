#!/usr/bin/env bash
# Build every service module. Run from the server/ directory.
set -u

MODULES="pkg user-storage goods-storage notification-storage message-storage trade-storage payment-storage wallet-storage user-service goods-service notification-service message-service trade-service payment-service wallet-service search-service campusmart_api"

fail=0
for m in $MODULES; do
  [ -f "$m/go.mod" ] || continue
  printf '=== build %s ===\n' "$m"
  if ! (cd "$m" && GOWORK=off go build ./...); then
    fail=1
  fi
done

if [ $fail -ne 0 ]; then
  echo "BUILD FAILED"
  exit 1
fi
echo "BUILD OK"
