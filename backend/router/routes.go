package router

import (
	"whale-deck/backend/handler"
	"whale-deck/backend/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置所有 API 路由
func SetupRoutes(h *handler.Handler, r *gin.Engine) {
	// API v1 路由组
	v1 := r.Group("/api/v1")
	// 添加请求 ID 中间件
	v1.Use(middleware.RequestID())
	v1.Use(middleware.RequestLogger())

	// WebSocket 端点 for ping
	v1.GET("/ws", h.HandleWebSocket)
	// 首页网络，内存统计，cpu统计 ✅
	v1.GET("/ws/stats", h.HandleStatsWebSocket)

	// 总览 API ✅
	overview := v1.Group("/overview")
	{
		overview.GET("/summary", h.GetOverviewSummary)
		overview.GET("/system-info", h.GetSystemInfo)
	}

	// 容器 API ✅
	containers := v1.Group("/containers")
	{
		containers.GET("", h.ListContainers)
		containers.POST("", h.CreateContainer)
		containers.GET("/:id", h.GetContainer)
		containers.POST("/:id", h.UpdateContainer)
		containers.POST("/:id/start", h.StartContainer)
		containers.POST("/:id/stop", h.StopContainer)
		containers.POST("/:id/restart", h.RestartContainer)
		containers.DELETE("/:id", h.DeleteContainer)
		containers.GET("/:id/logs", h.GetContainerLogsTail)
		containers.GET("/:id/logs/stream", h.StreamContainerLogs)
		containers.GET("/:id/stats", h.GetContainerStats)
		containers.GET("/:id/terminal", h.HandleTerminal)
	}

	// 镜像 API
	images := v1.Group("/images")
	{
		images.GET("", h.ListImages)
		images.POST("/pull", h.PullImage)
		images.GET("/pull/:pullId/progress", h.GetImagePullProgress)

		images.POST("/load", h.LoadImage)
		images.GET("/:id/save", h.SaveImage)
		images.GET("/:id/inspect", h.InspectImage)

		images.DELETE("/:id", h.DeleteImage)
		images.POST("/:id/update", h.UpdateImage)
		images.GET("/update-tasks/:taskId", h.GetUpdateTask)
		images.POST("/:id/check-update", h.CheckImageUpdate)
		images.GET("/:id/update-status", h.GetImageUpdateStatus)
		images.GET("/updatable-images-count", h.GetUpdatableImagesCount)
	}

	// Compose 项目 API (原项目概念重命名为 compose)
	composes := v1.Group("/composes")
	{
		composes.GET("", h.ListComposes)
		composes.POST("", h.CreateCompose)
		composes.GET("/:name", h.GetCompose)
		composes.GET("/:name/compose", h.GetComposeFile)
		composes.POST("/:name/up", h.StartCompose)
		composes.POST("/:name/down", h.StopCompose)
		composes.DELETE("/:name", h.DeleteCompose)
	}

	// 网络 API
	networks := v1.Group("/networks")
	{
		networks.GET("", h.ListNetworks)
		networks.POST("", h.CreateNetwork)
		networks.DELETE("/:id", h.DeleteNetwork)
	}

	// 数据卷 API
	volumes := v1.Group("/volumes")
	{
		volumes.GET("", h.ListVolumes)
		volumes.POST("", h.CreateVolume)
		volumes.DELETE("/:name", h.DeleteVolume)
	}

	// 镜像源 API ✅
	registries := v1.Group("/registries")
	{
		registries.GET("", h.ListRegistries)
		registries.POST("", h.CreateRegistry)
		registries.PUT("/:id", h.UpdateRegistry)
		registries.DELETE("/:id", h.DeleteRegistry)
	}
}
