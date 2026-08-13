#!/usr/bin/env bash
# Regenerate kitex code for goods-storage. Run from this directory.
kitex -module campusmart/goods-storage -service campusmart.goods.storage -I ../idl ../idl/goods_storage.thrift
