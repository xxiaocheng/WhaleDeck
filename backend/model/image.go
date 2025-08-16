package model

import "time"

// ImageInfo 镜像信息结构体
type ImageInfo struct {
	ID       string            `json:"id"`
	RepoTags []string          `json:"repoTags"`
	Created  time.Time         `json:"created"`
	Size     int64             `json:"size"`
	Labels   map[string]string `json:"labels"`
	// 统一状态字段：available | has-update | updating | pulling | failed
	Status   string `json:"status"`
	Progress int    `json:"progress,omitempty"` // 0-100，用于 pulling/updating 状态
	PullID   string `json:"pullId,omitempty"`   // 拉取任务ID，用于 pulling 状态
	Message  string `json:"message,omitempty"`  // 错误信息，用于 failed 状态
}

// PullImageRequest 拉取镜像请求结构体
type PullImageRequest struct {
	Image string `json:"image"`
	// RegistryID string `json:"registryId,omitempty"`
}

// ImportImageRequest 导入镜像请求结构体
type ImportImageRequest struct {
	Source   string   `json:"source"`
	Tag      string   `json:"tag"`
	Platform string   `json:"platform,omitempty"`
	Changes  []string `json:"changes,omitempty"`
}

// ExportImageRequest 导出镜像请求结构体
type ExportImageRequest struct {
	Names []string `json:"names"`
}

// UpdateImageRequest 更新镜像请求结构体
type UpdateImageRequest struct {
	RestartContainers bool `json:"restartContainers"` // 是否重启使用该镜像的容器
}

// UpdateImageResponse 更新镜像响应结构体
type UpdateImageResponse struct {
	Status         string `json:"status"`         // updating | success | failed | timeout
	Message        string `json:"message"`        // 状态消息
	BackgroundTask bool   `json:"backgroundTask"` // 是否在后台执行
	UpdateID       string `json:"updateId"`       // 后台任务ID
}
