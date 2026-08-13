# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f payment-service/Dockerfile -t campusmart.payment.service .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY payment-service/ ./payment-service/

WORKDIR /src/payment-service
RUN go mod download && go build -o /out/campusmart.payment.service .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.payment.service /app/bin/campusmart.payment.service
COPY payment-service/conf/ /app/conf/
CMD ["/app/bin/campusmart.payment.service"]
