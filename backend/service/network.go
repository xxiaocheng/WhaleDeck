package service

import (
	"context"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/network"
)

// NetworkService 网络服务
type NetworkService struct {
	dockerClient *DockerClient
}

// NewNetworkService 创建新的网络服务实例
func NewNetworkService(dockerClient *DockerClient) *NetworkService {
	return &NetworkService{
		dockerClient: dockerClient,
	}
}

// ListNetworks 获取网络列表
func (s *NetworkService) ListNetworks(ctx context.Context) ([]model.NetworkInfo, error) {
	networks, err := s.dockerClient.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []model.NetworkInfo
	for _, net := range networks {
		result = append(result, model.NetworkInfo{
			ID:       net.ID[:12],
			Name:     net.Name,
			Driver:   net.Driver,
			Scope:    net.Scope,
			Created:  net.Created,
			Internal: net.Internal,
			IPAM:     net.IPAM,
			Labels:   net.Labels,
			Options:  net.Options,
		})
	}

	return result, nil
}

// CreateNetwork 创建网络
func (s *NetworkService) CreateNetwork(ctx context.Context, req model.CreateNetworkRequest) (network.CreateResponse, error) {
	// 构建网络配置
	networkConfig := network.CreateOptions{
		Driver:     req.Driver,
		Internal:   req.Internal,
		Attachable: req.Attachable,
		Labels:     req.Labels,
		Options:    req.Options,
	}

	if req.IPAM != nil {
		networkConfig.IPAM = req.IPAM
	}

	return s.dockerClient.NetworkCreate(ctx, req.Name, networkConfig)
}

// DeleteNetwork 删除网络
func (s *NetworkService) DeleteNetwork(ctx context.Context, networkID string) error {
	return s.dockerClient.NetworkRemove(ctx, networkID)
}
