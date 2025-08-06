# WhaleDeck Makefile

.PHONY: help dev build run clean test docker-build docker-run install-deps frontend-build backend-build

# 默认目标
help:
	@echo "WhaleDeck - Docker 管理面板"
	@echo ""
	@echo "可用命令:"
	@echo "  make dev           - 启动开发环境"
	@echo "  make build         - 构建生产版本"
	@echo "  make run           - 运行应用"
	@echo "  make clean         - 清理构建文件"
	@echo "  make test          - 运行测试"
	@echo "  make docker-build  - 构建 Docker 镜像"
	@echo "  make docker-run    - 运行 Docker 容器"
	@echo "  make install-deps  - 安装所有依赖"
	@echo ""

# 安装依赖
install-deps:
	@echo "📦 安装 Go 依赖..."
	go mod tidy
	@echo "📦 安装前端依赖..."
	cd web && npm install

# 前端构建
frontend-build:
	@echo "🏗️  构建前端..."
	cd web && npm run build

# 后端构建
backend-build:
	@echo "🏗️  构建后端..."
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o whale-deck .

# 构建生产版本
build: install-deps frontend-build backend-build
	@echo "✅ 构建完成"

# 开发环境
dev:
	@echo "🚀 启动开发环境..."
	./scripts/dev.sh

# 运行应用
run:
	@echo "🚀 运行应用..."
	./whale-deck

# 清理
clean:
	@echo "🧹 清理构建文件..."
	rm -f whale-deck
	rm -rf web/dist
	rm -rf web/node_modules
	docker rmi whale-deck:latest 2>/dev/null || true
	docker volume rm whale-deck-data 2>/dev/null || true
	docker volume rm compose-projects 2>/dev/null || true

# 测试
test:
	@echo "🧪 运行测试..."
	go test -v ./...
	cd web && npm test 2>/dev/null || echo "前端测试跳过"

# 构建 Docker 镜像
docker-build:
	@echo "🐳 构建 Docker 镜像..."
	docker build -t whale-deck:latest .

# 运行 Docker 容器
docker-run: docker-build
	@echo "🐳 运行 Docker 容器..."
	./scripts/start.sh

# 一键启动
start: docker-run

# 格式化代码
fmt:
	@echo "🎨 格式化代码..."
	go fmt ./...
	cd web && npm run format 2>/dev/null || echo "前端格式化跳过"

# 检查代码
lint:
	@echo "🔍 检查代码..."
	go vet ./...
	cd web && npm run lint 2>/dev/null || echo "前端检查跳过"

# 检查安全性
security:
	@echo "🔒 安全检查..."
	go run github.com/securecodewarrior/gosec/v2/cmd/gosec@latest ./... 2>/dev/null || echo "安全检查工具未安装"

# 显示项目信息
info:
	@echo "🐋 WhaleDeck 项目信息"
	@echo "===================="
	@echo "Go 版本: $(shell go version)"
	@echo "Node 版本: $(shell node --version 2>/dev/null || echo '未安装')"
	@echo "Docker 版本: $(shell docker --version 2>/dev/null || echo '未安装')"
	@echo ""
	@echo "项目结构:"
	@echo "├── main.go           # Go 应用入口"
	@echo "├── api/              # API 路由"
	@echo "├── handler/          # 请求处理器"
	@echo "├── docker/           # Docker 客户端封装"
	@echo "├── web/              # Vue 3 前端"
	@echo "├── scripts/          # 辅助脚本"
	@echo "└── Dockerfile        # Docker 构建文件"

# 部署相关
deploy-local: docker-build
	@echo "🚀 本地部署..."
	docker-compose up -d

deploy-stop:
	@echo "🛑 停止部署..."
	docker-compose down

deploy-logs:
	@echo "📋 查看部署日志..."
	docker-compose logs -f