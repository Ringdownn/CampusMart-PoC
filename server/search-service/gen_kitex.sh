#!/usr/bin/env bash
# Regenerate kitex code for search-service. Run from this directory.
kitex -module campusmart/search-service -service campusmart.search.service -I ../idl ../idl/search.thrift
