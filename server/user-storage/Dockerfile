# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f user-storage/Dockerfile -t campusmart.user.storage .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY user-storage/ ./user-storage/

WORKDIR /src/user-storage
RUN go mod download && go build -o /out/campusmart.user.storage .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.user.storage /app/bin/campusmart.user.storage
COPY user-storage/conf/ /app/conf/
CMD ["/app/bin/campusmart.user.storage"]
