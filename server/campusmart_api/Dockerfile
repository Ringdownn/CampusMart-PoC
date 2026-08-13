# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f campusmart_api/Dockerfile -t campusmart.api .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY campusmart_api/ ./campusmart_api/

WORKDIR /src/campusmart_api
RUN go mod download && go build -o /out/campusmart.api .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.api /app/bin/campusmart.api
COPY campusmart_api/conf/ /app/conf/
CMD ["/app/bin/campusmart.api"]
