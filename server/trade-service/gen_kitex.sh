#!/usr/bin/env bash
# Regenerate kitex code for trade-service. Run from this directory.
kitex -module campusmart/trade-service -service campusmart.trade.service -I ../idl ../idl/trade.thrift
