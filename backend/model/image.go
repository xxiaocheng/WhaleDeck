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
	RestartContainers bool `json:"restartContainers"` // 是否重启使用该镜像的容器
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
