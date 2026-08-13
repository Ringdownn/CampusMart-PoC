#!/usr/bin/env bash
# Regenerate kitex code for payment-service. Run from this directory.
kitex -module campusmart/payment-service -service campusmart.payment.service -I ../idl ../idl/payment.thrift
