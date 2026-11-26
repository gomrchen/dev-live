# 多阶段构建：先编译再运行，镜像不含源码与工具链
FROM golang:1.25-alpine AS builder
WORKDIR /build
RUN apk add --no-cache git ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/go_server ./cmd/main.go

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -u 10001 appuser
COPY --from=builder /bin/go_server /usr/local/bin/go_server
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY config.yaml ./
COPY .env.example ./
USER appuser
ENV APP_ENV=production
ENV SERVER_ADDRESS=:8000
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8000/healthz || exit 1
ENTRYPOINT ["/usr/local/bin/go_server"]
