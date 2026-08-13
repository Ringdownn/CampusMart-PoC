#!/usr/bin/env bash
# Regenerate kitex code for payment-storage. Run from this directory.
kitex -module campusmart/payment-storage -service campusmart.payment.storage -I ../idl ../idl/payment_storage.thrift
