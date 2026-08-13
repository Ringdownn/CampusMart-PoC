#!/usr/bin/env bash
CURDIR=$(cd $(dirname $0); pwd)
export PSM=${PSM:-campusmart.api}
export HERTZ_CONF_DIR="$CURDIR/conf"
export HERTZ_LOG_DIR="${RUNTIME_LOGDIR:-$CURDIR/log}"
mkdir -p "$HERTZ_LOG_DIR"
exec "$CURDIR/bin/campusmart.api"
