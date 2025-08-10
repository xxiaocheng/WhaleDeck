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
	UpdatableImages   int    `json:"updatableImages"`
}

// SystemStats 系统统计信息结构体
type SystemStats struct {
	Timestamp time.Time `json:"timestamp"`
	CPU       float64   `json:"cpu"`
	Memory    float64   `json:"memory"`
	Network   float64   `json:"network"`
}

// ContainerStatsData 容器统计数据结构体
type ContainerStatsData struct {
	ContainerID string    `json:"containerId"`
	Timestamp   time.Time `json:"timestamp"`
	CPU         float64   `json:"cpu"`
	Memory      uint64    `json:"memory"`
	Network     float64   `json:"network"`
}
