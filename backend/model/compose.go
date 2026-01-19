package model

import "time"

// ComposeInfo Compose 项目信息结构体
type ComposeInfo struct {
	Name           string            `json:"name"`
	Status         string            `json:"status"`
	Message        string            `json:"message,omitempty"` // 状态消息/进度信息
	ContainerCount int               `json:"containerCount"`
	RunningCount   int               `json:"runningCount"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	ComposeFile    string            `json:"composeFile,omitempty"`
	EnvContent     string            `json:"envContent,omitempty"` // .env 文件内容
	Labels         map[string]string `json:"labels,omitempty"`
}

// ComposeTask Compose 异步任务
type ComposeTask struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`        // start, stop, restart, update, delete
	ProjectName string    `json:"projectName"`
	Status      string    `json:"status"` // pending, running, success, error
	Message     string    `json:"message"`
	Output      string    `json:"output"` // 命令输出
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Check if these need to be updated. It seems I need to find where they are defined.
// Step 1070 showed CreateComposeRequest at line 19.
type CreateComposeRequest struct {
	Name        string `json:"name"`
	ComposeFile string `json:"composeFile"`
	EnvContent  string `json:"envContent"` // .env 内容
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
	EnvContent  string            `json:"envContent"` // .env 内容
	Created     time.Time         `json:"created"`
	Updated     time.Time         `json:"updated"`
	Status      string            `json:"status"`
	Message     string            `json:"message,omitempty"` // 状态消息/进度信息
	Labels      map[string]string `json:"labels"`
}

// UpdateComposeRequest 更新 Compose 项目请求
type UpdateComposeRequest struct {
	ComposeFile string `json:"composeFile" binding:"required"` // 新的 compose 文件内容
	EnvContent  string `json:"envContent"`                     // .env 内容
	Recreate    bool   `json:"recreate,omitempty"`             // 是否重新创建容器
}

// ScaleComposeRequest 扩展 Compose 服务副本数请求
type ScaleComposeRequest struct {
	Service  string `json:"service" binding:"required"` // 服务名称
	Replicas int    `json:"replicas" binding:"required"` // 副本数量
}

// ComposeLogEntry Compose 项目日志条目
type ComposeLogEntry struct {
	Service   string `json:"service"`
	Container string `json:"container"`
	Log       string `json:"log"`
	Timestamp string `json:"timestamp,omitempty"`
}
