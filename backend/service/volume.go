package service

import (
	"context"
	"time"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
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

type ListVolumesFilter struct {
	Names []string
}

// ListVolumes 获取数据卷列表
func (s *VolumeService) ListVolumes(ctx context.Context, f *ListVolumesFilter) ([]model.VolumeInfo, error) {
	opts := volumetypes.ListOptions{}
	if f != nil {
		fs := filters.NewArgs()
		for _, name := range f.Names {
			if name != "" {
				fs.Add("name", name)
			}
		}
		opts.Filters = fs
	}

	volumesResponse, err := s.dockerClient.VolumeList(ctx, opts)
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

// InspectVolume 获取数据卷详情
func (s *VolumeService) InspectVolume(ctx context.Context, volumeName string) (*model.VolumeInfo, error) {
	vol, err := s.dockerClient.VolumeInspect(ctx, volumeName)
	if err != nil {
		return nil, err
	}

	// 检查卷是否被使用
	containers, err := s.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	inUse := false
	if err == nil {
		for _, c := range containers {
			for _, mount := range c.Mounts {
				if mount.Type == "volume" && mount.Name == volumeName {
					inUse = true
					break
				}
			}
			if inUse {
				break
			}
		}
	}

	// 解析创建时间
	var created time.Time
	if vol.CreatedAt != "" {
		if parsedTime, err := time.Parse(time.RFC3339Nano, vol.CreatedAt); err == nil {
			created = parsedTime
		}
	}

	return &model.VolumeInfo{
		Name:       vol.Name,
		Driver:     vol.Driver,
		Mountpoint: vol.Mountpoint,
		Created:    created,
		Status:     vol.Status,
		Labels:     vol.Labels,
		Options:    vol.Options,
		Scope:      vol.Scope,
		InUse:      inUse,
	}, nil
}

// PruneVolumes 清理未使用的数据卷
func (s *VolumeService) PruneVolumes(ctx context.Context) (volumetypes.PruneReport, error) {
	return s.dockerClient.VolumesPrune(ctx, filters.Args{})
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
