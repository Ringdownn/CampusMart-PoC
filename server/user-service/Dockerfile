# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f user-service/Dockerfile -t campusmart.user.service .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY user-service/ ./user-service/

WORKDIR /src/user-service
RUN go mod download && go build -o /out/campusmart.user.service .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.user.service /app/bin/campusmart.user.service
COPY user-service/conf/ /app/conf/
CMD ["/app/bin/campusmart.user.service"]
