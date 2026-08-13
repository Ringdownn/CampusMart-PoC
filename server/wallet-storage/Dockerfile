# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f wallet-storage/Dockerfile -t campusmart.wallet.storage .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY wallet-storage/ ./wallet-storage/

WORKDIR /src/wallet-storage
RUN go mod download && go build -o /out/campusmart.wallet.storage .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.wallet.storage /app/bin/campusmart.wallet.storage
COPY wallet-storage/conf/ /app/conf/
CMD ["/app/bin/campusmart.wallet.storage"]
