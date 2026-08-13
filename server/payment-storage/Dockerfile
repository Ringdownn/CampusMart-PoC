# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f payment-storage/Dockerfile -t campusmart.payment.storage .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY payment-storage/ ./payment-storage/

WORKDIR /src/payment-storage
RUN go mod download && go build -o /out/campusmart.payment.storage .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.payment.storage /app/bin/campusmart.payment.storage
COPY payment-storage/conf/ /app/conf/
CMD ["/app/bin/campusmart.payment.storage"]
