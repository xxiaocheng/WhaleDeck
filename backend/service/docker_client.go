package service

import (
	"context"
	"sync"

	"github.com/docker/docker/api/types/system"
	"github.com/docker/docker/client"
)

var (
	dockerClient *DockerClient
	once         sync.Once
)

// DockerClient Docker 客户端包装器
type DockerClient struct {
	*client.Client
}

// NewDockerClient 创建新的 Docker 客户端实例（单例模式）
func NewDockerClient() (*DockerClient, error) {
	var err error
	once.Do(func() {
		cli, e := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if e != nil {
			err = e
			return
		}
		dockerClient = &DockerClient{Client: cli}
	})
	return dockerClient, err
}

// Ping 检查 Docker 守护进程连接
func (c *DockerClient) Ping() error {
	_, err := c.Client.Ping(context.Background())
	return err
}

// GetSystemInfo 获取 Docker 系统信息
func (c *DockerClient) GetSystemInfo() (system.Info, error) {
	return c.Client.Info(context.Background())
}

// Close 关闭 Docker 客户端连接
func (c *DockerClient) Close() error {
	if c.Client != nil {
		return c.Client.Close()
	}
	return nil
}
