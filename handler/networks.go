package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/docker/docker/api/types/network"
	"github.com/gin-gonic/gin"
)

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

type CreateNetworkRequest struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver"`
	Internal   bool              `json:"internal"`
	Attachable bool              `json:"attachable"`
	Labels     map[string]string `json:"labels"`
	Options    map[string]string `json:"options"`
	IPAM       *network.IPAM     `json:"ipam,omitempty"`
}

func (h *Handler) ListNetworks(c *gin.Context) {
	ctx := context.Background()

	networks, err := h.dockerClient.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list networks")
		return
	}

	var result []NetworkInfo
	for _, net := range networks {
		result = append(result, NetworkInfo{
			ID:       net.ID[:12],
			Name:     net.Name,
			Driver:   net.Driver,
			Scope:    net.Scope,
			Created:  net.Created,
			Internal: net.Internal,
			IPAM:     net.IPAM,
			Labels:   net.Labels,
			Options:  net.Options,
		})
	}

	h.Success(c, result)
}

func (h *Handler) CreateNetwork(c *gin.Context) {
	var req CreateNetworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	// 构建网络配置
	networkConfig := network.CreateOptions{
		Driver:     req.Driver,
		Internal:   req.Internal,
		Attachable: req.Attachable,
		Labels:     req.Labels,
		Options:    req.Options,
	}

	if req.IPAM != nil {
		networkConfig.IPAM = req.IPAM
	}

	// 创建网络
	response, err := h.dockerClient.NetworkCreate(ctx, req.Name, networkConfig)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to create network: "+err.Error())
		return
	}

	h.Success(c, gin.H{
		"id":      response.ID,
		"warning": response.Warning,
		"message": "Network created successfully",
	})
}

func (h *Handler) DeleteNetwork(c *gin.Context) {
	networkID := c.Param("id")
	ctx := context.Background()

	if err := h.dockerClient.NetworkRemove(ctx, networkID); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to delete network: "+err.Error())
		return
	}

	h.Success(c, gin.H{"message": "Network deleted successfully"})
}
