# WhaleDeck 认证配置说明

## 概述

WhaleDeck 支持可配置的认证系统，可以根据环境需求启用或禁用用户认证。

## 环境变量配置

### 认证相关配置

| 环境变量 | 默认值 | 说明 |
|---------|--------|------|
| `AUTH_ENABLED` | `true` | 是否启用认证系统 |
| `USERNAME` | `admin` | 默认用户名 |
| `PASSWORD` | `admin123` | 默认密码 |
| `JWT_SECRET` | `whale-deck-secret-key` | JWT 签名密钥 |

### 其他重要配置

| 环境变量 | 默认值 | 说明 |
|---------|--------|------|
| `PORT` | `8080` | 服务端口 |
| `GIN_MODE` | `debug` | Gin 运行模式 |
| `DOCKER_HOST` | `unix:///var/run/docker.sock` | Docker 主机地址 |

## 使用场景

### 1. 生产环境

```bash
# 启用认证，设置强密码和密钥
export AUTH_ENABLED=true
export USERNAME=your-admin-user
export PASSWORD=your-strong-password
export JWT_SECRET=your-super-secure-jwt-secret-key
export GIN_MODE=release
```

**特点：**
- 需要用户名密码登录
- JWT token 有效期 24 小时
- 支持"记住我"功能（7天有效期）
- 所有 API 都需要认证

### 2. 开发环境

```bash
# 禁用认证，快速开发调试
export AUTH_ENABLED=false
export GIN_MODE=debug
export LOG_LEVEL=debug
```

**特点：**
- 无需登录，直接访问
- 自动设置默认用户信息（admin/admin）
- 所有 API 都可以直接调用
- 适合本地开发和测试

### 3. 混合环境

```bash
# 启用认证但使用简单配置
export AUTH_ENABLED=true
export USERNAME=dev
export PASSWORD=dev123
export JWT_SECRET=dev-secret-key
```

## 快速启动脚本

### 开发模式（无认证）

```bash
./scripts/dev-no-auth.sh
```

### 生产模式（有认证）

```bash
./scripts/dev.sh
```

## API 端点变化

### 认证启用时

- `POST /api/v1/auth/login` - 用户登录
- `GET /api/v1/auth/me` - 获取用户信息（需要认证）
- 其他所有 API 都需要在 Header 中携带 `Authorization: Bearer <token>`

### 认证禁用时

- `GET /api/v1/auth/me` - 直接返回默认用户信息
- 所有 API 都可以直接调用，无需认证
- 自动设置用户上下文为 `admin/admin`

## 注意事项

### 1. JWT 密钥持久化

**问题：** 重启服务器后需要重新登录
**原因：** JWT_SECRET 环境变量未设置或发生变化
**解决：** 设置固定的 JWT_SECRET 环境变量

```bash
# 在 .env 文件中设置
JWT_SECRET=your-fixed-secret-key-here

# 或者在启动时设置
export JWT_SECRET=your-fixed-secret-key-here
```

### 2. 安全考虑

- **生产环境**：必须启用认证，使用强密码和复杂 JWT 密钥
- **开发环境**：可以禁用认证以提高开发效率
- **JWT 密钥**：不要使用默认值，建议使用随机生成的强密钥

### 3. 调试技巧

当遇到认证问题时，可以：

1. 检查环境变量是否正确设置
2. 查看服务器日志中的认证信息
3. 使用 `AUTH_ENABLED=false` 快速验证 API 功能
4. 检查前端是否正确传递 Authorization header

## 故障排除

### 常见问题

1. **500 Internal Server Error on /api/v1/auth/me**
   - 检查认证中间件是否正确配置
   - 确认 JWT token 格式是否正确
   - 查看服务器错误日志

2. **401 Unauthorized**
   - 确认 token 是否过期
   - 检查 JWT_SECRET 是否一致
   - 验证 Authorization header 格式

3. **重启后需要重新登录**
   - 设置固定的 JWT_SECRET 环境变量
   - 使用持久化的配置文件
   - 考虑使用数据库存储用户会话

## 示例配置

### .env 文件示例

```bash
# 开发环境配置
AUTH_ENABLED=false
GIN_MODE=debug
LOG_LEVEL=debug
PORT=8080

# 生产环境配置
# AUTH_ENABLED=true
# USERNAME=admin
# PASSWORD=secure-password-123
# JWT_SECRET=your-production-jwt-secret-key
# GIN_MODE=release
# LOG_LEVEL=info
```
