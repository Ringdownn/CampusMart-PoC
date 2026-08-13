#!/usr/bin/env bash
# Regenerate kitex code for user-service. Run from this directory.
kitex -module campusmart/user-service -service campusmart.user.service -I ../idl ../idl/user.thrift
