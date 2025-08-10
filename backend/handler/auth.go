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
		// 如果认证被禁用，返回默认用户信息
		Success(c, model.UserResponse{
			Username: "admin",
			Role:     "admin",
		})
		return
	}

	user, err := h.AuthService.GetUser(username.(string))
	if err != nil {
		ErrorWithCode(c, http.StatusNotFound, 404, "User not found")
		return
	}

	Success(c, user)
}
