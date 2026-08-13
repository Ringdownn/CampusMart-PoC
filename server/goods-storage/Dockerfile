# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f goods-storage/Dockerfile -t campusmart.goods.storage .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY goods-storage/ ./goods-storage/

WORKDIR /src/goods-storage
RUN go mod download && go build -o /out/campusmart.goods.storage .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.goods.storage /app/bin/campusmart.goods.storage
COPY goods-storage/conf/ /app/conf/
CMD ["/app/bin/campusmart.goods.storage"]
