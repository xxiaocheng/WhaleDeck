package model

import "time"

// Registry 镜像源结构体
type Registry struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Username  string    `json:"username"`
	Password  string    `json:"password,omitempty"` // 在返回时不包含密码
	IsDefault bool      `json:"isDefault"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
}

// CreateRegistryRequest 创建镜像源请求结构体
type CreateRegistryRequest struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	IsDefault bool   `json:"isDefault"`
}

// UpdateRegistryRequest 更新镜像源请求结构体
type UpdateRegistryRequest struct {
	Name      string `json:"name,omitempty"`
	URL       string `json:"url,omitempty"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	IsDefault *bool  `json:"isDefault,omitempty"`
}
