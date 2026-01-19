package handler

import (
	"context"
	"net/http"

	"whale-deck/backend/model"
	"whale-deck/backend/service"

	"github.com/gin-gonic/gin"
)

// ListNetworks 获取网络列表
func (h *Handler) ListNetworks(c *gin.Context) {
	ctx := c.Request.Context()

	filter := &service.ListNetworksFilter{}
	if name := c.Query("name"); name != "" {
		filter.Names = []string{name}
	}

	networks, err := h.NetworkService.ListNetworks(ctx, filter)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list networks")
		return
	}

	Success(c, networks)
}

// InspectNetwork 获取网络详情
func (h *Handler) InspectNetwork(c *gin.Context) {
	networkID := c.Param("id")
	ctx := context.Background()

	networkDetail, err := h.NetworkService.InspectNetwork(ctx, networkID)
	if err != nil {
		Error(c, http.StatusNotFound, "Network not found: "+err.Error())
		return
	}

	Success(c, networkDetail)
}

// ConnectContainer 连接容器到网络
func (h *Handler) ConnectContainer(c *gin.Context) {
	networkID := c.Param("id")
	var req model.NetworkConnectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	if err := h.NetworkService.ConnectContainer(ctx, networkID, req); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to connect container: "+err.Error())
		return
	}

	Success(c, gin.H{"message": "Container connected to network successfully"})
}

// DisconnectContainer 从网络断开容器
func (h *Handler) DisconnectContainer(c *gin.Context) {
	networkID := c.Param("id")
	var req model.NetworkDisconnectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	if err := h.NetworkService.DisconnectContainer(ctx, networkID, req); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to disconnect container: "+err.Error())
		return
	}

	Success(c, gin.H{"message": "Container disconnected from network successfully"})
}

// CreateNetwork 创建网络
func (h *Handler) CreateNetwork(c *gin.Context) {
	var req model.CreateNetworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	response, err := h.NetworkService.CreateNetwork(ctx, req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to create network: "+err.Error())
		return
	}

	Success(c, gin.H{
		"id":      response.ID,
		"warning": response.Warning,
		"message": "Network created successfully",
	})
}

// DeleteNetwork 删除网络
func (h *Handler) DeleteNetwork(c *gin.Context) {
	networkID := c.Param("id")
	ctx := context.Background()

	if err := h.NetworkService.DeleteNetwork(ctx, networkID); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to delete network: "+err.Error())
		return
	}

	Success(c, gin.H{"message": "Network deleted successfully"})
}
