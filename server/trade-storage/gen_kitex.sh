#!/usr/bin/env bash
# Regenerate kitex code for trade-storage. Run from this directory.
kitex -module campusmart/trade-storage -service campusmart.trade.storage -I ../idl ../idl/trade_storage.thrift
