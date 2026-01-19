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

		// 文件管理 API
		containers.GET("/:id/files", h.ListFiles)
		containers.GET("/:id/files/content", h.GetFileContent)
		containers.PUT("/:id/files/content", h.SaveFileContent)
		containers.GET("/:id/files/download", h.DownloadFile)
		containers.POST("/:id/files/upload", h.UploadFile)
		containers.DELETE("/:id/files", h.DeleteFile)
		containers.POST("/:id/files/mkdir", h.CreateDirectory)
		containers.POST("/:id/files/rename", h.RenameFile)

		// 批量操作
		containers.POST("/batch/start", h.BatchStartContainers)
		containers.POST("/batch/stop", h.BatchStopContainers)
		containers.POST("/batch/restart", h.BatchRestartContainers)
		containers.POST("/batch/delete", h.BatchDeleteContainers)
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

		// 新增：镜像标签和搜索
		images.POST("/:id/tag", h.TagImage)
		images.GET("/:id/history", h.GetImageHistory)
		images.GET("/search", h.SearchImages)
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

		// 新增：编辑和扩展
		composes.PUT("/:name", h.UpdateCompose)
		composes.POST("/:name/scale", h.ScaleCompose)
		composes.GET("/:name/logs", h.GetComposeLogs)
		composes.GET("/:name/logs/stream", h.StreamComposeLogs)
	}

	// 网络 API
	networks := v1.Group("/networks")
	{
		networks.GET("", h.ListNetworks)
		networks.POST("", h.CreateNetwork)
		networks.GET("/:id", h.InspectNetwork)
		networks.DELETE("/:id", h.DeleteNetwork)

		// 新增：连接/断开容器
		networks.POST("/:id/connect", h.ConnectContainer)
		networks.POST("/:id/disconnect", h.DisconnectContainer)
	}

	// 数据卷 API
	volumes := v1.Group("/volumes")
	{
		volumes.GET("", h.ListVolumes)
		volumes.POST("", h.CreateVolume)
		volumes.GET("/:name", h.InspectVolume)
		volumes.DELETE("/:name", h.DeleteVolume)

		// 新增：清理未使用卷
		volumes.POST("/prune", h.PruneVolumes)
	}

	// 镜像源 API ✅
	registries := v1.Group("/registries")
	{
		registries.GET("", h.ListRegistries)
		registries.POST("", h.CreateRegistry)
		registries.PUT("/:id", h.UpdateRegistry)
		registries.DELETE("/:id", h.DeleteRegistry)
	}

	// 系统清理 API (docker system prune)
	system := v1.Group("/system")
	{
		system.GET("/disk-usage", h.GetDiskUsage)
		system.POST("/prune", h.PruneAll)
		system.POST("/prune/images", h.PruneImages)
		system.POST("/prune/containers", h.PruneContainers)
		system.POST("/prune/networks", h.PruneNetworks)
	}
}
