package handler

import (
	"net/http"

	"whale-deck/backend/service"

	"github.com/gorilla/websocket"
)

// Handler 主处理器结构体，包含所有服务依赖
type Handler struct {
	// 服务层依赖
	ImageService     *service.ImageService
	ComposeService   *service.ComposeService
	ContainerService *service.ContainerService
	NetworkService   *service.NetworkService
	VolumeService    *service.VolumeService
	OverviewService  *service.OverviewService
	RegistryService  *service.RegistryService
	AuthService      *service.AuthService

	// WebSocket 升级器
	upgrader websocket.Upgrader
}

// NewHandler 创建新的处理器实例
func NewHandler(
	imageService *service.ImageService,
	composeService *service.ComposeService,
	containerService *service.ContainerService,
	networkService *service.NetworkService,
	volumeService *service.VolumeService,
	overviewService *service.OverviewService,
	registryService *service.RegistryService,
	authService *service.AuthService,
) *Handler {
	// 设置服务间的依赖关系
	imageService.SetContainerService(containerService)

	return &Handler{
		ImageService:     imageService,
		ComposeService:   composeService,
		ContainerService: containerService,
		NetworkService:   networkService,
		VolumeService:    volumeService,
		OverviewService:  overviewService,
		RegistryService:  registryService,
		AuthService:      authService,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源
			},
		},
	}
}
