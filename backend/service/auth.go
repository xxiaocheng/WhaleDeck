package service

import (
	"crypto/sha256"
	"fmt"
	"time"

	"whale-deck/backend/config"
	"whale-deck/backend/model"

	"github.com/golang-jwt/jwt/v5"
)

// AuthService 认证服务
type AuthService struct {
	secretKey string
	users     map[string]model.User // 简单的内存存储，生产环境应使用数据库
}

// NewAuthService 创建新的认证服务实例
func NewAuthService() *AuthService {
	cfg := config.Get()
	// 初始化用户
	users := map[string]model.User{
		cfg.Username: {
			Username: cfg.Username,
			Password: hashPassword(cfg.Password),
			Role:     "admin",
		},
	}

	return &AuthService{
		secretKey: cfg.JWTSecret,
		users:     users,
	}
}

// Login 用户登录
func (s *AuthService) Login(req model.LoginRequest) (string, model.UserResponse, error) {
	// 验证用户
	user, exists := s.users[req.Username]
	if !exists || user.Password != hashPassword(req.Password) {
		return "", model.UserResponse{}, fmt.Errorf("invalid username or password")
	}

	// 生成 JWT token
	expirationTime := time.Now().Add(24 * time.Hour) // 默认24小时
	if req.Remember {
		expirationTime = time.Now().Add(7 * 24 * time.Hour) // 记住我：7天
	}

	claims := &model.Claims{
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.Username,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return "", model.UserResponse{}, err
	}

	userResponse := model.UserResponse{
		Username: user.Username,
		Role:     user.Role,
	}

	return tokenString, userResponse, nil
}

// ValidateToken 验证 JWT token
func (s *AuthService) ValidateToken(tokenString string) (*model.Claims, error) {
	claims := &model.Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

// GetUser 获取用户信息
func (s *AuthService) GetUser(username string) (model.UserResponse, error) {
	user, exists := s.users[username]
	if !exists {
		return model.UserResponse{}, fmt.Errorf("user not found")
	}

	return model.UserResponse{
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

// hashPassword 哈希密码
func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", hash)
}
