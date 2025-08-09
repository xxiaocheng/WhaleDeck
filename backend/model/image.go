package model

import "time"

// ImageInfo 镜像信息结构体
type ImageInfo struct {
	ID       string            `json:"id"`
	RepoTags []string          `json:"repoTags"`
	Created  time.Time         `json:"created"`
	Size     int64             `json:"size"`
	Labels   map[string]string `json:"labels"`
}

// PullImageRequest 拉取镜像请求结构体
type PullImageRequest struct {
	Image      string `json:"image"`
	RegistryID string `json:"registryId,omitempty"`
	Auth       string `json:"auth,omitempty"`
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
