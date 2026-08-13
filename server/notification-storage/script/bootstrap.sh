#!/usr/bin/env bash
CURDIR=$(cd $(dirname $0); pwd)
export PSM=${PSM:-campusmart.notification.storage}
export KITEX_CONF_DIR="$CURDIR/conf"
export KITEX_LOG_DIR="${RUNTIME_LOGDIR:-$CURDIR/log}"
mkdir -p "$KITEX_LOG_DIR"
exec "$CURDIR/bin/campusmart.notification.storage"
