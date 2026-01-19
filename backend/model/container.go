package model

import (
	"time"

	"github.com/docker/docker/api/types/container"
)

// FileInfo 文件信息结构体
type FileInfo struct {
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	Mode    string    `json:"mode"` // drwxr-xr-x
	ModTime time.Time `json:"modTime"`
	IsDir   bool      `json:"isDir"`
}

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

// ResourceConfig 资源限制配置
type ResourceConfig struct {
	// CPU 限制
	CPUShares int64   `json:"cpuShares,omitempty"` // CPU 权重 (相对值)
	CPUQuota  int64   `json:"cpuQuota,omitempty"`  // CPU 配额 (微秒)
	CPUPeriod int64   `json:"cpuPeriod,omitempty"` // CPU 周期 (微秒)
	NanoCPUs  float64 `json:"nanoCPUs,omitempty"`  // CPU 核数 (如 1.5 表示 1.5 核)

	// 内存限制
	Memory     int64 `json:"memory,omitempty"`     // 内存限制 (字节)
	MemorySwap int64 `json:"memorySwap,omitempty"` // 内存+交换分区限制 (字节), -1 表示不限制

	// OOM 配置
	OomKillDisable bool `json:"oomKillDisable,omitempty"` // 禁用 OOM Killer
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

	// 新增: 资源限制
	Resources *ResourceConfig `json:"resources,omitempty"`

	// 新增: 网络模式 (bridge, host, none, container:<name|id>)
	NetworkMode string `json:"networkMode,omitempty"`

	// 新增: 特权模式
	Privileged bool `json:"privileged,omitempty"`
}

// BatchOperationRequest 批量操作请求
type BatchOperationRequest struct {
	ContainerIDs []string `json:"containerIds" binding:"required"`
	Force        bool     `json:"force,omitempty"` // 用于强制删除
}

// BatchOperationResult 批量操作结果
type BatchOperationResult struct {
	Success []string          `json:"success"` // 成功的容器 ID
	Failed  map[string]string `json:"failed"`  // 失败的容器 ID -> 错误信息
}

// TerminalMessage 终端消息结构体
type TerminalMessage struct {
	Type string `json:"type"`
	Data string `json:"data"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}
