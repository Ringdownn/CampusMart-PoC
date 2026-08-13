#!/usr/bin/env bash
# Regenerate kitex code for wallet-storage. Run from this directory.
kitex -module campusmart/wallet-storage -service campusmart.wallet.storage -I ../idl ../idl/wallet_storage.thrift
