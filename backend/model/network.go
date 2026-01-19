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
	IPAM            network.IPAM      `json:"ipam"`
	Labels          map[string]string `json:"labels"`
	Options         map[string]string `json:"options"`
	ContainersCount int               `json:"containersCount"` // 连接的容器数量
}

// NetworkDetail 网络详情 (包含连接的容器)
type NetworkDetail struct {
	NetworkInfo
	Containers map[string]NetworkContainer `json:"containers"` // 连接的容器
}

// NetworkContainer 连接到网络的容器信息
type NetworkContainer struct {
	Name        string `json:"name"`
	EndpointID  string `json:"endpointId"`
	MacAddress  string `json:"macAddress"`
	IPv4Address string `json:"ipv4Address"`
	IPv6Address string `json:"ipv6Address"`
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

// NetworkConnectRequest 连接容器到网络请求
type NetworkConnectRequest struct {
	ContainerID string `json:"containerId" binding:"required"`
	// 可选: 指定 IP 地址
	IPv4Address string `json:"ipv4Address,omitempty"`
	IPv6Address string `json:"ipv6Address,omitempty"`
	// 可选: 网络别名
	Aliases []string `json:"aliases,omitempty"`
}

// NetworkDisconnectRequest 从网络断开容器请求
type NetworkDisconnectRequest struct {
	ContainerID string `json:"containerId" binding:"required"`
	Force       bool   `json:"force,omitempty"`
}
