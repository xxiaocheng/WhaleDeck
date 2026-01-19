package service

import (
	"context"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/filters"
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

type ListNetworksFilter struct {
	Names []string
	IDs   []string
}

// ListNetworks 获取网络列表
func (s *NetworkService) ListNetworks(ctx context.Context, f *ListNetworksFilter) ([]model.NetworkInfo, error) {
	opts := network.ListOptions{}
	if f != nil {
		fs := filters.NewArgs()
		for _, name := range f.Names {
			if name != "" {
				fs.Add("name", name)
			}
		}
		for _, id := range f.IDs {
			if id != "" {
				fs.Add("id", id)
			}
		}
		opts.Filters = fs
	}

	networks, err := s.dockerClient.NetworkList(ctx, opts)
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
			Options:         net.Options,
			ContainersCount: len(net.Containers),
		})
	}

	return result, nil
}

// InspectNetwork 获取网络详情
func (s *NetworkService) InspectNetwork(ctx context.Context, networkID string) (*model.NetworkDetail, error) {
	netResource, err := s.dockerClient.NetworkInspect(ctx, networkID, network.InspectOptions{})
	if err != nil {
		return nil, err
	}

	// 转换容器信息
	containers := make(map[string]model.NetworkContainer)
	for id, endpoint := range netResource.Containers {
		containers[id] = model.NetworkContainer{
			Name:        endpoint.Name,
			EndpointID:  endpoint.EndpointID,
			MacAddress:  endpoint.MacAddress,
			IPv4Address: endpoint.IPv4Address,
			IPv6Address: endpoint.IPv6Address,
		}
	}

	return &model.NetworkDetail{
		NetworkInfo: model.NetworkInfo{
			ID:       netResource.ID[:12],
			Name:     netResource.Name,
			Driver:   netResource.Driver,
			Scope:    netResource.Scope,
			Created:  netResource.Created,
			Internal: netResource.Internal,
			IPAM:     netResource.IPAM,
			Labels:   netResource.Labels,
			Options:         netResource.Options,
			ContainersCount: len(netResource.Containers),
		},
		Containers: containers,
	}, nil
}

// ConnectContainer 连接容器到网络
func (s *NetworkService) ConnectContainer(ctx context.Context, networkID string, req model.NetworkConnectRequest) error {
	endpointConfig := &network.EndpointSettings{}

	// 配置 IP 地址
	if req.IPv4Address != "" || req.IPv6Address != "" {
		endpointConfig.IPAMConfig = &network.EndpointIPAMConfig{
			IPv4Address: req.IPv4Address,
			IPv6Address: req.IPv6Address,
		}
	}

	// 配置网络别名
	if len(req.Aliases) > 0 {
		endpointConfig.Aliases = req.Aliases
	}

	return s.dockerClient.NetworkConnect(ctx, networkID, req.ContainerID, endpointConfig)
}

// DisconnectContainer 从网络断开容器
func (s *NetworkService) DisconnectContainer(ctx context.Context, networkID string, req model.NetworkDisconnectRequest) error {
	return s.dockerClient.NetworkDisconnect(ctx, networkID, req.ContainerID, req.Force)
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

// PruneNetworks 清理未使用的网络
func (s *NetworkService) PruneNetworks(ctx context.Context) (network.PruneReport, error) {
	return s.dockerClient.NetworksPrune(ctx, filters.Args{})
}
