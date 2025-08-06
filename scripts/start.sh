#!/bin/bash

# WhaleDeck 启动脚本

set -e

echo "🐋 WhaleDeck - Docker 管理面板"
echo "================================"

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装。请先安装 Docker。"
    exit 1
fi

# 检查 Docker 是否运行
if ! docker info &> /dev/null; then
    echo "❌ Docker 守护进程未运行。请启动 Docker。"
    exit 1
fi

echo "✅ Docker 环境检查通过"

# 检查端口是否被占用
if lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo "⚠️  端口 8080 已被占用。"
    read -p "是否使用其他端口？(y/N): " use_other_port
    if [[ $use_other_port =~ ^[Yy]$ ]]; then
        read -p "请输入端口号: " custom_port
        PORT=${custom_port:-8080}
    else
        echo "❌ 启动取消"
        exit 1
    fi
else
    PORT=8080
fi

echo "🚀 正在启动 WhaleDeck..."

# 停止并删除已存在的容器
if docker ps -a --format "{{.Names}}" | grep -q "^whale-deck$"; then
    echo "🛑 停止现有的 WhaleDeck 容器..."
    docker stop whale-deck >/dev/null 2>&1
    docker rm whale-deck >/dev/null 2>&1
fi

# 构建镜像
echo "🔨 构建 Docker 镜像..."
docker build -t whale-deck:latest . >/dev/null 2>&1

if [ $? -eq 0 ]; then
    echo "✅ 镜像构建成功"
else
    echo "❌ 镜像构建失败"
    exit 1
fi

# 运行容器
echo "🏃 启动容器..."
docker run -d \
    --name whale-deck \
    -p $PORT:8080 \
    -v /var/run/docker.sock:/var/run/docker.sock \
    -v whale-deck-data:/tmp/whale-deck \
    -v compose-projects:/tmp/compose-projects \
    --restart unless-stopped \
    whale-deck:latest

if [ $? -eq 0 ]; then
    echo "✅ WhaleDeck 启动成功！"
    echo ""
    echo "🌐 访问地址: http://localhost:$PORT"
    echo "📊 API 地址: http://localhost:$PORT/api/v1"
    echo ""
    echo "📋 管理命令:"
    echo "  查看日志: docker logs -f whale-deck"
    echo "  停止服务: docker stop whale-deck"
    echo "  重启服务: docker restart whale-deck"
    echo ""
    echo "⚠️  安全提醒: WhaleDeck 需要访问 Docker Socket，请确保在可信环境中运行"
else
    echo "❌ 启动失败"
    exit 1
fi