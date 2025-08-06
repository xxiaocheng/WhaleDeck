package docker

import (
	"context"
	"sync"

	"github.com/docker/docker/api/types/system"
	"github.com/docker/docker/client"
)

var (
	dockerClient *Client
	once         sync.Once
)

type Client struct {
	*client.Client
}

func NewClient() (*Client, error) {
	var err error
	once.Do(func() {
		cli, e := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if e != nil {
			err = e
			return
		}
		dockerClient = &Client{Client: cli}
	})
	return dockerClient, err
}

func (c *Client) Ping() error {
	_, err := c.Client.Ping(context.Background())
	return err
}

func (c *Client) GetSystemInfo() (system.Info, error) {
	return c.Client.Info(context.Background())
}

func (c *Client) Close() error {
	if c.Client != nil {
		return c.Client.Close()
	}
	return nil
}
