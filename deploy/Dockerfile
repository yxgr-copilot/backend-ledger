# ============================================================
# Dockerfile - ledger-app后端服务镜像构建
# 多阶段构建：编译 -> 运行
# ============================================================

# ---- 阶段1: 编译 ----
FROM golang:1.22-alpine AS builder

# 设置工作目录
WORKDIR /build

# 复制依赖文件（利用Docker缓存层）
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 编译为静态二进制文件
# CGO_ENABLED=0 确保静态链接
# -ldflags="-s -w" 去除调试信息，减小体积
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o ledger-server ./cmd/server/

# ---- 阶段2: 运行 ----
FROM alpine:3.19

# 安装必要的系统依赖
RUN apk --no-cache add ca-certificates tzdata

# 设置时区为上海
ENV TZ=Asia/Shanghai

# 创建非root用户
RUN adduser -D -g '' appuser

# 创建工作目录
WORKDIR /app

# 从编译阶段复制二进制文件
COPY --from=builder /build/ledger-server .

# 复制配置文件
COPY config/config.yaml ./config/config.yaml

# 创建日志目录
RUN mkdir -p logs && chown -R appuser:appuser /app

# 切换到非root用户
USER appuser

# 暴露端口
EXPOSE 8080

# 启动命令
ENTRYPOINT ["./ledger-server"]
