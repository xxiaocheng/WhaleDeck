package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PruneImages 清理未使用的镜像
func (h *Handler) PruneImages(c *gin.Context) {
	ctx := context.Background()

	report, err := h.ImageService.PruneImages(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to prune images: "+err.Error())
		return
	}

	Success(c, gin.H{
		"imagesDeleted":  report.ImagesDeleted,
		"spaceReclaimed": report.SpaceReclaimed,
		"message":        "Images pruned successfully",
	})
}

// PruneContainers 清理已停止的容器
func (h *Handler) PruneContainers(c *gin.Context) {
	ctx := context.Background()

	report, err := h.ContainerService.PruneContainers(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to prune containers: "+err.Error())
		return
	}

	Success(c, gin.H{
		"containersDeleted": report.ContainersDeleted,
		"spaceReclaimed":    report.SpaceReclaimed,
		"message":           "Containers pruned successfully",
	})
}

// PruneNetworks 清理未使用的网络
func (h *Handler) PruneNetworks(c *gin.Context) {
	ctx := context.Background()

	report, err := h.NetworkService.PruneNetworks(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to prune networks: "+err.Error())
		return
	}

	Success(c, gin.H{
		"networksDeleted": report.NetworksDeleted,
		"message":         "Networks pruned successfully",
	})
}

// PruneAll 清理所有未使用资源 (相当于 docker system prune)
func (h *Handler) PruneAll(c *gin.Context) {
	ctx := context.Background()

	// 获取是否清理卷的参数
	pruneVolumes := c.Query("volumes") == "true"

	var result = gin.H{
		"message": "System pruned successfully",
	}

	// 清理已停止的容器
	containerReport, err := h.ContainerService.PruneContainers(ctx)
	if err == nil {
		result["containersDeleted"] = containerReport.ContainersDeleted
		result["containerSpaceReclaimed"] = containerReport.SpaceReclaimed
	}

	// 清理未使用的网络
	networkReport, err := h.NetworkService.PruneNetworks(ctx)
	if err == nil {
		result["networksDeleted"] = networkReport.NetworksDeleted
	}

	// 清理悬空镜像
	imageReport, err := h.ImageService.PruneImages(ctx)
	if err == nil {
		result["imagesDeleted"] = imageReport.ImagesDeleted
		result["imageSpaceReclaimed"] = imageReport.SpaceReclaimed
	}

	// 如果指定了清理卷
	if pruneVolumes {
		volumeReport, err := h.VolumeService.PruneVolumes(ctx)
		if err == nil {
			result["volumesDeleted"] = volumeReport.VolumesDeleted
			result["volumeSpaceReclaimed"] = volumeReport.SpaceReclaimed
		}
	}

	Success(c, result)
}

// GetDiskUsage 获取 Docker 磁盘使用情况 (docker system df)
func (h *Handler) GetDiskUsage(c *gin.Context) {
	ctx := context.Background()

	usage, err := h.OverviewService.GetDiskUsage(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get disk usage: "+err.Error())
		return
	}

	Success(c, usage)
}
