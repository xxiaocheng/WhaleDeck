package service

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	dimage "github.com/docker/docker/api/types/image"

	"whale-deck/backend/model"
)

// 尝试创建 DockerClient 并 Ping；失败则跳过测试
func requireDocker(t *testing.T) *DockerClient {
	t.Helper()
	cli, err := NewDockerClient()
	if err != nil {
		t.Skipf("skip: cannot create docker client: %v", err)
	}
	if err := cli.Ping(); err != nil {
		t.Skipf("skip: docker daemon not reachable: %v", err)
	}
	return cli
}

// 确保镜像存在；若不存在则尝试拉取
func ensureImage(t *testing.T, cli *DockerClient, image string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	imgs, err := cli.ImageList(ctx, dimage.ListOptions{})
	if err == nil {
		for _, im := range imgs {
			for _, tag := range im.RepoTags {
				if tag == image || (image == "alpine" && tag == "alpine:latest") {
					return
				}
			}
		}
	}

	rc, err := cli.ImagePull(ctx, image, dimage.PullOptions{})
	if err != nil {
		t.Fatalf("failed to pull image %s: %v", image, err)
	}
	io.Copy(io.Discard, rc)
	rc.Close()
}

func TestDockerClientPing(t *testing.T) {
	cli := requireDocker(t)
	defer cli.Close()
	if err := cli.Ping(); err != nil {
		t.Fatalf("ping failed: %v", err)
	}
}

func TestContainerLifecycle_WithAlpine(t *testing.T) {
	cli := requireDocker(t)
	defer cli.Close()

	ensureImage(t, cli, "alpine:latest")

	cs := NewContainerService(cli)

	// 创建并立即启动一个短生命周期容器
	name := "wd-it-sleep"
	req := model.CreateContainerRequest{
		Name:    name,
		Image:   "alpine:latest",
		Command: "sh -c 'sleep 5'",
		RunNow:  true,
		Labels:  map[string]string{"wd-e2e": "true"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := cs.CreateContainer(ctx, req)
	if err != nil {
		t.Fatalf("create container failed: %v", err)
	}

	// Inspect 存在
	if _, err := cs.GetContainer(ctx, resp.ID); err != nil {
		t.Fatalf("inspect failed: %v", err)
	}

	// 尝试停止（可能已退出，忽略停止错误）
	_ = cs.StopContainer(ctx, resp.ID, 1)

	// 删除
	if err := cs.DeleteContainer(ctx, resp.ID, true); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
}

func TestListAndGetContainers(t *testing.T) {
	cli := requireDocker(t)
	defer cli.Close()

	ensureImage(t, cli, "alpine:latest")

	cs := NewContainerService(cli)
	name := "wd-it-list"
	req := model.CreateContainerRequest{
		Name:    name,
		Image:   "alpine:latest",
		Command: "sh -c 'sleep 10'",
		RunNow:  true,
		Labels:  map[string]string{"wd-e2e": "true"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := cs.CreateContainer(ctx, req)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	defer cs.DeleteContainer(context.Background(), resp.ID, true)

	items, err := cs.ListContainers(ctx)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	found := false
	for _, it := range items {
		if it.ID == resp.ID[:12] || it.Name == name {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("new container not found in list")
	}

	if _, err := cs.GetContainer(ctx, resp.ID); err != nil {
		t.Fatalf("inspect failed: %v", err)
	}
}

func TestContainerLogsAndProcess(t *testing.T) {
	cli := requireDocker(t)
	defer cli.Close()

	ensureImage(t, cli, "alpine:latest")

	cs := NewContainerService(cli)
	name := "wd-it-logs"
	// 不开启 TTY，便于返回带 8 字节头的多路复用日志
	req := model.CreateContainerRequest{
		Name:    name,
		Image:   "alpine:latest",
		Command: "sh -c 'echo hello-world; sleep 1'",
		RunNow:  true,
		Labels:  map[string]string{"wd-e2e": "true"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := cs.CreateContainer(ctx, req)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	defer cs.DeleteContainer(context.Background(), resp.ID, true)

	// 给容器一点时间输出日志
	time.Sleep(500 * time.Millisecond)

	r, err := cs.GetContainerLogs(ctx, resp.ID, "100", false)
	if err != nil {
		t.Fatalf("get logs failed: %v", err)
	}
	defer r.Close()

	header := make([]byte, 8)
	buf := make([]byte, 32*1024)
	sawHello := false
	for {
		if _, err := io.ReadFull(r, header); err != nil {
			if err == io.EOF {
				break
			}
			break
		}
		cl := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])
		if cl > len(buf) {
			buf = make([]byte, cl)
		}
		if _, err := io.ReadFull(r, buf[:cl]); err != nil {
			if err == io.EOF {
				break
			}
			break
		}
		if line, err := cs.ProcessLogLine(header, buf[:cl]); err == nil && line != "" {
			if strings.Contains(line, "hello-world") {
				sawHello = true
				break
			}
		}
	}
	if !sawHello {
		t.Fatalf("did not see expected log line")
	}
}

func TestContainerStatsAndRestart(t *testing.T) {
	cli := requireDocker(t)
	defer cli.Close()

	ensureImage(t, cli, "alpine:latest")

	cs := NewContainerService(cli)
	name := "wd-it-stats"
	req := model.CreateContainerRequest{
		Name:    name,
		Image:   "alpine:latest",
		Command: "sh -c 'while true; do sleep 1; done'",
		RunNow:  true,
		Labels:  map[string]string{"wd-e2e": "true"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	resp, err := cs.CreateContainer(ctx, req)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	defer cs.DeleteContainer(context.Background(), resp.ID, true)

	// 读一次统计
	stats, err := cs.GetContainerStats(ctx, resp.ID)
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
	// 合理断言：时间戳存在
	if stats.Read.IsZero() {
		t.Fatalf("stats read timestamp is zero")
	}

	// 重启
	if err := cs.RestartContainer(ctx, resp.ID, 1); err != nil {
		t.Fatalf("restart failed: %v", err)
	}
}
