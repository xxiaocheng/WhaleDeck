package handler

import (
	"context"
	"net/http"

	"whale-deck/backend/model"
	"whale-deck/backend/service"

	"github.com/gin-gonic/gin"
)

// ListVolumes 获取数据卷列表
func (h *Handler) ListVolumes(c *gin.Context) {
	ctx := c.Request.Context()

	filter := &service.ListVolumesFilter{}
	if name := c.Query("name"); name != "" {
		filter.Names = []string{name}
	}

	volumes, err := h.VolumeService.ListVolumes(ctx, filter)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list volumes")
		return
	}

	Success(c, volumes)
}

// InspectVolume 获取数据卷详情
func (h *Handler) InspectVolume(c *gin.Context) {
	volumeName := c.Param("name")
	ctx := context.Background()

	volumeInfo, err := h.VolumeService.InspectVolume(ctx, volumeName)
	if err != nil {
		Error(c, http.StatusNotFound, "Volume not found: "+err.Error())
		return
	}

	Success(c, volumeInfo)
}

// PruneVolumes 清理未使用的数据卷
func (h *Handler) PruneVolumes(c *gin.Context) {
	ctx := context.Background()

	report, err := h.VolumeService.PruneVolumes(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to prune volumes: "+err.Error())
		return
	}

	Success(c, gin.H{
		"volumesDeleted": report.VolumesDeleted,
		"spaceReclaimed": report.SpaceReclaimed,
		"message":        "Volumes pruned successfully",
	})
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
