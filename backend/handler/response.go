package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ResCode 是我们自定义的业务状态码
type ResCode int

// 定义业务状态码常量，方便管理
const (
	CodeSuccess ResCode = 200 // 成功

	CodeCommonError  ResCode = 10000
	CodeInvalidParam ResCode = 10001 // 无效的参数
	CodeNotFound     ResCode = 10002 // 资源未找到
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
