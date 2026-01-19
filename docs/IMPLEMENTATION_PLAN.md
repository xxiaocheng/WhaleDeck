# WhaleDeck 功能增强实施计划

> 创建日期: 2026-01-18
> 最后更新: 2026-01-18

---

## 🚧 当前开发任务: 应用级镜像代理支持

### 目标
允许用户配置一个"默认"镜像源作为 Docker Hub 的代理/镜像（例如私有 Nexus、Harbor 或加速器），即使在宿主机未配置 Registry Mirror 的情况下，也能通过代理拉取 Docker Hub 镜像，并自动重命名回原始名称。

### 核心逻辑
1. **Pull 拦截**: 当用户拉取 `docker.io` 镜像（或不带域名的镜像）时，检查是否存在配置为 `IsDefault` 且 URL 不是 `docker.io` 的镜像源。
2. **地址重写**: 将镜像地址 `nginx:latest` 重写为 `mirror.com/library/nginx:latest`。
3. **拉取**: 使用重写后的地址和对应镜像源的认证信息执行 Pull。
4. **重命名 (Retag)**: 拉取成功后，将镜像重命名回原始名称 `nginx:latest`。
5. **清理**: 删除临时的 `mirror.com` 标签。

### 实施步骤

#### 1. Backend (`backend/service/image.go`)
- [ ] 修改 `StartAsyncPull`:
  - 解析镜像引用，检测是否针对 Docker Hub。
  - 检查 RegistryService 是否有非 Docker Hub 的默认源。
  - 如果有，构建 Proxy Image Ref。
  - 执行 Pull (with Auth)。
  - Pull 成功后，执行 `ImageTag` 恢复原名。
  - 执行 `ImageRemove` 删除 Proxy Tag。
- [ ] 修改 `performImageUpdate` (同上逻辑)。
- [ ] 修改 `getRemoteImageDigest` (检查更新时也需走代理)。

#### 2. Backend (`backend/service/registry.go`)
- [ ] 确保 `GetDefaultRegistry` 逻辑正确返回用户配置的默认源。

---

## ✅ 已完成的后端增强

### 1. 容器资源限制 + 批量操作

#### Model 层 (`backend/model/container.go`)
- [x] 添加 `ResourceConfig` 结构体 - 支持 CPU/内存限制配置
- [x] 扩展 `CreateContainerRequest` - 添加 `Resources`, `NetworkMode`, `Privileged` 字段
- [x] 添加 `BatchOperationRequest` - 批量操作请求
- [x] 添加 `BatchOperationResult` - 批量操作结果

#### Handler 层 (`backend/handler/container.go`)
- [x] `BatchStartContainers` - 批量启动容器
- [x] `BatchStopContainers` - 批量停止容器
- [x] `BatchRestartContainers` - 批量重启容器
- [x] `BatchDeleteContainers` - 批量删除容器

#### 路由 (`backend/router/routes.go`)
- [x] `POST /api/v1/containers/batch/start`
- [x] `POST /api/v1/containers/batch/stop`
- [x] `POST /api/v1/containers/batch/restart`
- [x] `POST /api/v1/containers/batch/delete`

---

### 2. 网络管理完善

#### Model 层 (`backend/model/network.go`)
- [x] 添加 `NetworkDetail` - 网络详情（含连接的容器）
- [x] 添加 `NetworkContainer` - 连接到网络的容器信息
- [x] 添加 `NetworkConnectRequest` - 连接容器请求
- [x] 添加 `NetworkDisconnectRequest` - 断开容器请求

#### Service 层 (`backend/service/network.go`)
- [x] `InspectNetwork` - 获取网络详情
- [x] `ConnectContainer` - 连接容器到网络
- [x] `DisconnectContainer` - 从网络断开容器
- [x] `PruneNetworks` - 清理未使用的网络

#### Handler 层 (`backend/handler/network.go`)
- [x] `InspectNetwork` - 网络详情 API
- [x] `ConnectContainer` - 连接容器 API
- [x] `DisconnectContainer` - 断开容器 API

#### 路由
- [x] `GET /api/v1/networks/:id` - 获取网络详情
- [x] `POST /api/v1/networks/:id/connect` - 连接容器
- [x] `POST /api/v1/networks/:id/disconnect` - 断开容器

---

### 3. 镜像功能完善

#### Model 层 (`backend/model/image.go`)
- [x] 添加 `TagImageRequest` - 镜像标签请求
- [x] 添加 `SearchImageRequest` - 搜索镜像请求
- [x] 添加 `SearchResult` - Docker Hub 搜索结果
- [x] 添加 `ImageHistoryItem` - 镜像层历史

#### Service 层 (`backend/service/image.go`)
- [x] `TagImage` - 为镜像添加标签
- [x] `GetImageHistory` - 获取镜像层历史
- [x] `SearchImages` - 搜索 Docker Hub 镜像
- [x] `PruneImages` - 清理悬空镜像

#### Handler 层 (`backend/handler/image.go`)
- [x] `TagImage` - 镜像标签 API
- [x] `GetImageHistory` - 镜像历史 API
- [x] `SearchImages` - 镜像搜索 API

#### 路由
- [x] `POST /api/v1/images/:id/tag` - 添加镜像标签
- [x] `GET /api/v1/images/:id/history` - 获取镜像历史
- [x] `GET /api/v1/images/search?term=xxx` - 搜索镜像

---

### 4. Compose 功能完善

#### Model 层 (`backend/model/compose.go`)
- [x] 添加 `UpdateComposeRequest` - 更新 Compose 请求
- [x] 添加 `ScaleComposeRequest` - 扩展服务副本请求
- [x] 添加 `ComposeLogEntry` - Compose 日志条目

#### Service 层 (`backend/service/compose.go`)
- [x] `UpdateCompose` - 更新 Compose 文件并重新部署
- [x] `ScaleCompose` - 扩展服务副本数
- [x] `GetComposeLogs` - 获取项目聚合日志

#### Handler 层 (`backend/handler/compose.go`)
- [x] `UpdateCompose` - 更新项目 API
- [x] `ScaleCompose` - 扩展服务 API
- [x] `GetComposeLogs` - 项目日志 API

#### 路由
- [x] `PUT /api/v1/composes/:name` - 更新项目
- [x] `POST /api/v1/composes/:name/scale` - 扩展服务
- [x] `GET /api/v1/composes/:name/logs` - 获取日志

---

### 5. 数据卷功能完善

#### Service 层 (`backend/service/volume.go`)
- [x] `InspectVolume` - 获取数据卷详情
- [x] `PruneVolumes` - 清理未使用的数据卷

#### Handler 层 (`backend/handler/volume.go`)
- [x] `InspectVolume` - 数据卷详情 API
- [x] `PruneVolumes` - 清理数据卷 API

#### 路由
- [x] `GET /api/v1/volumes/:name` - 获取卷详情
- [x] `POST /api/v1/volumes/prune` - 清理未使用卷

---

### 6. 系统清理功能 (docker system prune) ✨ NEW

#### Model 层 (`backend/model/overview.go`)
- [x] 添加 `DiskUsageItem` - 磁盘使用项
- [x] 添加 `DiskUsage` - Docker 磁盘使用情况

#### Service 层
- [x] `ContainerService.PruneContainers` - 清理已停止容器
- [x] `ImageService.PruneImages` - 清理悬空镜像
- [x] `NetworkService.PruneNetworks` - 清理未使用网络
- [x] `OverviewService.GetDiskUsage` - 获取磁盘使用情况

#### Handler 层 (`backend/handler/system.go`)
- [x] `GetDiskUsage` - 磁盘使用情况 API
- [x] `PruneAll` - 全量清理 API
- [x] `PruneImages` - 清理镜像 API
- [x] `PruneContainers` - 清理容器 API
- [x] `PruneNetworks` - 清理网络 API

#### 路由
- [x] `GET /api/v1/system/disk-usage` - 获取磁盘使用
- [x] `POST /api/v1/system/prune` - 全量清理
- [x] `POST /api/v1/system/prune/images` - 清理镜像
- [x] `POST /api/v1/system/prune/containers` - 清理容器
- [x] `POST /api/v1/system/prune/networks` - 清理网络

---

## ✅ 已完成的前端增强

### 1. API 适配 (`web/src/api/docker.js`)
- [x] `batchStartContainers` - 批量启动
- [x] `batchStopContainers` - 批量停止
- [x] `batchRestartContainers` - 批量重启
- [x] `batchDeleteContainers` - 批量删除
- [x] `tagImage` - 镜像标签
- [x] `getImageHistory` - 镜像历史
- [x] `searchImages` - 镜像搜索
- [x] `updateProject` - 更新项目
- [x] `scaleProject` - 扩展服务
- [x] `getProjectLogs` - 项目日志
- [x] `getNetwork` - 网络详情
- [x] `connectContainerToNetwork` - 连接容器
- [x] `disconnectContainerFromNetwork` - 断开容器
- [x] `getVolume` - 卷详情
- [x] `pruneVolumes` - 清理卷
- [x] `getDiskUsage` - 磁盘使用
- [x] `pruneAll` - 全量清理
- [x] `pruneImages` - 清理镜像
- [x] `pruneContainers` - 清理容器
- [x] `pruneNetworks` - 清理网络

### 2. 系统清理 UI (`web/src/views/Settings.vue`)
- [x] 新增"系统清理"标签页
- [x] 磁盘使用概览（镜像/容器/卷/构建缓存）
- [x] 一键清理全部按钮
- [x] 分类清理按钮（镜像/容器/网络/卷）
- [x] 空间回收统计显示

### 3. 国际化 (`web/src/locales`)
- [x] 中文 `cleanup.*` 翻译
- [x] 英文 `cleanup.*` 翻译

---

## 📊 新增 API 汇总

| 模块 | 方法 | 路由 | 描述 |
|------|------|------|------|
| Container | POST | `/containers/batch/start` | 批量启动容器 |
| Container | POST | `/containers/batch/stop` | 批量停止容器 |
| Container | POST | `/containers/batch/restart` | 批量重启容器 |
| Container | POST | `/containers/batch/delete` | 批量删除容器 |
| Network | GET | `/networks/:id` | 获取网络详情 |
| Network | POST | `/networks/:id/connect` | 连接容器到网络 |
| Network | POST | `/networks/:id/disconnect` | 断开容器 |
| Image | POST | `/images/:id/tag` | 添加镜像标签 |
| Image | GET | `/images/:id/history` | 镜像层历史 |
| Image | GET | `/images/search` | 搜索 Docker Hub |
| Compose | PUT | `/composes/:name` | 更新项目 |
| Compose | POST | `/composes/:name/scale` | 扩展服务 |
| Compose | GET | `/composes/:name/logs` | 项目日志 |
| Volume | GET | `/volumes/:name` | 卷详情 |
| Volume | POST | `/volumes/prune` | 清理未使用卷 |
| System | GET | `/system/disk-usage` | 磁盘使用情况 |
| System | POST | `/system/prune` | 全量清理 |
| System | POST | `/system/prune/images` | 清理镜像 |
| System | POST | `/system/prune/containers` | 清理容器 |
| System | POST | `/system/prune/networks` | 清理网络 |

---

## 🔧 构建状态

```bash
# 后端
cd backend && go build ./...
# ✅ 构建成功

# 前端
cd web && npm run build
# ✅ 构建成功
```

---

## 📝 待完成工作

### 前端 UI 完善（可选）
- [ ] 容器列表批量操作 UI（全选复选框、批量按钮）
- [ ] 容器创建表单资源限制配置
- [ ] 镜像搜索功能界面
- [ ] 网络详情页面（显示连接容器）
- [ ] Compose 在线编辑器
- [ ] Compose 服务扩展对话框

### 后续功能
- [ ] 用户认证系统 (暂缓)
- [ ] 事件日志 (Docker Events)
- [ ] 深色模式
