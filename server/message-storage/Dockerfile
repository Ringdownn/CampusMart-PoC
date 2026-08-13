# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f message-storage/Dockerfile -t campusmart.message.storage .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY message-storage/ ./message-storage/

WORKDIR /src/message-storage
RUN go mod download && go build -o /out/campusmart.message.storage .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.message.storage /app/bin/campusmart.message.storage
COPY message-storage/conf/ /app/conf/
CMD ["/app/bin/campusmart.message.storage"]
