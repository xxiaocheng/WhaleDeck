package model

import "github.com/golang-jwt/jwt/v5"

// User 用户结构体
type User struct {
	Username string `json:"username"`
	Password string `json:"-"` // 密码不序列化到JSON中
	Role     string `json:"role"`
}

// LoginRequest 登录请求结构体
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

// UserResponse 用户响应结构体
type UserResponse struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

// LoginResponse 登录响应结构体
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// Claims JWT 声明结构体
type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}
