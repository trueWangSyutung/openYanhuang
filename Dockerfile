# 构建阶段
FROM golang:1.22-alpine AS builder

ENV GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=sum.golang.google.cn

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git

# 复制go.mod和go.sum
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o main ./cmd/server

# 运行阶段
FROM alpine:latest

WORKDIR /app

# 安装必要的包并创建非 root 运行用户
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

# 从构建阶段复制二进制文件
COPY --from=builder --chown=app:app /app/main .

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health >/dev/null || exit 1

# 以非 root 用户运行，配置通过环境变量注入
USER app

CMD ["./main"]
