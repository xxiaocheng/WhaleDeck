package model

import "time"

// ComposeInfo Compose 项目信息结构体
type ComposeInfo struct {
	Name           string            `json:"name"`
	Status         string            `json:"status"`
	ContainerCount int               `json:"containerCount"`
	RunningCount   int               `json:"runningCount"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	ComposeFile    string            `json:"composeFile,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
}

// CreateComposeRequest 创建 Compose 项目请求结构体
type CreateComposeRequest struct {
	Name        string `json:"name"`
	ComposeFile string `json:"composeFile"`
}

// ComposeService 单个服务结构体
type ComposeService struct {
	Image       string            `yaml:"image,omitempty"`
	Build       interface{}       `yaml:"build,omitempty"`
	Ports       []string          `yaml:"ports,omitempty"`
	Environment []string          `yaml:"environment,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
	DependsOn   []string          `yaml:"depends_on,omitempty"`
	Networks    []string          `yaml:"networks,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty"`
}

// ComposeFile Compose 文件结构体
type ComposeFile struct {
	Version  string                    `yaml:"version"`
	Services map[string]ComposeService `yaml:"services"`
	Networks map[string]interface{}    `yaml:"networks,omitempty"`
	Volumes  map[string]interface{}    `yaml:"volumes,omitempty"`
}

// ComposeProject 存储在持久化层的 Compose 项目结构体
type ComposeProject struct {
	Name        string            `json:"name"`
	ComposeFile string            `json:"composeFile"`
	Created     time.Time         `json:"created"`
	Updated     time.Time         `json:"updated"`
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
}
