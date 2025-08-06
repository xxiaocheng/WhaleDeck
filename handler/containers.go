package handler

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type PortMapping struct {
	HostIP        string `json:"hostIp"`
	HostPort      string `json:"hostPort"`
	ContainerPort string `json:"containerPort"`
	Protocol      string `json:"protocol"`
}

type ContainerInfo struct {
	ID      string             `json:"id"`
	Name    string             `json:"name"`
	Image   string             `json:"image"`
	Status  string             `json:"status"`
	State   string             `json:"state"`
	Created time.Time          `json:"created"`
	Ports   []PortMapping      `json:"ports"`
	Labels  map[string]string  `json:"labels"`
	Mounts  []types.MountPoint `json:"mounts"`
}

type CreateContainerRequest struct {
	Name          string            `json:"name"`
	Image         string            `json:"image"`
	Ports         map[string]string `json:"ports"`
	Environment   []string          `json:"environment"`
	Volumes       []string          `json:"volumes"`
	WorkingDir    string            `json:"workingDir"`
	Command       []string          `json:"command"`
	RestartPolicy string            `json:"restartPolicy"`
	Labels        map[string]string `json:"labels"`
}

func (h *Handler) ListContainers(c *gin.Context) {
	ctx := context.Background()

	containers, err := h.dockerClient.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to list containers")
		return
	}

	var result []ContainerInfo
	for _, container := range containers {
		name := ""
		if len(container.Names) > 0 {
			name = container.Names[0][1:] // 移除前缀 "/"
		}

		// 处理端口映射
		var portMappings []PortMapping
		for _, port := range container.Ports {
			mapping := PortMapping{
				HostIP:        port.IP,
				Protocol:      port.Type,
				ContainerPort: strconv.FormatUint(uint64(port.PrivatePort), 10),
			}
			if port.PublicPort > 0 {
				mapping.HostPort = strconv.FormatUint(uint64(port.PublicPort), 10)
			}
			portMappings = append(portMappings, mapping)
		}

		result = append(result, ContainerInfo{
			ID:      container.ID[:12],
			Name:    name,
			Image:   container.Image,
			Status:  container.Status,
			State:   container.State,
			Created: time.Unix(container.Created, 0),
			Ports:   portMappings,
			Labels:  container.Labels,
			Mounts:  container.Mounts,
		})
	}

	h.Success(c, result)
}

func (h *Handler) GetContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	containerJSON, err := h.dockerClient.ContainerInspect(ctx, containerID)
	if err != nil {
		h.Error(c, http.StatusNotFound, "Container not found")
		return
	}

	h.Success(c, containerJSON)
}

func (h *Handler) CreateContainer(c *gin.Context) {
	var req CreateContainerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	// 构建端口映射
	portBindings := nat.PortMap{}
	exposedPorts := nat.PortSet{}

	for hostPort, containerPort := range req.Ports {
		port, err := nat.NewPort("tcp", containerPort)
		if err != nil {
			h.Error(c, http.StatusBadRequest, "Invalid port format")
			return
		}
		exposedPorts[port] = struct{}{}
		portBindings[port] = []nat.PortBinding{
			{
				HostIP:   "0.0.0.0",
				HostPort: hostPort,
			},
		}
	}

	// 构建重启策略
	var restartPolicy container.RestartPolicy
	switch req.RestartPolicy {
	case "always":
		restartPolicy = container.RestartPolicy{Name: "always"}
	case "unless-stopped":
		restartPolicy = container.RestartPolicy{Name: "unless-stopped"}
	case "on-failure":
		restartPolicy = container.RestartPolicy{Name: "on-failure", MaximumRetryCount: 3}
	default:
		restartPolicy = container.RestartPolicy{Name: "no"}
	}

	// 创建容器配置
	config := &container.Config{
		Image:        req.Image,
		Env:          req.Environment,
		WorkingDir:   req.WorkingDir,
		Cmd:          req.Command,
		ExposedPorts: exposedPorts,
		Labels:       req.Labels,
	}

	hostConfig := &container.HostConfig{
		PortBindings:  portBindings,
		RestartPolicy: restartPolicy,
		Binds:         req.Volumes,
	}

	// 创建容器
	resp, err := h.dockerClient.ContainerCreate(ctx, config, hostConfig, nil, nil, req.Name)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to create container: "+err.Error())
		return
	}

	h.Success(c, gin.H{
		"id":       resp.ID,
		"warnings": resp.Warnings,
	})
}

func (h *Handler) UpdateContainer(c *gin.Context) {
	containerID := c.Param("id")

	var updateConfig container.UpdateConfig
	if err := c.ShouldBindJSON(&updateConfig); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()
	_, err := h.dockerClient.ContainerUpdate(ctx, containerID, updateConfig)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to update container")
		return
	}

	h.Success(c, gin.H{"message": "Container updated successfully"})
}

func (h *Handler) StartContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	if err := h.dockerClient.ContainerStart(ctx, containerID, container.StartOptions{}); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to start container")
		return
	}

	h.Success(c, gin.H{"message": "Container started successfully"})
}

func (h *Handler) StopContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	timeout := 10 // 秒
	if timeoutStr := c.Query("timeout"); timeoutStr != "" {
		if t, err := strconv.Atoi(timeoutStr); err == nil {
			timeout = t
		}
	}

	stopOptions := container.StopOptions{Timeout: &timeout}
	if err := h.dockerClient.ContainerStop(ctx, containerID, stopOptions); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to stop container")
		return
	}

	h.Success(c, gin.H{"message": "Container stopped successfully"})
}

func (h *Handler) RestartContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	timeout := 10 // 秒
	if timeoutStr := c.Query("timeout"); timeoutStr != "" {
		if t, err := strconv.Atoi(timeoutStr); err == nil {
			timeout = t
		}
	}

	if err := h.dockerClient.ContainerRestart(ctx, containerID, container.StopOptions{Timeout: &timeout}); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to restart container")
		return
	}

	h.Success(c, gin.H{"message": "Container restarted successfully"})
}

func (h *Handler) DeleteContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	force := c.Query("force") == "true"

	options := container.RemoveOptions{
		RemoveVolumes: true,
		Force:         force,
	}

	if err := h.dockerClient.ContainerRemove(ctx, containerID, options); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to delete container")
		return
	}

	h.Success(c, gin.H{"message": "Container deleted successfully"})
}

// 处理Docker日志流中的8字节头部
func processLogLine(header []byte, content []byte) (string, error) {
	if len(header) != 8 {
		return "", nil
	}

	// 第一个字节表示流类型：1 = stdout, 2 = stderr
	streamType := header[0]
	// 接下来4个字节是内容长度（大端序）
	contentLength := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])

	if contentLength > len(content) {
		return "", nil
	}

	prefix := ""
	if streamType == 2 {
		prefix = "[ERROR] "
	}

	return prefix + string(content[:contentLength]), nil
}

func (h *Handler) GetContainerLogs(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	// 检查容器是否存在
	_, err := h.dockerClient.ContainerInspect(ctx, containerID)
	if err != nil {
		h.Error(c, http.StatusNotFound, "Container not found")
		return
	}

	// 获取查询参数
	tail := c.DefaultQuery("tail", "100")
	follow := c.Query("follow") == "true"

	options := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       tail,
		Follow:     follow,
		Timestamps: true,
	}

	logs, err := h.dockerClient.ContainerLogs(ctx, containerID, options)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to get container logs")
		return
	}
	defer logs.Close()

	if follow {
		// 流式返回日志，使用 Server-Sent Events
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Access-Control-Allow-Origin", "*")
		c.Status(http.StatusOK)

		header := make([]byte, 8)
		buffer := make([]byte, 32*1024)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				// 读取头部
				_, err := io.ReadFull(logs, header)
				if err != nil {
					if err != io.EOF {
						c.SSEvent("error", gin.H{"message": "Failed to read log header"})
					}
					return
				}

				// 读取内容
				contentLength := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])
				if contentLength > len(buffer) {
					buffer = make([]byte, contentLength)
				}

				_, err = io.ReadFull(logs, buffer[:contentLength])
				if err != nil {
					if err != io.EOF {
						c.SSEvent("error", gin.H{"message": "Failed to read log content"})
					}
					return
				}

				// 处理并发送日志行
				if logLine, err := processLogLine(header, buffer[:contentLength]); err == nil && logLine != "" {
					c.SSEvent("message", logLine)
					c.Writer.Flush()
				}
			}
		}
	} else {
		// 一次性返回日志
		var logLines []string
		header := make([]byte, 8)
		buffer := make([]byte, 32*1024)

		for {
			// 读取头部
			_, err := io.ReadFull(logs, header)
			if err != nil {
				if err != io.EOF {
					break
				}
				break
			}

			// 读取内容
			contentLength := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])
			if contentLength > len(buffer) {
				buffer = make([]byte, contentLength)
			}

			_, err = io.ReadFull(logs, buffer[:contentLength])
			if err != nil {
				if err != io.EOF {
					break
				}
				break
			}

			// 处理日志行
			if logLine, err := processLogLine(header, buffer[:contentLength]); err == nil && logLine != "" {
				logLines = append(logLines, logLine)
			}
		}

		h.Success(c, gin.H{
			"logs": logLines,
		})
	}
}

type TerminalMessage struct {
	Type string `json:"type"`
	Data string `json:"data"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}

func (h *Handler) HandleTerminal(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	// 检查容器是否存在且运行中
	containerJSON, err := h.dockerClient.ContainerInspect(ctx, containerID)
	if err != nil {
		h.Error(c, http.StatusNotFound, "Container not found")
		return
	}

	if !containerJSON.State.Running {
		h.Error(c, http.StatusBadRequest, "Container is not running")
		return
	}

	// 升级到 WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to upgrade to WebSocket")
		return
	}
	defer conn.Close()

	// 尝试不同的shell命令
	shells := []string{"/bin/bash", "/bin/sh", "sh", "bash"}
	var execID types.IDResponse
	var shellFound bool

	for _, shell := range shells {
		// 创建 exec 实例
		execConfig := container.ExecOptions{
			AttachStdin:  true,
			AttachStdout: true,
			AttachStderr: true,
			Tty:          true,
			Cmd:          []string{shell},
		}

		execID, err = h.dockerClient.ContainerExecCreate(ctx, containerID, execConfig)
		if err == nil {
			shellFound = true
			break
		}
	}

	if !shellFound {
		conn.WriteMessage(websocket.TextMessage, []byte("No valid shell found in container"))
		return
	}

	// 连接到 exec 实例
	execStartConfig := container.ExecStartOptions{
		Tty: true,
	}

	hijackedResp, err := h.dockerClient.ContainerExecAttach(ctx, execID.ID, execStartConfig)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("Failed to attach to exec instance"))
		return
	}
	defer hijackedResp.Close()

	// 启动 exec
	if err := h.dockerClient.ContainerExecStart(ctx, execID.ID, execStartConfig); err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("Failed to start exec instance"))
		return
	}

	// 创建一个取消上下文，用于关闭所有goroutine
	termCtx, termCancel := context.WithCancel(ctx)
	defer termCancel()

	// 处理 WebSocket 和容器之间的双向数据流
	go func() {
		defer termCancel()
		// 从容器读取数据并发送到 WebSocket
		buffer := make([]byte, 1024)
		for {
			select {
			case <-termCtx.Done():
				return
			default:
				n, err := hijackedResp.Reader.Read(buffer)
				if err != nil {
					if err != io.EOF {
						conn.WriteJSON(TerminalMessage{
							Type: "error",
							Data: "Failed to read from container: " + err.Error(),
						})
					}
					return
				}
				if n > 0 {
					err = conn.WriteJSON(TerminalMessage{
						Type: "output",
						Data: string(buffer[:n]),
					})
					if err != nil {
						return
					}
				}
			}
		}
	}()

	// 从 WebSocket 读取数据并发送到容器
	for {
		select {
		case <-termCtx.Done():
			return
		default:
			var msg TerminalMessage
			err := conn.ReadJSON(&msg)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					// 记录意外的错误
					println("Terminal websocket error:", err.Error())
				}
				return
			}

			switch msg.Type {
			case "input":
				_, err = hijackedResp.Conn.Write([]byte(msg.Data))
				if err != nil {
					return
				}
			case "resize":
				// 调整终端大小
				if msg.Cols > 0 && msg.Rows > 0 {
					h.dockerClient.ContainerExecResize(ctx, execID.ID, container.ResizeOptions{
						Height: uint(msg.Rows),
						Width:  uint(msg.Cols),
					})
				}
			}
		}
	}
}
