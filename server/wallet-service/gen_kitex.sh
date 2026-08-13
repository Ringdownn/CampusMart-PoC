#!/usr/bin/env bash
# Regenerate kitex code for wallet-service. Run from this directory.
kitex -module campusmart/wallet-service -service campusmart.wallet.service -I ../idl ../idl/wallet.thrift
