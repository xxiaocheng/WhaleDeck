package handler

import (
	"context"
	"net/http"

	"whale-deck/backend/model"

	"github.com/gin-gonic/gin"
)

// ListVolumes 获取数据卷列表
func (h *Handler) ListVolumes(c *gin.Context) {
	ctx := context.Background()

	volumes, err := h.VolumeService.ListVolumes(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list volumes")
		return
	}

	Success(c, volumes)
}

// CreateVolume 创建数据卷
func (h *Handler) CreateVolume(c *gin.Context) {
	var req model.CreateVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	vol, err := h.VolumeService.CreateVolume(ctx, req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to create volume: "+err.Error())
		return
	}

	Success(c, gin.H{
		"name":       vol.Name,
		"mountpoint": vol.Mountpoint,
		"message":    "Volume created successfully",
	})
}

// DeleteVolume 删除数据卷
func (h *Handler) DeleteVolume(c *gin.Context) {
	volumeName := c.Param("name")
	ctx := context.Background()

	force := c.Query("force") == "true"

	if err := h.VolumeService.DeleteVolume(ctx, volumeName, force); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to delete volume: "+err.Error())
		return
	}

	Success(c, gin.H{"message": "Volume deleted successfully"})
}
