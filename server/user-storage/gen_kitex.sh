#!/usr/bin/env bash
# Regenerate kitex code for user-storage. Run from this directory.
kitex -module campusmart/user-storage -service campusmart.user.storage -I ../idl ../idl/user_storage.thrift
