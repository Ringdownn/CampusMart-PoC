#!/usr/bin/env bash
# Regenerate kitex code for message-storage. Run from this directory.
kitex -module campusmart/message-storage -service campusmart.message.storage -I ../idl ../idl/message_storage.thrift
