#!/usr/bin/env bash
# Regenerate all kitex code from server/idl. Run from the server/ directory.
set -eu

# server-side stubs: <dir>:<psm>:<idl>
SERVERS="
user-storage:campusmart.user.storage:user_storage.thrift
goods-storage:campusmart.goods.storage:goods_storage.thrift
notification-storage:campusmart.notification.storage:notification_storage.thrift
message-storage:campusmart.message.storage:message_storage.thrift
trade-storage:campusmart.trade.storage:trade_storage.thrift
payment-storage:campusmart.payment.storage:payment_storage.thrift
wallet-storage:campusmart.wallet.storage:wallet_storage.thrift
user-service:campusmart.user.service:user.thrift
goods-service:campusmart.goods.service:goods.thrift
notification-service:campusmart.notification.service:notification.thrift
message-service:campusmart.message.service:message.thrift
trade-service:campusmart.trade.service:trade.thrift
payment-service:campusmart.payment.service:payment.thrift
wallet-service:campusmart.wallet.service:wallet.thrift
search-service:campusmart.search.service:search.thrift
"

# client-only stubs: <dir>:<idl>
CLIENTS="
user-service:user_storage.thrift
goods-service:goods_storage.thrift
goods-service:user.thrift
goods-service:search.thrift
notification-service:notification_storage.thrift
message-service:message_storage.thrift
message-service:user.thrift
message-service:goods.thrift
trade-service:trade_storage.thrift
trade-service:goods.thrift
trade-service:payment.thrift
payment-service:payment_storage.thrift
wallet-service:wallet_storage.thrift
gateway:user.thrift
gateway:goods.thrift
gateway:notification.thrift
gateway:message.thrift
gateway:trade.thrift
gateway:payment.thrift
gateway:wallet.thrift
gateway:search.thrift
"

for row in $SERVERS; do
  dir="${row%%:*}"; rest="${row#*:}"
  psm="${rest%%:*}"; idl="${rest#*:}"
  echo "=== server stub: $dir <- $idl ==="
  (cd "$dir" && kitex -module "campusmart/$dir" -service "$psm" -I ../idl "../idl/$idl")
done

for row in $CLIENTS; do
  dir="${row%%:*}"; idl="${row#*:}"
  echo "=== client stub: $dir <- $idl ==="
  (cd "$dir" && kitex -module "campusmart/$dir" -I ../idl "../idl/$idl")
done

echo "CODEGEN OK"
