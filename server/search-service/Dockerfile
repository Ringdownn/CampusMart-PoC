# Build from the server/ directory so the shared pkg module is in context:
#   docker build -f search-service/Dockerfile -t campusmart.search.service .
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git build-base
ENV GOPROXY=https://proxy.golang.org,direct GOFLAGS=-mod=mod CGO_ENABLED=0

WORKDIR /src
COPY pkg/ ./pkg/
COPY search-service/ ./search-service/

WORKDIR /src/search-service
RUN go mod download && go build -o /out/campusmart.search.service .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
WORKDIR /app
COPY --from=builder /out/campusmart.search.service /app/bin/campusmart.search.service
COPY search-service/conf/ /app/conf/
CMD ["/app/bin/campusmart.search.service"]
