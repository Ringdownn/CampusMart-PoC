#!/usr/bin/env bash
# Regenerate the downstream kitex clients this BFF calls. Run from this directory.
for t in user goods notification message trade payment wallet search; do
  kitex -module campusmart/campusmart_api -I ../idl "../idl/${t}.thrift"
done
