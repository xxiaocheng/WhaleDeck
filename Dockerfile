# 多阶段构建 Dockerfile for WhaleDeck

# 第一阶段：构建前端
FROM node:18-alpine AS frontend-builder

WORKDIR /app/web

# 复制前端依赖文件
COPY web/package.json web/package-lock.json* ./

# 安装前端依赖
RUN npm ci --only=production

# 复制前端源代码
COPY web/ ./

# 构建前端
RUN npm run build

# 第二阶段：构建后端
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app

# 安装构建依赖
RUN apk add --no-cache git ca-certificates tzdata

# 复制 Go 模块文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制后端源代码
COPY . .

# 构建 Go 应用
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o whale-deck .

# 第三阶段：最终镜像
FROM alpine:latest

# 安装运行时依赖
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    docker-cli \
    docker-compose

# 创建非 root 用户
RUN addgroup -g 1001 -S whale && \
    adduser -S whale -G whale -u 1001

# 设置工作目录
WORKDIR /app

# 从第一阶段复制前端构建产物
COPY --from=frontend-builder /app/web/dist ./web/dist

# 从第二阶段复制后端二进制文件
COPY --from=backend-builder /app/whale-deck ./

# 创建必要的目录
RUN mkdir -p /tmp/whale-deck /tmp/compose-projects && \
    chown -R whale:whale /app /tmp/whale-deck /tmp/compose-projects

# 切换到非 root 用户
USER whale

# 设置环境变量
ENV GIN_MODE=release
ENV PORT=8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/overview/summary || exit 1

# 暴露端口
EXPOSE 8080

# 启动应用
CMD ["./whale-deck"]