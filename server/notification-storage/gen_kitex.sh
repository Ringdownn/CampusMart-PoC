#!/usr/bin/env bash
# Regenerate kitex code for notification-storage. Run from this directory.
kitex -module campusmart/notification-storage -service campusmart.notification.storage -I ../idl ../idl/notification_storage.thrift
