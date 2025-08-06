package handler

import (
	"context"
	"net/http"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/gin-gonic/gin"
)

type OverviewSummary struct {
	Status            string `json:"status"`
	ProjectsTotal     int    `json:"projectsTotal"`
	ProjectsRunning   int    `json:"projectsRunning"`
	ContainersTotal   int    `json:"containersTotal"`
	ContainersRunning int    `json:"containersRunning"`
	ImagesTotal       int    `json:"imagesTotal"`
	ImagesSize        int64  `json:"imagesSize"`
	UpdatableImages   int    `json:"updatableImages"`
}

func (h *Handler) GetOverviewSummary(c *gin.Context) {
	ctx := context.Background()

	// 获取容器信息
	containers, err := h.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list containers")
		return
	}

	// 获取镜像信息
	images, err := h.dockerClient.ImageList(ctx, image.ListOptions{})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list images")
		return
	}

	// 计算统计信息
	var containersRunning int
	var projectsMap = make(map[string]bool)
	var projectsRunning = make(map[string]bool)

	for _, container := range containers {
		if container.State == "running" {
			containersRunning++
		}

		// 检查是否属于项目（通过 compose project 标签）
		if projectName, ok := container.Labels["com.docker.compose.project"]; ok {
			projectsMap[projectName] = true
			if container.State == "running" {
				projectsRunning[projectName] = true
			}
		}
	}

	// 计算镜像总大小
	var imagesSize int64
	for _, image := range images {
		imagesSize += image.Size
	}

	// 检查 Docker 状态
	status := "良好"
	if err := h.dockerClient.Ping(); err != nil {
		status = "错误"
	}

	summary := OverviewSummary{
		Status:            status,
		ProjectsTotal:     len(projectsMap),
		ProjectsRunning:   len(projectsRunning),
		ContainersTotal:   len(containers),
		ContainersRunning: containersRunning,
		ImagesTotal:       len(images),
		ImagesSize:        imagesSize,
		UpdatableImages:   0, // TODO: 实现镜像更新检查
	}

	h.Success(c, summary)
}
