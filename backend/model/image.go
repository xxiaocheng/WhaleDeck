package model

import "time"

// ImageInfo 镜像信息结构体
type ImageInfo struct {
	ID       string            `json:"id"`
	RepoTags []string          `json:"repoTags"`
	Created  time.Time         `json:"created"`
	Size     int64             `json:"size"`
	Labels   map[string]string `json:"labels"`
	// 额外状态字段：用于展示拉取中/失败的镜像
	Status   string `json:"status,omitempty"`   // available | pulling | failed
	Progress int    `json:"progress,omitempty"` // 0-100
	PullID   string `json:"pullId,omitempty"`
	Message  string `json:"message,omitempty"`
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
