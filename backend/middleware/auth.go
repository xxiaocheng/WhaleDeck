package middleware

import (
	"net/http"

	"whale-deck/backend/service"

	"github.com/gin-gonic/gin"
)

// JWTMiddleware JWT 认证中间件
func JWTMiddleware(authService *service.AuthService, authEnabled bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 如果认证被禁用，直接跳过
		if !authEnabled {
			// 设置默认用户信息用于调试
			c.Set("username", "admin")
			c.Set("role", "admin")
			c.Next()
			return
		}

		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "Authorization token required",
				"data":    nil,
			})
			c.Abort()
			return
		}

		// 移除 "Bearer " 前缀
		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}

		// 解析 token
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "Invalid token",
				"data":    nil,
			})
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}
