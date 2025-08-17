package config

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type LogConfig struct {
	Level      string
	Format     string
	EnableFile bool
	FilePath   string
}

// Config 应用配置结构体
type Config struct {
	Port        string
	Environment string
	DockerHost  string
	Username    string
	Password    string
	JWTSecret   string
	AuthEnabled bool
	Log         LogConfig
	BaseDataDir string
	// Registry settings
	RegistriesFile string
}

// LoadConfig 加载配置
func LoadConfig() *Config {
	// 尝试加载 .env 文件（如果存在）
	_ = godotenv.Load()

	return &Config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("GIN_MODE", "debug"),
		DockerHost:  getEnv("DOCKER_HOST", "unix:///var/run/docker.sock"),
		Username:    getEnv("USERNAME", "admin"),
		Password:    getEnv("PASSWORD", "admin123"),
		JWTSecret:   getEnv("JWT_SECRET", "whale-deck-secret-key"),
		AuthEnabled: getEnv("AUTH_ENABLED", "true") == "true",
		Log: LogConfig{
			Level:      getEnv("LOG_LEVEL", logrus.DebugLevel.String()),
			Format:     getEnv("LOG_FORMAT", "json"),
			EnableFile: getEnv("LOG_ENABLE_FILE", "true") == "true",
			FilePath:   getEnv("LOG_FILE_PATH", "./logs/app.log"),
		},
		BaseDataDir:    getEnv("BASE_DATA_DIR", "/data"),
		RegistriesFile: filepath.Join(getEnv("BASE_DATA_DIR", "/data"), "registries.json"),
	}
}

// 全局配置单例
var (
	appConfig *Config
	once      sync.Once
)

// Init 初始化全局配置（只会执行一次）
func Init() {
	once.Do(func() {
		appConfig = LoadConfig()
	})
}

// Get 获取全局配置；若未初始化则自动初始化
func Get() *Config {
	if appConfig == nil {
		Init()
	}
	return appConfig
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
