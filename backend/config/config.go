package config

import (
	"os"
)

// Config 应用配置结构体
type Config struct {
	Port        string
	Environment string
	DockerHost  string
}

// LoadConfig 加载配置
func LoadConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("GIN_MODE", "debug"),
		DockerHost:  getEnv("DOCKER_HOST", "unix:///var/run/docker.sock"),
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
