# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f goods-service/Dockerfile -t campusmart.goods.service .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY goods-service/ ./goods-service/

WORKDIR /src/goods-service
RUN go mod download && go build -o /out/campusmart.goods.service .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.goods.service /app/bin/campusmart.goods.service
COPY goods-service/conf/ /app/conf/
CMD ["/app/bin/campusmart.goods.service"]
