package config

import (
	"os"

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
}

// LoadConfig 加载配置
func LoadConfig() *Config {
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
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
