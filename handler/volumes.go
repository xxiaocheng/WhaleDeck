package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/docker/docker/api/types/container"
	volumetypes "github.com/docker/docker/api/types/volume"
	"github.com/gin-gonic/gin"
)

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

type CreateVolumeRequest struct {
	Name    string            `json:"name"`
	Driver  string            `json:"driver"`
	Labels  map[string]string `json:"labels"`
	Options map[string]string `json:"options"`
}

func (h *Handler) ListVolumes(c *gin.Context) {
	ctx := context.Background()

	volumesResponse, err := h.dockerClient.VolumeList(ctx, volumetypes.ListOptions{})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list volumes")
		return
	}

	// 获取所有容器以检查卷使用情况
	containers, err := h.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list containers")
		return
	}

	// 创建卷使用情况映射
	volumeUsage := make(map[string]bool)
	for _, container := range containers {
		for _, mount := range container.Mounts {
			if mount.Type == "volume" {
				volumeUsage[mount.Name] = true
			}
		}
	}

	var result []VolumeInfo
	for _, vol := range volumesResponse.Volumes {
		// 解析创建时间
		var created time.Time
		if vol.CreatedAt != "" {
			if parsedTime, err := time.Parse(time.RFC3339Nano, vol.CreatedAt); err == nil {
				created = parsedTime
			}
		}

		result = append(result, VolumeInfo{
			Name:       vol.Name,
			Driver:     vol.Driver,
			Mountpoint: vol.Mountpoint,
			Created:    created,
			Status:     vol.Status,
			Labels:     vol.Labels,
			Options:    vol.Options,
			Scope:      vol.Scope,
			InUse:      volumeUsage[vol.Name],
		})
	}

	h.Success(c, result)
}

func (h *Handler) CreateVolume(c *gin.Context) {
	var req CreateVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	// 创建卷
	vol, err := h.dockerClient.VolumeCreate(ctx, volumetypes.CreateOptions{
		Name:       req.Name,
		Driver:     req.Driver,
		Labels:     req.Labels,
		DriverOpts: req.Options,
	})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to create volume: "+err.Error())
		return
	}

	h.Success(c, gin.H{
		"name":       vol.Name,
		"mountpoint": vol.Mountpoint,
		"message":    "Volume created successfully",
	})
}

func (h *Handler) DeleteVolume(c *gin.Context) {
	volumeName := c.Param("name")
	ctx := context.Background()

	force := c.Query("force") == "true"

	if err := h.dockerClient.VolumeRemove(ctx, volumeName, force); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to delete volume: "+err.Error())
		return
	}

	h.Success(c, gin.H{"message": "Volume deleted successfully"})
}
