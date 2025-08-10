
# WhaleDeck - Docker 管理面板

一个现代化的 Docker 管理面板，提供清晰、美观的 Web 界面来管理 Docker 容器、镜像、项目（Compose）、网络和数据卷。

## 功能特性

### 🎯 核心功能
- **总览仪表板** - 系统状态监控和资源使用情况
- **容器管理** - 创建、启动、停止、重启、删除容器
- **镜像管理** - 拉取、删除、更新镜像
- **项目管理** - 基于 Docker Compose 的项目部署和管理
- **网络管理** - Docker 网络的创建和删除
- **数据卷管理** - 持久化存储管理
- **镜像源管理** - 自定义 Docker Registry 配置

### 🚀 技术特性
- **实时监控** - WebSocket 实时推送系统资源使用情况
- **响应式设计** - 适配桌面和平板设备
- **现代化 UI** - 基于 Element Plus 的美观界面
- **安全认证** - 镜像源凭证加密存储
- **容器终端** - 基于 WebSocket 的容器终端连接

## 技术栈

### 后端
- **Go 1.21** - 主要编程语言
- **Gin** - Web 框架
- **Docker Engine SDK** - Docker API 集成
- **WebSocket** - 实时通信
- **AES 加密** - 敏感信息加密

### 前端
- **Vue 3** - 前端框架
- **Vite** - 构建工具
- **Element Plus** - UI 组件库
- **ECharts** - 图表库
- **Pinia** - 状态管理

## 快速开始

### 使用 Docker 运行（推荐）

```bash
# 拉取镜像
docker pull whaledeck/whale-deck:latest

# 运行容器
docker run -d \
  --name whale-deck \
  -p 8080:8080 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  whaledeck/whale-deck:latest
```

### 使用 Docker Compose

创建 `docker-compose.yml` 文件：

```yaml
version: '3.8'

services:
  whale-deck:
    image: whaledeck/whale-deck:latest
    container_name: whale-deck
    ports:
      - "8080:8080"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - whale-deck-data:/tmp/whale-deck
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/api/v1/overview/summary"]
      interval: 30s
      timeout: 10s
      retries: 3

volumes:
  whale-deck-data:
```

运行：

```bash
docker-compose up -d
```

访问 `http://localhost:8080` 开始使用。

### 本地开发

#### 前置要求
- Go 1.21+
- Node.js 18+
- Docker

#### 克隆项目

```bash
git clone https://github.com/your-org/whale-deck.git
cd whale-deck
```

#### 环境配置

复制环境变量示例文件并根据需要修改：

```bash
cp env.example .env
```

主要配置项：

```bash
# 认证配置
AUTH_ENABLED=false          # 设置为 false 可跳过登录认证（仅开发环境）
JWT_SECRET=your-secret-key  # JWT 密钥，建议使用强密钥

# 服务器配置
PORT=8080                   # 服务端口
GIN_MODE=debug             # 运行模式

# Docker 配置
DOCKER_HOST=unix:///var/run/docker.sock
```

#### 启动开发服务器

**方式 1：使用脚本（推荐）**

```bash
# 禁用认证的快速启动
./scripts/dev-no-auth.sh

# 或者启用认证
./scripts/dev.sh
```

**方式 2：手动启动**

```bash
# 禁用认证
export AUTH_ENABLED=false
go run main.go

# 或者启用认证
export AUTH_ENABLED=true
go run main.go
```

#### 前端开发

```bash
cd web
npm install
npm run dev
```

访问 `http://localhost:5173` 查看前端页面。

### 认证说明

- **生产环境**：建议设置 `AUTH_ENABLED=true` 并配置强密码
- **开发环境**：可设置 `AUTH_ENABLED=false` 跳过登录步骤
- **JWT 密钥**：重启服务器后，如果 JWT_SECRET 发生变化，之前的登录状态会失效
- **持久化登录**：登录时勾选"记住我"可延长 token 有效期至 7 天

## 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `PORT` | `8080` | 服务器端口 |
| `GIN_MODE` | `debug` | Gin 运行模式 (`debug`/`release`) |
| `DOCKER_HOST` | `unix:///var/run/docker.sock` | Docker Socket 路径 |

## API 文档

### 核心端点

- `GET /api/v1/overview/summary` - 获取系统概览
- `GET /api/v1/containers` - 获取容器列表
- `POST /api/v1/containers` - 创建容器
- `GET /api/v1/images` - 获取镜像列表
- `POST /api/v1/images/pull` - 拉取镜像
- `GET /api/v1/projects` - 获取项目列表
- `POST /api/v1/projects` - 创建项目
- `GET /api/v1/networks` - 获取网络列表
- `GET /api/v1/volumes` - 获取数据卷列表
- `GET /api/v1/registries` - 获取镜像源配置

### WebSocket 端点

- `ws://localhost:8080/api/v1/ws` - 通用 WebSocket 连接
- `ws://localhost:8080/api/v1/ws/stats` - 系统资源监控

## 安全注意事项

⚠️ **重要安全提醒**

WhaleDeck 需要访问 Docker Socket (`/var/run/docker.sock`) 来管理 Docker，这意味着容器具有完整的 Docker 守护进程访问权限。请确保：

1. 只在可信环境中运行
2. 不要暴露到公网，除非配置了适当的认证和加密
3. 定期更新到最新版本
4. 监控容器日志以发现异常活动


### 国际化（i18n）

前端基于 `vue-i18n@9` 实现中英双语，默认中文；支持切换并持久化。

- 语言切换：在应用右上角选择 `中文 / English`
- 持久化：语言保存至 `localStorage: lang`
- 文案位置：`web/src/locales/{zh-CN,en-US}/index.ts`
- 懒加载：切换语言时按需加载对应语言包
- 路由标题：`meta.titleKey` + 自动设置 `document.title`

开发指令：

```bash
cd web
npm run dev
npm run i18n:scan # 扫描未国际化中文，输出 i18n-report.json
```

更多细节见 `web/docs/i18n-migration.md`。

## 贡献

欢迎提交 Issue 和 Pull Request！

### 开发指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件。

## 致谢

- [Docker](https://www.docker.com/) - 容器化平台
- [Gin](https://gin-gonic.com/) - Go Web 框架
- [Vue.js](https://vuejs.org/) - 前端框架
- [Element Plus](https://element-plus.org/) - UI 组件库
- [ECharts](https://echarts.apache.org/) - 图表库

---

Made with ❤️ for the Docker community