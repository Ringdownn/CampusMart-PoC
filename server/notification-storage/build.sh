#!/usr/bin/env bash
RUN_NAME="campusmart.notification.storage"
mkdir -p output/bin output/conf
cp script/* output/
cp conf/* output/conf/
chmod +x output/bootstrap.sh
go build -o output/bin/${RUN_NAME}
