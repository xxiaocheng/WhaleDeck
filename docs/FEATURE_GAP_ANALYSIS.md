# WhaleDeck 功能差距分析报告

> 生成日期: 2026-01-17
> 对比基准: Portainer、Docker Desktop、Yacht 等主流 Docker 管理面板

---

## 一、执行摘要

WhaleDeck 当前实现了 Docker 管理面板约 **57%** 的核心功能。容器管理和镜像管理相对完善，但用户认证、高级网络管理、系统清理等关键功能缺失。

| 类别 | 已实现 | 部分实现 | 未实现 | 完成度 |
|------|-------|--------|-------|--------|
| 容器管理 | 10 | 2 | 0 | 83% |
| 镜像管理 | 8 | 2 | 2 | 67% |
| Compose 管理 | 6 | 1 | 2 | 67% |
| 网络管理 | 3 | 0 | 4 | 43% |
| 卷管理 | 3 | 0 | 3 | 50% |
| 系统功能 | 3 | 0 | 3 | 50% |
| 用户权限 | 0 | 0 | 4 | 0% |
| Registry 管理 | 4 | 0 | 2 | 67% |
| 高级功能 | 0 | 1 | 7 | 11% |
| 前端功能 | 2 | 0 | 2 | 50% |
| **总计** | **39** | **6** | **29** | **57%** |

---

## 二、详细功能对比

### 2.1 容器管理

| 功能 | 状态 | 实现位置 | 缺失点 |
|------|------|----------|--------|
| 列表查看 | ✅ | `handler/container.go:ListContainers` | - |
| 创建容器 | ✅ | `handler/container.go:CreateContainer` | 缺少 CPU/内存限制、网络模式、特权模式、日志驱动配置 |
| 启动/停止/重启 | ✅ | `handler/container.go` | - |
| 删除容器 | ✅ | `handler/container.go:DeleteContainer` | - |
| 更新配置 | ⚠️ | `handler/container.go:UpdateContainer` | 仅支持 Docker UpdateConfig 范围，不支持修改镜像 |
| 日志查看 | ✅ | `handler/container.go:GetContainerLogsTail` | - |
| 日志流 | ✅ | `handler/container.go:StreamContainerLogs` | WebSocket 实时流 |
| 容器终端 | ✅ | `handler/container.go:HandleTerminal` | 支持 bash/sh/ash，支持终端大小调整 |
| 统计信息 | ✅ | `handler/container.go:GetContainerStats` | 网络统计仅返回累计字节数 |
| 详情查看 | ✅ | `handler/container.go:GetContainer` | - |
| 环境变量 | ✅ | 创建时支持 | 不支持运行时修改 |
| 端口映射 | ✅ | 创建时支持 | - |
| 挂载卷 | ✅ | 创建时支持 | 不支持卷内容浏览 |
| **批量操作** | ❌ | - | 不支持批量启动/停止/删除 |
| **资源限制** | ❌ | - | 不支持 CPU/内存限制配置 |

### 2.2 镜像管理

| 功能 | 状态 | 实现位置 | 缺失点 |
|------|------|----------|--------|
| 列表查看 | ✅ | `handler/image.go:ListImages` | - |
| 拉取镜像 | ✅ | `handler/image.go:PullImage` | 不支持取消拉取 |
| 拉取进度 | ✅ | `handler/image.go:GetImagePullProgress` | - |
| 删除镜像 | ✅ | `handler/image.go:DeleteImage` | - |
| 导出镜像 | ✅ | `handler/image.go:SaveImage` | 流式下载 |
| 导入镜像 | ✅ | `handler/image.go:LoadImage` | - |
| 镜像检查 | ✅ | `handler/image.go:InspectImage` | - |
| 镜像更新 | ✅ | `handler/image.go:UpdateImage` | 自动重启容器可能有风险 |
| 更新检查 | ✅ | `handler/image.go:CheckImageUpdate` | - |
| **构建镜像** | ❌ | - | 完全缺失 Dockerfile 构建 |
| **镜像分层** | ❌ | - | 不支持查看分层历史 |
| **镜像标签** | ⚠️ | 可查看 | 不支持 tag/untag 操作 |
| **镜像搜索** | ❌ | - | 不支持 Docker Hub 搜索 |

### 2.3 Compose/Stack 管理

| 功能 | 状态 | 实现位置 | 缺失点 |
|------|------|----------|--------|
| 列表查看 | ✅ | `handler/compose.go:ListComposes` | - |
| 创建项目 | ✅ | `handler/compose.go:CreateCompose` | 不支持从模板创建 |
| 启动项目 | ✅ | `handler/compose.go:StartCompose` | - |
| 停止项目 | ✅ | `handler/compose.go:StopCompose` | - |
| 删除项目 | ✅ | `handler/compose.go:DeleteCompose` | - |
| 查看详情 | ✅ | `handler/compose.go:GetCompose` | - |
| 获取文件 | ✅ | `handler/compose.go:GetComposeFile` | - |
| **在线编辑** | ❌ | - | 不支持编辑后重新部署 |
| **项目日志** | ❌ | - | 缺少项目级日志聚合 |
| **服务扩展** | ❌ | - | 不支持 scale 操作 |
| **环境变量** | ⚠️ | compose 文件中支持 | 不支持运行时修改 |

### 2.4 网络管理

| 功能 | 状态 | 实现位置 | 缺失点 |
|------|------|----------|--------|
| 列表查看 | ✅ | `handler/network.go:ListNetworks` | - |
| 创建网络 | ✅ | `handler/network.go:CreateNetwork` | 缺少子网、网关、IP 范围配置 |
| 删除网络 | ✅ | `handler/network.go:DeleteNetwork` | - |
| **连接容器** | ❌ | - | 不支持 network connect |
| **断开容器** | ❌ | - | 不支持 network disconnect |
| **网络检查** | ❌ | - | 不支持查看连接的容器 |
| **网络策略** | ❌ | - | 不支持网络隔离配置 |

### 2.5 卷管理

| 功能 | 状态 | 实现位置 | 缺失点 |
|------|------|----------|--------|
| 列表查看 | ✅ | `handler/volume.go:ListVolumes` | - |
| 创建卷 | ✅ | `handler/volume.go:CreateVolume` | 仅支持 local 驱动 |
| 删除卷 | ✅ | `handler/volume.go:DeleteVolume` | - |
| **卷内容浏览** | ❌ | - | 不支持文件浏览 |
| **卷备份** | ❌ | - | 不支持备份/恢复 |
| **卷检查** | ❌ | - | 不支持详细信息查看 |

### 2.6 系统功能

| 功能 | 状态 | 实现位置 | 缺失点 |
|------|------|----------|--------|
| 资源监控 | ✅ | `handler/overview.go:HandleStatsWebSocket` | 不支持历史数据 |
| 系统信息 | ✅ | `handler/overview.go:GetSystemInfo` | - |
| 总览仪表板 | ✅ | `handler/overview.go:GetOverviewSummary` | - |
| **事件日志** | ❌ | - | 不支持 Docker 事件查看 |
| **系统清理** | ❌ | - | 不支持 prune 操作 |
| **磁盘使用** | ❌ | - | 不支持磁盘统计 |

### 2.7 用户与权限

| 功能 | 状态 | 说明 |
|------|------|------|
| **用户认证** | ❌ | 已移除（commit 819d448） |
| **权限控制** | ❌ | 无 RBAC |
| **多用户** | ❌ | 不支持 |
| **审计日志** | ❌ | 不支持 |

### 2.8 Registry 管理

| 功能 | 状态 | 实现位置 | 缺失点 |
|------|------|----------|--------|
| 列表查看 | ✅ | `handler/registry.go:ListRegistries` | - |
| 添加源 | ✅ | `handler/registry.go:CreateRegistry` | - |
| 编辑源 | ✅ | `handler/registry.go:UpdateRegistry` | - |
| 删除源 | ✅ | `handler/registry.go:DeleteRegistry` | - |
| **连接测试** | ❌ | - | 不支持验证 Registry |
| **镜像搜索** | ❌ | - | 不支持在 Registry 搜索 |

### 2.9 高级功能

| 功能 | 状态 | 说明 |
|------|------|------|
| **Docker Swarm** | ❌ | 完全不支持 |
| **Kubernetes** | ❌ | 不支持 |
| **备份恢复** | ❌ | 不支持 |
| **远程连接** | ⚠️ | 支持 DOCKER_HOST，不支持 TLS、多主机 |
| **模板库** | ❌ | 不支持 |
| **Webhook** | ❌ | 不支持 |
| **告警通知** | ❌ | 不支持 |

### 2.10 前端功能

| 功能 | 状态 | 说明 |
|------|------|------|
| 国际化 | ✅ | 中英双语，vue-i18n |
| 响应式设计 | ✅ | Tailwind CSS |
| 实时更新 | ✅ | WebSocket |
| **深色模式** | ❌ | 不支持 |
| **快捷键** | ❌ | 不支持 |

---

## 三、优先级建议

### P0 - 安全关键（立即处理）

1. **用户认证系统**
   - JWT/Session 认证
   - 登录/登出功能
   - 密码加密存储

2. **基础权限控制**
   - 管理员/普通用户角色
   - 操作权限验证

### P1 - 核心功能增强

1. **容器资源限制**
   - CPU 限制（--cpus, --cpu-shares）
   - 内存限制（--memory, --memory-swap）
   - 创建/更新时配置

2. **网络容器管理**
   - 连接容器到网络
   - 断开容器与网络
   - 网络详情查看

3. **系统清理工具**
   - 清理未使用镜像
   - 清理停止的容器
   - 清理未使用卷
   - 清理构建缓存

4. **事件日志**
   - Docker 事件流
   - 事件过滤和搜索
   - 事件持久化

### P2 - 功能完善

1. **镜像构建**
   - Dockerfile 上传
   - 构建进度显示
   - 构建日志

2. **Compose 在线编辑**
   - YAML 编辑器
   - 语法校验
   - 重新部署

3. **卷内容浏览**
   - 文件列表
   - 文件下载
   - 文件上传

4. **批量操作**
   - 批量启动/停止容器
   - 批量删除镜像
   - 批量清理

### P3 - 用户体验

1. **深色模式**
   - 主题切换
   - 系统主题跟随
   - 持久化设置

2. **快捷键支持**
   - 导航快捷键
   - 操作快捷键
   - 快捷键提示

3. **移动端优化**
   - 响应式布局改进
   - 触摸操作优化

### P4 - 高级功能

1. **多主机管理**
   - 远程 Docker 连接
   - TLS 认证
   - 主机切换

2. **告警通知**
   - 资源阈值告警
   - 容器状态告警
   - 通知渠道（邮件、Webhook）

3. **应用模板**
   - 预置模板库
   - 自定义模板
   - 一键部署

---

## 四、技术实现建议

### 4.1 用户认证实现

```go
// backend/middleware/auth.go
func JWTAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        // 验证 JWT token
        // 设置用户上下文
    }
}

// backend/handler/auth.go
type AuthHandler struct {
    userService *service.UserService
}

func (h *AuthHandler) Login(c *gin.Context) { ... }
func (h *AuthHandler) Logout(c *gin.Context) { ... }
func (h *AuthHandler) RefreshToken(c *gin.Context) { ... }
```

### 4.2 容器资源限制

```go
// backend/model/container.go
type ContainerCreateRequest struct {
    // 现有字段...

    // 新增资源限制
    Resources ResourceConfig `json:"resources"`
}

type ResourceConfig struct {
    CPUShares    int64  `json:"cpuShares"`
    CPUQuota     int64  `json:"cpuQuota"`
    Memory       int64  `json:"memory"`
    MemorySwap   int64  `json:"memorySwap"`
}
```

### 4.3 系统清理 API

```go
// backend/router/routes.go
system := v1.Group("/system")
{
    system.POST("/prune/images", h.PruneImages)
    system.POST("/prune/containers", h.PruneContainers)
    system.POST("/prune/volumes", h.PruneVolumes)
    system.POST("/prune/networks", h.PruneNetworks)
    system.POST("/prune/all", h.PruneAll)
    system.GET("/disk-usage", h.GetDiskUsage)
}
```

---

## 五、与竞品对比

| 功能 | WhaleDeck | Portainer | Docker Desktop | Yacht |
|------|-----------|-----------|----------------|-------|
| 容器管理 | ✅ | ✅ | ✅ | ✅ |
| 镜像构建 | ❌ | ✅ | ✅ | ❌ |
| Compose | ✅ | ✅ | ✅ | ✅ |
| Swarm | ❌ | ✅ | ❌ | ❌ |
| K8s | ❌ | ✅ | ✅ | ❌ |
| 用户认证 | ❌ | ✅ | N/A | ✅ |
| 多主机 | ❌ | ✅ | ❌ | ❌ |
| 模板库 | ❌ | ✅ | ❌ | ✅ |
| 深色模式 | ❌ | ✅ | ✅ | ✅ |
| 开源 | ✅ | ✅(CE) | ❌ | ✅ |

---

## 六、结论

WhaleDeck 作为一个 Docker 管理面板，已具备基础的容器、镜像、Compose、网络、卷管理能力，WebSocket 实时功能实现完善。但要成为生产可用的管理工具，需要优先补充：

1. **安全性**：用户认证和权限控制
2. **完整性**：容器资源限制、网络管理、系统清理
3. **可观测性**：事件日志、历史数据
4. **用户体验**：深色模式、批量操作

建议按 P0 → P1 → P2 → P3 → P4 的优先级逐步实现，预计完成 P0-P2 后可达到 80% 的功能覆盖率。
