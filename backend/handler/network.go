package handler

import (
	"context"
	"net/http"

	"whale-deck/backend/model"

	"github.com/gin-gonic/gin"
)

// ListNetworks 获取网络列表
func (h *Handler) ListNetworks(c *gin.Context) {
	ctx := context.Background()

	networks, err := h.NetworkService.ListNetworks(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list networks")
		return
	}

	Success(c, networks)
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
