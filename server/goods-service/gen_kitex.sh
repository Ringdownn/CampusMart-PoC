#!/usr/bin/env bash
# Regenerate kitex code for goods-service. Run from this directory.
kitex -module campusmart/goods-service -service campusmart.goods.service -I ../idl ../idl/goods.thrift
