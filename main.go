package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"whale-deck/backend/config"
	"whale-deck/backend/handler"
	"whale-deck/backend/router"
	"whale-deck/backend/service"
	"whale-deck/backend/storage"
	"whale-deck/backend/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置（全局单例）
	config.Init()
	cfg := config.Get()

	// 初始化日志
	err := utils.InitLogger(cfg.Log)
	if err != nil {
		panic(err)
	}
	//
	gin.DefaultWriter = utils.Logger.Writer()
	gin.DefaultErrorWriter = utils.Logger.Writer()

	// 初始化 Docker 客户端
	dockerClient, err := service.NewDockerClient()
	if err != nil {
		utils.Logger.Fatalf("Failed to initialize Docker client: %v", err)
	}
	defer dockerClient.Close()

	// 初始化存储层
	composeStorage, err := storage.NewComposeStorage("data/projects")
	if err != nil {
		utils.Logger.Fatalf("Failed to initialize compose storage: %v", err)
	}

	// 初始化服务层
	imageService := service.NewImageService(dockerClient)
	composeService := service.NewComposeService(dockerClient, composeStorage)
	containerService := service.NewContainerService(dockerClient)
	networkService := service.NewNetworkService(dockerClient)
	volumeService := service.NewVolumeService(dockerClient)
	overviewService := service.NewOverviewService(dockerClient, imageService)
	registryService := service.NewRegistryService()
	authService := service.NewAuthService()

	// 初始化处理器层
	h := handler.NewHandler(
		imageService,
		composeService,
		containerService,
		networkService,
		volumeService,
		overviewService,
		registryService,
		authService,
	)

	// 设置 Gin 模式
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建 Gin 引擎
	r := gin.Default()

	// 使用 Gin 自带的 Recovery 并结合 logrus
	r.Use(gin.LoggerWithWriter(utils.Logger.Writer()))
	r.Use(gin.RecoveryWithWriter(utils.Logger.Writer()))

	// 配置 CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 静态文件服务
	r.Static("/static", "./web/dist/static")
	r.StaticFile("/", "./web/dist/index.html")

	// 设置 API 路由
	router.SetupRoutes(h, r, cfg.AuthEnabled)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// 启动服务器
	go func() {
		utils.Logger.Infof("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	utils.Logger.Info("Shutting down server...")

	// 优雅关闭，超时时间为 30 秒
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		utils.Logger.Fatal("Server forced to shutdown:", err)
	}

	utils.Logger.Info("Server exited")
}
