package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"

	cerrdefs "github.com/containerd/errdefs"

	"github.com/gin-gonic/gin"
)

// ResCode 是我们自定义的业务状态码
type ResCode int

// 定义业务状态码常量，方便管理
const (
	// 通用成功
	CodeSuccess ResCode = 200 // 成功

	// 通用错误
	CodeCommonError  ResCode = 10000 // 未分类的通用错误
	CodeInvalidParam ResCode = 10001 // 无效的参数
	CodeNotFound     ResCode = 10002 // 资源未找到

	// 权限 & 鉴权
	CodeUnauthorized ResCode = 10003 // 未登录或鉴权失败
	CodeForbidden    ResCode = 10004 // 没有权限访问

	// Docker / 容器管理相关
	CodeDockerConflict    ResCode = 10100 // 容器/镜像/资源冲突（名称已被占用等）
	CodeDockerUnavailable ResCode = 10101 // Docker 守护进程不可用
	CodeDockerTimeout     ResCode = 10102 // Docker 操作超时
	CodeDockerSystemError ResCode = 10103 // Docker 内部错误
	CodeDockerNotModified ResCode = 10104 // 资源未变更

	// 网络 & 服务相关
	CodeServiceUnavailable ResCode = 10200 // 服务不可用
	CodeGatewayTimeout     ResCode = 10201 // 网关超时
)

// Response 统一响应结构体
type Response struct {
	Code    ResCode     `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应辅助函数
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

// ErrorWithCode 带自定义错误码的错误响应辅助函数
func ErrorWithCode(c *gin.Context, httpCode int, bizCode ResCode, message string) {
	c.JSON(httpCode, Response{
		Code:    bizCode,
		Message: message,
	})
}

// Error 错误响应辅助函数
func Error(c *gin.Context, httpCode int, message string) {
	c.JSON(httpCode, Response{
		Code:    CodeCommonError,
		Message: message,
	})
}

// MapDockerErrorToHandler 把 Docker/网络层错误映射成 (HTTP 状态码, 业务码, 用户可读消息)
func MapDockerErrorToHandler(err error) (int, ResCode, string) {
	if err == nil {
		return http.StatusOK, CodeSuccess, ""
	}

	// 1) 优先用官方 errdefs 分类
	switch {
	case cerrdefs.IsConflict(err):
		return http.StatusConflict, CodeDockerConflict, "名称已被占用或资源冲突"
	case cerrdefs.IsNotFound(err):
		return http.StatusNotFound, CodeNotFound, "目标不存在（容器/镜像/网络/卷）"
	case cerrdefs.IsInvalidArgument(err): // containerd 里叫这个
		return http.StatusBadRequest, CodeInvalidParam, "参数不合法"
	case cerrdefs.IsUnauthorized(err):
		return http.StatusUnauthorized, CodeUnauthorized, "未授权或鉴权失败"
	case cerrdefs.IsPermissionDenied(err):
		return http.StatusForbidden, CodeForbidden, "没有权限执行该操作"
	case cerrdefs.IsUnavailable(err):
		return http.StatusServiceUnavailable, CodeDockerUnavailable, "Docker 守护进程不可用"
	case cerrdefs.IsDeadlineExceeded(err):
		return http.StatusGatewayTimeout, CodeDockerTimeout, "操作超时"
	case cerrdefs.IsFailedPrecondition(err): // 可当成内部错误
		return http.StatusInternalServerError, CodeDockerSystemError, "Docker 内部错误"
	}

	// 2) 常见文本兜底
	msg := err.Error()

	// 名称冲突
	if strings.Contains(msg, "is already in use by container") ||
		strings.Contains(msg, "already in use") ||
		strings.Contains(msg, "name is already in use") {
		return http.StatusConflict, CodeDockerConflict, "名称已被占用或资源冲突"
	}

	// 不存在
	if strings.Contains(msg, "No such container") ||
		strings.Contains(msg, "No such image") ||
		strings.Contains(msg, "not found") {
		return http.StatusNotFound, CodeNotFound, "目标不存在（容器/镜像/网络/卷）"
	}

	// 守护进程不可用/连接失败
	if strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "cannot connect to the Docker daemon") ||
		strings.Contains(msg, "dial unix") ||
		strings.Contains(msg, "Bad response from Docker engine") {
		return http.StatusServiceUnavailable, CodeDockerUnavailable, "Docker 守护进程不可用"
	}

	// 权限
	if strings.Contains(msg, "permission denied") {
		return http.StatusForbidden, CodeForbidden, "没有权限执行该操作"
	}

	// 超时
	if errors.Is(err, context.DeadlineExceeded) ||
		strings.Contains(msg, "context deadline exceeded") ||
		strings.Contains(msg, "i/o timeout") {
		return http.StatusGatewayTimeout, CodeDockerTimeout, "操作超时"
	}

	// 参数错误
	if strings.Contains(msg, "invalid") && strings.Contains(msg, "parameter") {
		return http.StatusBadRequest, CodeInvalidParam, "参数不合法"
	}

	// 默认：内部错误
	return http.StatusInternalServerError, CodeCommonError, "服务内部错误"
}

// WriteDockerError 直接把错误写回统一响应（最小改动）
func WriteDockerError(c *gin.Context, err error) {
	httpCode, bizCode, msg := MapDockerErrorToHandler(err)
	ErrorWithCode(c, httpCode, bizCode, msg)
}
