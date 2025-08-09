package handler

import (
	"net/http"

	"whale-deck/backend/model"

	"github.com/gin-gonic/gin"
)

// Login 用户登录
func (h *Handler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorWithCode(c, http.StatusBadRequest, 400, "Invalid request body")
		return
	}

	tokenString, userResponse, err := h.AuthService.Login(req)
	if err != nil {
		ErrorWithCode(c, http.StatusUnauthorized, 401, "Invalid username or password")
		return
	}

	// 返回登录成功响应
	Success(c, gin.H{
		"token": tokenString,
		"user":  userResponse,
	})
}

// GetMe 获取当前用户信息
func (h *Handler) GetMe(c *gin.Context) {
	// 从中间件获取用户信息
	username, exists := c.Get("username")
	if !exists {
		ErrorWithCode(c, http.StatusUnauthorized, 401, "Unauthorized")
		return
	}

	user, err := h.AuthService.GetUser(username.(string))
	if err != nil {
		ErrorWithCode(c, http.StatusNotFound, 404, "User not found")
		return
	}

	Success(c, user)
}

// JWTMiddleware JWT 中间件
func (h *Handler) JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			ErrorWithCode(c, http.StatusUnauthorized, 401, "Authorization token required")
			c.Abort()
			return
		}

		// 移除 "Bearer " 前缀
		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}

		// 解析 token
		claims, err := h.AuthService.ValidateToken(tokenString)
		if err != nil {
			ErrorWithCode(c, http.StatusUnauthorized, 401, "Invalid token")
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}
