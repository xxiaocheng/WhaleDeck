package api

import (
	"github.com/gin-gonic/gin"
	"github.com/whale-deck/whale-deck/docker"
	"github.com/whale-deck/whale-deck/handler"
)

func SetupRoutes(r *gin.Engine, dockerClient *docker.Client) {
	// 创建处理器
	h := handler.NewHandler(dockerClient)
	authHandler := handler.NewAuthHandler()

	// API v1 路由组
	v1 := r.Group("/api/v1")

	// 鉴权路由（不需要 JWT）
	auth := v1.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
	}

	// 需要鉴权的路由
	protected := v1.Group("/")
	protected.Use(authHandler.JWTMiddleware())
	{
		// 用户信息
		protected.GET("/auth/me", authHandler.GetMe)

		// WebSocket 端点
		protected.GET("/ws", h.HandleWebSocket)
		protected.GET("/ws/stats", h.HandleStatsWebSocket)

		// 总览 API
		overview := protected.Group("/overview")
		{
			overview.GET("/summary", h.GetOverviewSummary)
		}

		// 容器 API
		containers := protected.Group("/containers")
		{
			containers.GET("", h.ListContainers)
			containers.POST("", h.CreateContainer)
			containers.GET("/:id", h.GetContainer)
			containers.POST("/:id", h.UpdateContainer)
			containers.POST("/:id/start", h.StartContainer)
			containers.POST("/:id/stop", h.StopContainer)
			containers.POST("/:id/restart", h.RestartContainer)
			containers.DELETE("/:id", h.DeleteContainer)
			containers.GET("/:id/logs", h.GetContainerLogs)
			containers.GET("/:id/stats", h.GetContainerStats)
			containers.POST("/:id/terminal", h.HandleTerminal)
		}

		// 镜像 API
		images := protected.Group("/images")
		{
			images.GET("", h.ListImages)
			images.POST("/pull", h.PullImage)
			images.POST("/import", h.ImportImage)
			images.POST("/export", h.ExportImage)
			images.DELETE("/:id", h.DeleteImage)
			images.POST("/:id/update", h.UpdateImage)
		}

		// 项目 API
		projects := protected.Group("/projects")
		{
			projects.GET("", h.ListProjects)
			projects.POST("", h.CreateProject)
			projects.GET("/:name", h.GetProject)
			projects.GET("/:name/compose", h.GetProjectCompose)
			projects.POST("/:name/up", h.StartProject)
			projects.POST("/:name/down", h.StopProject)
			projects.DELETE("/:name", h.DeleteProject)
		}

		// 网络 API
		networks := protected.Group("/networks")
		{
			networks.GET("", h.ListNetworks)
			networks.POST("", h.CreateNetwork)
			networks.DELETE("/:id", h.DeleteNetwork)
		}

		// 数据卷 API
		volumes := protected.Group("/volumes")
		{
			volumes.GET("", h.ListVolumes)
			volumes.POST("", h.CreateVolume)
			volumes.DELETE("/:name", h.DeleteVolume)
		}

		// 镜像源 API
		registries := protected.Group("/registries")
		{
			registries.GET("", h.ListRegistries)
			registries.POST("", h.CreateRegistry)
			registries.PUT("/:id", h.UpdateRegistry)
			registries.DELETE("/:id", h.DeleteRegistry)
		}
	}
}
