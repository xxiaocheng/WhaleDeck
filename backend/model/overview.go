package model

import "time"

// OverviewSummary 总览摘要结构体
type OverviewSummary struct {
	Status            string `json:"status"`
	ProjectsTotal     int    `json:"projectsTotal"`
	ProjectsRunning   int    `json:"projectsRunning"`
	ContainersTotal   int    `json:"containersTotal"`
	ContainersRunning int    `json:"containersRunning"`
	ImagesTotal       int    `json:"imagesTotal"`
	ImagesSize        int64  `json:"imagesSize"`
	ImagesUpdatable   int    `json:"imagesUpdatable"` // 可更新镜像数量
}

// SystemStats 系统统计信息结构体
type SystemStats struct {
	Timestamp       time.Time `json:"timestamp"`
	CPUPercentTotal float64   `json:"cpuPercentTotal"` // 所有容器 CPU 百分比之和（单核=100%）
	MemUsedTotal    uint64    `json:"memUsedTotal"`    // 已用内存总和（字节，已排除 cache）
	MemLimitTotal   uint64    `json:"memLimitTotal"`   // 内存上限总和（字节）
	NetRxBytesTotal uint64    `json:"netRxBytesTotal"` // 下行累计（字节）
	NetTxBytesTotal uint64    `json:"netTxBytesTotal"` // 上行累计（字节）
	ContainerCount  int       `json:"containerCount"`
}

// ContainerStatsData 容器统计数据结构体
type ContainerStatsData struct {
	ContainerID string    `json:"containerId"`
	Timestamp   time.Time `json:"timestamp"`
	CPU         float64   `json:"cpu"`
	Memory      uint64    `json:"memory"`
	Network     float64   `json:"network"`
}

type SystemInfo struct {
	DockerVersion  string   `json:"dockerVersion"`  // Docker 引擎版本
	APIVersion     string   `json:"apiVersion"`     // Docker API 版本
	GoVersion      string   `json:"goVersion"`      // 编译 Docker 的 Go 版本
	OS             string   `json:"os"`             // 操作系统
	Arch           string   `json:"arch"`           // 系统架构
	KernelVersion  string   `json:"kernelVersion"`  // 内核版本
	CPUs           int      `json:"cpus"`           // CPU 核心数
	TotalMemory    int64    `json:"totalMemory"`    // 总内存（字节）
	ContainerCount int      `json:"containerCount"` // 当前容器总数
	RunningCount   int      `json:"runningCount"`   // 正在运行的容器数
	StoppedCount   int      `json:"stoppedCount"`   // 已停止的容器数
	ImageCount     int      `json:"imageCount"`     // 镜像数量
	Registry       string   `json:"registry"`       // 默认镜像仓库（如 index.docker.io）
	Driver         string   `json:"driver"`         // 存储驱动（如 overlay2）
	Plugins        []string `json:"plugins"`        // 已启用的插件
}

// DiskUsageItem 磁盘使用项
type DiskUsageItem struct {
	TotalCount  int   `json:"totalCount"`  // 总数量
	ActiveCount int   `json:"activeCount"` // 活跃数量
	Size        int64 `json:"size"`        // 总大小（字节）
	Reclaimable int64 `json:"reclaimable"` // 可回收空间（字节）
}

// DiskUsage Docker 磁盘使用情况 (docker system df)
type DiskUsage struct {
	Images     DiskUsageItem `json:"images"`
	Containers DiskUsageItem `json:"containers"`
	Volumes    DiskUsageItem `json:"volumes"`
	BuildCache DiskUsageItem `json:"buildCache"`
}
