#!/bin/bash

# WhaleDeck 开发环境启动脚本

set -e




echo "🐋 WhaleDeck - 开发环境"
echo "====================="

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装。请先安装 Go 1.21+"
    exit 1
fi

# 检查 Node.js 环境
if ! command -v node &> /dev/null; then
    echo "❌ Node.js 未安装。请先安装 Node.js 18+"
    exit 1
fi

# 检查 Docker 环境
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装。请先安装 Docker"
    exit 1
fi

echo "✅ 开发环境检查通过"

# 安装 Go 依赖
echo "📦 安装 Go 依赖..."
go mod tidy

# 安装前端依赖
echo "📦 安装前端依赖..."
cd web
if [ ! -d "node_modules" ]; then
    npm install
fi

echo "🚀 启动开发服务器..."

# 启动前端开发服务器（后台）
echo "🌐 启动前端开发服务器 (http://localhost:5173)..."
npm run dev &
FRONTEND_PID=$!

# 切换回根目录
cd ..

# 等待前端服务器启动
sleep 3

# 启动后端服务器
echo "🔧 启动后端开发服务器 (http://localhost:8080)..."

# 设置环境变量
export AUTH_ENABLED=false
export JWT_SECRET=dev-secret-key
export GIN_MODE=debug
export LOG_LEVEL=debug
export PORT=8080
export BASE_DATA_DIR=/Volumes/2T/Developer/WhaleDeck/data
go run main.go &
BACKEND_PID=$!

echo ""
echo "✅ 开发环境启动成功！"
echo ""
echo "🌐 前端开发服务器: http://localhost:5173"
echo "🔧 后端 API 服务器: http://localhost:8080"
echo "📊 API 文档: http://localhost:8080/api/v1"
echo ""
echo "🛑 按 Ctrl+C 停止所有服务"

# 捕获中断信号并清理进程
cleanup() {
    echo ""
    echo "🛑 正在停止开发服务器..."
    kill $FRONTEND_PID 2>/dev/null || true
    kill $BACKEND_PID 2>/dev/null || true
    echo "✅ 开发服务器已停止"
    exit 0
}

trap cleanup SIGINT SIGTERM

# 等待进程结束
wait $BACKEND_PID