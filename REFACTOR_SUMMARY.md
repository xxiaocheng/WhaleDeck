# WhaleDeck 项目重构总结

## 重构概述

本次重构将 WhaleDeck 项目从单一的 Go 应用重构为清晰的分层架构，提高了代码的可维护性和可扩展性。

## 新的目录结构

```
WhaleDeck/
├── backend/                    # Go 后端代码
│   ├── main.go                # 应用入口点
│   ├── go.mod                 # Go 模块定义
│   ├── config/                # 配置管理
│   │   └── config.go
│   ├── handler/               # HTTP 处理器层
│   │   ├── handler.go         # 主处理器结构体
│   │   ├── response.go        # 统一响应格式
│   │   ├── routes.go          # 路由定义
│   │   ├── auth.go            # 认证处理器
│   │   ├── compose.go         # Compose 项目处理器
│   │   ├── container.go       # 容器处理器
│   │   ├── image.go           # 镜像处理器
│   │   ├── network.go         # 网络处理器
│   │   ├── overview.go        # 总览处理器
│   │   ├── registry.go        # 镜像源处理器
│   │   └── volume.go          # 数据卷处理器
│   ├── service/               # 业务逻辑层
│   │   ├── docker_client.go   # Docker 客户端封装
│   │   ├── auth.go            # 认证服务
│   │   ├── compose.go         # Compose 项目服务
│   │   ├── container.go       # 容器服务
│   │   ├── image.go           # 镜像服务
│   │   ├── network.go         # 网络服务
│   │   ├── overview.go        # 总览服务
│   │   ├── registry.go        # 镜像源服务
│   │   └── volume.go          # 数据卷服务
│   ├── storage/               # 数据持久化层
│   │   └── compose.go         # Compose 项目存储
│   └── model/                 # 数据模型层
│       ├── auth.go            # 认证相关模型
│       ├── compose.go         # Compose 项目模型
│       ├── container.go       # 容器模型
│       ├── image.go           # 镜像模型
│       ├── network.go         # 网络模型
│       ├── overview.go        # 总览模型
│       ├── registry.go        # 镜像源模型
│       └── volume.go          # 数据卷模型
│
├── web/                       # 前端代码（保持不变）
└── ...                        # 其他文件

```

## 核心架构原则

### 1. 分层架构
- **Handler 层**: 处理 HTTP 请求和响应，包含 gin.Context，不包含业务逻辑
- **Service 层**: 核心业务逻辑，与 Docker Client 交互，不包含 HTTP 相关代码
- **Model 层**: 数据结构定义，供各层之间传递数据
- **Storage 层**: 数据持久化，处理文件和数据库操作

### 2. 依赖注入
所有依赖关系在 `main.go` 中初始化和组装：
```go
// 初始化服务层
imageService := service.NewImageService(dockerClient)
composeService := service.NewComposeService(dockerClient, composeStorage)
// ...

// 初始化处理器层
h := handler.NewHandler(
    imageService,
    composeService,
    // ...
)
```

### 3. 统一响应格式
所有 API 响应通过 `handler/response.go` 中的辅助函数生成：
```go
Success(c, data)
Error(c, http.StatusInternalServerError, "error message")
```

## 主要变更

### 1. 项目概念重命名
- 原来的 "projects" 概念全部重命名为 "composes"
- API 路径从 `/api/v1/projects` 改为 `/api/v1/composes`
- 文件名和结构体都相应更新

### 2. 代码组织优化
- 每个功能模块都有对应的 model、service、handler 文件
- 清晰的职责分离，便于维护和测试
- 统一的错误处理和响应格式

### 3. 依赖管理改进
- 模块化的服务初始化
- 明确的依赖关系
- 便于单元测试和模拟

## API 路径变更

| 原路径 | 新路径 | 说明 |
|--------|--------|------|
| `/api/v1/projects` | `/api/v1/composes` | Compose 项目列表 |
| `/api/v1/projects/:name` | `/api/v1/composes/:name` | Compose 项目详情 |
| `/api/v1/projects/:name/compose` | `/api/v1/composes/:name/compose` | Compose 文件内容 |
| `/api/v1/projects/:name/up` | `/api/v1/composes/:name/up` | 启动 Compose 项目 |
| `/api/v1/projects/:name/down` | `/api/v1/composes/:name/down` | 停止 Compose 项目 |

## 运行说明

### 开发环境
```bash
cd backend
go mod tidy
go run main.go
```

### 生产环境
```bash
cd backend
go build -o whale-deck main.go
./whale-deck
```

## 注意事项

1. **前端适配**: 前端代码需要相应更新 API 路径，将 `/projects` 改为 `/composes`
2. **环境变量**: 配置相关的环境变量保持不变
3. **数据兼容**: 现有的项目数据文件夹结构保持兼容
4. **依赖版本**: 检查并更新 Go 模块依赖到最新稳定版本

这次重构大大提高了代码的组织性和可维护性，为后续功能扩展打下了良好的基础。
