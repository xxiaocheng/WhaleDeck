package service

import (
	"context"
	"time"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/container"
	volumetypes "github.com/docker/docker/api/types/volume"
)

// VolumeService 数据卷服务
type VolumeService struct {
	dockerClient *DockerClient
}

// NewVolumeService 创建新的数据卷服务实例
func NewVolumeService(dockerClient *DockerClient) *VolumeService {
	return &VolumeService{
		dockerClient: dockerClient,
	}
}

// ListVolumes 获取数据卷列表
func (s *VolumeService) ListVolumes(ctx context.Context) ([]model.VolumeInfo, error) {
	volumesResponse, err := s.dockerClient.VolumeList(ctx, volumetypes.ListOptions{})
	if err != nil {
		return nil, err
	}

	// 获取所有容器以检查卷使用情况
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, err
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

	var result []model.VolumeInfo
	for _, vol := range volumesResponse.Volumes {
		// 解析创建时间
		var created time.Time
		if vol.CreatedAt != "" {
			if parsedTime, err := time.Parse(time.RFC3339Nano, vol.CreatedAt); err == nil {
				created = parsedTime
			}
		}

		result = append(result, model.VolumeInfo{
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

	return result, nil
}

// CreateVolume 创建数据卷
func (s *VolumeService) CreateVolume(ctx context.Context, req model.CreateVolumeRequest) (volumetypes.Volume, error) {
	return s.dockerClient.VolumeCreate(ctx, volumetypes.CreateOptions{
		Name:       req.Name,
		Driver:     req.Driver,
		Labels:     req.Labels,
		DriverOpts: req.Options,
	})
}

// DeleteVolume 删除数据卷
func (s *VolumeService) DeleteVolume(ctx context.Context, volumeName string, force bool) error {
	return s.dockerClient.VolumeRemove(ctx, volumeName, force)
}
