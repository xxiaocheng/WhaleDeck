package model

import (
	"time"

	"github.com/docker/docker/api/types/network"
)

// NetworkInfo 网络信息结构体
type NetworkInfo struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Driver   string            `json:"driver"`
	Scope    string            `json:"scope"`
	Created  time.Time         `json:"created"`
	Internal bool              `json:"internal"`
	IPAM     network.IPAM      `json:"ipam"`
	Labels   map[string]string `json:"labels"`
	Options  map[string]string `json:"options"`
}

// CreateNetworkRequest 创建网络请求结构体
type CreateNetworkRequest struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver"`
	Internal   bool              `json:"internal"`
	Attachable bool              `json:"attachable"`
	Labels     map[string]string `json:"labels"`
	Options    map[string]string `json:"options"`
	IPAM       *network.IPAM     `json:"ipam,omitempty"`
}
