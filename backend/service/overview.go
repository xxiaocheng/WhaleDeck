package service

import (
	"context"
	"runtime"
	"time"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
)

// OverviewService 总览服务
type OverviewService struct {
	dockerClient *DockerClient
}

// NewOverviewService 创建新的总览服务实例
func NewOverviewService(dockerClient *DockerClient) *OverviewService {
	return &OverviewService{
		dockerClient: dockerClient,
	}
}

// GetSummary 获取总览摘要
func (s *OverviewService) GetSummary(ctx context.Context) (model.OverviewSummary, error) {
	// 获取容器信息
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return model.OverviewSummary{}, err
	}

	// 获取镜像信息
	images, err := s.dockerClient.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return model.OverviewSummary{}, err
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
	if err := s.dockerClient.Ping(); err != nil {
		status = "错误"
	}

	return model.OverviewSummary{
		Status:            status,
		ProjectsTotal:     len(projectsMap),
		ProjectsRunning:   len(projectsRunning),
		ContainersTotal:   len(containers),
		ContainersRunning: containersRunning,
		ImagesTotal:       len(images),
		ImagesSize:        imagesSize,
		UpdatableImages:   0, // TODO: 实现镜像更新检查
	}, nil
}

// GetSystemStats 获取系统统计信息
func (s *OverviewService) GetSystemStats() model.SystemStats {
	// 获取系统统计信息
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 简化的 CPU 使用率计算（实际项目中应该使用更精确的方法）
	cpuUsage := 0.0 // TODO: 实现真实的 CPU 使用率获取

	// 内存使用率计算
	memoryUsage := float64(m.Alloc) / float64(m.Sys) * 100

	return model.SystemStats{
		Timestamp: time.Now(),
		CPU:       cpuUsage,
		Memory:    memoryUsage,
		Network:   0.0, // TODO: 实现网络使用率获取
	}
}
