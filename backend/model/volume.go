package model

import "time"

// VolumeInfo 数据卷信息结构体
type VolumeInfo struct {
	Name       string                 `json:"name"`
	Driver     string                 `json:"driver"`
	Mountpoint string                 `json:"mountpoint"`
	Created    time.Time              `json:"created"`
	Status     map[string]interface{} `json:"status"`
	Labels     map[string]string      `json:"labels"`
	Options    map[string]string      `json:"options"`
	Scope      string                 `json:"scope"`
	InUse      bool                   `json:"inUse"`
}

// CreateVolumeRequest 创建数据卷请求结构体
type CreateVolumeRequest struct {
	Name    string            `json:"name"`
	Driver  string            `json:"driver"`
	Labels  map[string]string `json:"labels"`
	Options map[string]string `json:"options"`
}
