#!/usr/bin/env bash
# Regenerate kitex code for notification-service. Run from this directory.
kitex -module campusmart/notification-service -service campusmart.notification.service -I ../idl ../idl/notification.thrift
