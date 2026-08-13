#!/usr/bin/env bash
# Regenerate kitex code for message-service. Run from this directory.
kitex -module campusmart/message-service -service campusmart.message.service -I ../idl ../idl/message.thrift
