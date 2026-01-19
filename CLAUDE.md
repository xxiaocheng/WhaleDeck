# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

WhaleDeck 是一个 Docker 管理面板，提供 Web 界面管理容器、镜像、Compose 项目、网络和数据卷。

## Tech Stack

- **Backend**: Go 1.24 + Gin + Docker Engine SDK + WebSocket (gorilla/websocket)
- **Frontend**: Vue 3 + Vite 7 + Element Plus + Tailwind CSS 4 + Pinia + ECharts + xterm.js
- **i18n**: vue-i18n (中/英双语，文案位于 `web/src/locales/`)

## Commands

```bash
# 开发环境（同时启动前后端）
./scripts/dev.sh

# 单独启动前端 (localhost:5173)
cd web && npm run dev

# 单独启动后端 (localhost:8080)
go run main.go

# 构建
make build              # 完整构建
make frontend-build     # 仅前端
make backend-build      # 仅后端

# 测试
make test               # 运行所有测试
go test -v ./...        # 仅后端测试
go test -v ./backend/service/...  # 测试特定包

# Docker
make docker-build       # 构建镜像
make docker-run         # 运行容器

# 代码质量
make fmt                # 格式化
make lint               # 检查
```

## Architecture

### Backend (`backend/`)

分层架构：`main.go` → `router/` → `handler/` → `service/` → Docker SDK

| 目录 | 职责 |
|------|------|
| `handler/` | HTTP 请求处理，参数校验，响应封装 |
| `service/` | 业务逻辑，Docker API 调用 |
| `model/` | 数据结构定义 |
| `middleware/` | 请求 ID、日志等中间件 |
| `storage/` | Compose 项目文件存储 |
| `config/` | 配置管理（单例） |

服务依赖链：`OverviewService` 依赖 `ImageService`；`ComposeService` 依赖 `ComposeStorage`

### Frontend (`web/src/`)

| 目录 | 职责 |
|------|------|
| `views/` | 页面组件（Dashboard, Containers, Images, Projects, Networks, Volumes, Settings） |
| `api/` | 后端 API 调用封装 |
| `stores/` | Pinia 状态管理 |
| `locales/` | i18n 语言包 |

### API Routes

所有 API 以 `/api/v1` 为前缀：
- `/overview/*` - 系统概览
- `/containers/*` - 容器 CRUD + 日志/终端/统计
- `/images/*` - 镜像管理 + 拉取/更新进度
- `/composes/*` - Compose 项目管理
- `/networks/*`, `/volumes/*`, `/registries/*`
- `/ws`, `/ws/stats` - WebSocket 实时数据

### WebSocket

- `/api/v1/ws/stats` - 系统资源实时监控
- `/api/v1/containers/:id/terminal` - 容器终端
- `/api/v1/containers/:id/logs/stream` - 日志流

## Environment Variables

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 服务端口 |
| `GIN_MODE` | `debug` | Gin 模式 |
| `DOCKER_HOST` | `unix:///var/run/docker.sock` | Docker Socket |
| `BASE_DATA_DIR` | - | 数据目录（开发时设置） |

## Key Patterns

- 前端开发时 Vite 代理 `/api` 到后端 8080 端口
- Element Plus 组件自动导入（unplugin-vue-components）
- Vue/Vue Router/Pinia API 自动导入（unplugin-auto-import）
- 路由标题通过 `meta.titleKey` + i18n 自动设置
