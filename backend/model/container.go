package model

import (
	"time"

	"github.com/docker/docker/api/types/container"
)

// PortMapping 端口映射结构体
type PortMapping struct {
	HostIP        string `json:"hostIp"`
	HostPort      string `json:"hostPort"`
	ContainerPort string `json:"containerPort"`
	Protocol      string `json:"protocol"`
}

// ContainerInfo 容器信息结构体
type ContainerInfo struct {
	ID      string                 `json:"id"`
	Name    string                 `json:"name"`
	Image   string                 `json:"image"`
	Status  string                 `json:"status"`
	State   string                 `json:"state"`
	Created time.Time              `json:"created"`
	Ports   []PortMapping          `json:"ports"`
	Labels  map[string]string      `json:"labels"`
	Mounts  []container.MountPoint `json:"mounts"`
	Command string                 `json:"command"`
}

type ContainerDetail struct {
	ContainerInfo
	State      container.State      `json:"state"`
	HostConfig container.HostConfig `json:"hostConfig"`
	// 网络信息
	NetworkSettings container.NetworkSettings `json:"networkSettings"`
	Config          container.Config          `json:"config"`
}

// CreateContainerRequest 创建容器请求结构体
type CreateContainerRequest struct {
	Name          string            `json:"name" binding:"required"`
	Image         string            `json:"image" binding:"required"`
	Ports         map[string]string `json:"ports"`
	Environment   []string          `json:"environment"`
	Volumes       []string          `json:"volumes"`
	WorkingDir    string            `json:"workingDir"`
	Command       string            `json:"command"`
	RestartPolicy string            `json:"restartPolicy"`
	Labels        map[string]string `json:"labels"`
	RunNow        bool              `json:"runNow"`
}

// TerminalMessage 终端消息结构体
type TerminalMessage struct {
	Type string `json:"type"`
	Data string `json:"data"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}
