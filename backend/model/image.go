package model

import (
	"time"

	"github.com/docker/docker/api/types/container"
)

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

// UpdateImageRequest 更新镜像请求结构体
type UpdateImageRequest struct {
}

// UpdateImageResponse 更新镜像响应结构体
type UpdateImageResponse struct {
	Status         string `json:"status"`         // updating | success | failed | timeout
	Message        string `json:"message"`        // 状态消息
	BackgroundTask bool   `json:"backgroundTask"` // 是否在后台执行
	UpdateID       string `json:"updateId"`       // 后台任务ID
}

// ImageInspectInfo 镜像详细信息（类似 docker inspect）
type ImageInspectInfo struct {
	ID            string       `json:"Id"`
	RepoTags      []string     `json:"RepoTags"`
	RepoDigests   []string     `json:"RepoDigests"`
	Parent        string       `json:"Parent"`
	Comment       string       `json:"Comment"`
	Created       string       `json:"Created"`
	DockerVersion string       `json:"DockerVersion"`
	Author        string       `json:"Author"`
	Config        *ImageConfig `json:"Config"`
	Architecture  string       `json:"Architecture"`
	OS            string       `json:"Os"`
	Size          int64        `json:"Size"`
	GraphDriver   interface{}  `json:"GraphDriver"`
	RootFS        interface{}  `json:"RootFS"`
	Metadata      interface{}  `json:"Metadata"`
}

// ImageConfig 镜像配置信息
type ImageConfig struct {
	User         string                  `json:"User"`
	ExposedPorts map[string]struct{}     `json:"ExposedPorts"`
	Env          []string                `json:"Env"`
	Cmd          []string                `json:"Cmd"`
	Healthcheck  *container.HealthConfig `json:"Healthcheck,omitempty"`
	Volumes      map[string]struct{}     `json:"Volumes"`
	WorkingDir   string                  `json:"WorkingDir"`
	Entrypoint   []string                `json:"Entrypoint"`
	OnBuild      []string                `json:"OnBuild"`
	Labels       map[string]string       `json:"Labels"`
	StopSignal   string                  `json:"StopSignal,omitempty"`
	Shell        []string                `json:"Shell,omitempty"`
}

// TagImageRequest 为镜像添加标签请求
type TagImageRequest struct {
	Repo string `json:"repo" binding:"required"` // 仓库名 (如 myrepo/myimage)
	Tag  string `json:"tag" binding:"required"`  // 标签 (如 v1.0)
}

// SearchImageRequest 搜索镜像请求
type SearchImageRequest struct {
	Term    string `json:"term" binding:"required"` // 搜索关键词
	Limit   int    `json:"limit,omitempty"`         // 结果数量限制 (默认 25)
	Filters string `json:"filters,omitempty"`       // 过滤条件
}

// SearchResult Docker Hub 搜索结果
type SearchResult struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	StarCount   int    `json:"starCount"`
	IsOfficial  bool   `json:"isOfficial"`
	IsAutomated bool   `json:"isAutomated"`
}

// ImageHistoryItem 镜像层历史记录
type ImageHistoryItem struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	CreatedBy string    `json:"createdBy"`
	Size      int64     `json:"size"`
	Comment   string    `json:"comment"`
	Tags      []string  `json:"tags,omitempty"`
}
