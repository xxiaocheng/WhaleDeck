package handler

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"time"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/container"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ListContainers 获取容器列表
func (h *Handler) ListContainers(c *gin.Context) {
	ctx := c.Request.Context()

	containers, err := h.ContainerService.ListContainers(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list containers")
		return
	}

	Success(c, containers)
}

// GetContainer 获取容器详情
func (h *Handler) GetContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := c.Request.Context()

	containerJSON, err := h.ContainerService.GetContainer(ctx, containerID)
	if err != nil {
		Error(c, http.StatusNotFound, "Container not found")
		return
	}

	Success(c, containerJSON)
}

// CreateContainer 创建容器
func (h *Handler) CreateContainer(c *gin.Context) {
	var req model.CreateContainerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()

	resp, err := h.ContainerService.CreateContainer(ctx, req)
	if err != nil {
		WriteDockerError(c, err)
		return
	}

	Success(c, gin.H{
		"id":       resp.ID,
		"warnings": resp.Warnings,
	})
}

// UpdateContainer 更新容器
func (h *Handler) UpdateContainer(c *gin.Context) {
	containerID := c.Param("id")

	var updateConfig container.UpdateConfig
	if err := c.ShouldBindJSON(&updateConfig); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()
	_, err := h.ContainerService.UpdateContainer(ctx, containerID, updateConfig)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to update container")
		return
	}

	Success(c, gin.H{"message": "Container updated successfully"})
}

// StartContainer 启动容器
func (h *Handler) StartContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := c.Request.Context()

	if err := h.ContainerService.StartContainer(ctx, containerID); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to start container")
		return
	}

	Success(c, gin.H{"message": "Container started successfully"})
}

// StopContainer 停止容器
func (h *Handler) StopContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := c.Request.Context()

	timeout := 10 // 秒
	if timeoutStr := c.Query("timeout"); timeoutStr != "" {
		if t, err := strconv.Atoi(timeoutStr); err == nil {
			timeout = t
		}
	}

	if err := h.ContainerService.StopContainer(ctx, containerID, timeout); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to stop container")
		return
	}

	Success(c, gin.H{"message": "Container stopped successfully"})
}

// RestartContainer 重启容器
func (h *Handler) RestartContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := c.Request.Context()

	timeout := 10 // 秒
	if timeoutStr := c.Query("timeout"); timeoutStr != "" {
		if t, err := strconv.Atoi(timeoutStr); err == nil {
			timeout = t
		}
	}

	if err := h.ContainerService.RestartContainer(ctx, containerID, timeout); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to restart container")
		return
	}

	Success(c, gin.H{"message": "Container restarted successfully"})
}

// DeleteContainer 删除容器
func (h *Handler) DeleteContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := c.Request.Context()

	force := c.Query("force") == "true"

	if err := h.ContainerService.DeleteContainer(ctx, containerID, force); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to delete container")
		return
	}

	Success(c, gin.H{"message": "Container deleted successfully"})
}

// GET /containers/:id/logs?tail=100
func (h *Handler) GetContainerLogsTail(c *gin.Context) {
	id := c.Param("id")
	ctx := c.Request.Context()
	tail := c.DefaultQuery("tail", "100")

	// 容器存在性检查
	if _, err := h.ContainerService.GetContainer(ctx, id); err != nil {
		Error(c, http.StatusNotFound, "Container not found")
		return
	}

	r, err := h.ContainerService.GetContainerLogs(ctx, id, tail, false)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get container logs")
		return
	}
	defer r.Close()

	var lines []string
	header := make([]byte, 8)
	buf := make([]byte, 32*1024)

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
		if line, err := h.ContainerService.ProcessLogLine(header, buf[:cl]); err == nil && line != "" {
			lines = append(lines, line)
		}
	}

	Success(c, gin.H{"logs": lines})
}

// GET /containers/:id/logs/stream   (只推最新，等价 follow=true, tail=0)
func (h *Handler) StreamContainerLogs(c *gin.Context) {
	id := c.Param("id")
	ctx := c.Request.Context()

	if _, err := h.ContainerService.GetContainer(ctx, id); err != nil {
		Error(c, http.StatusNotFound, "Container not found")
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// 心跳，避免闲置断链
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			_ = conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second))
		}
	}()

	// 打开 follow= true, tail=0 的日志流
	r, err := h.ContainerService.GetContainerLogs(ctx, id, "0", true)
	if err != nil {
		_ = conn.WriteJSON(gin.H{"type": "error", "message": "Failed to follow logs"})
		return
	}
	defer r.Close()

	header := make([]byte, 8)
	buf := make([]byte, 32*1024)

	writeLine := func(line string) error {
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return conn.WriteJSON(gin.H{"type": "append", "line": line})
	}

	// 可选：读协程，监听客户端关闭
	errCh := make(chan error, 1)
	go func() {
		for {
			if _, _, e := conn.ReadMessage(); e != nil {
				errCh <- e
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			_ = conn.WriteJSON(gin.H{"type": "end"})
			return
		case <-errCh:
			return
		default:
		}

		if _, err := io.ReadFull(r, header); err != nil {
			if err != io.EOF {
				_ = conn.WriteJSON(gin.H{"type": "error", "message": "read header failed"})
			}
			_ = conn.WriteJSON(gin.H{"type": "end"})
			return
		}
		cl := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])
		if cl > len(buf) {
			buf = make([]byte, cl)
		}
		if _, err := io.ReadFull(r, buf[:cl]); err != nil {
			if err != io.EOF {
				_ = conn.WriteJSON(gin.H{"type": "error", "message": "read content failed"})
			}
			_ = conn.WriteJSON(gin.H{"type": "end"})
			return
		}
		if line, err := h.ContainerService.ProcessLogLine(header, buf[:cl]); err == nil && line != "" {
			if err := writeLine(line); err != nil {
				return
			}
		}
	}
}

// GetContainerStats 获取容器统计信息
func (h *Handler) GetContainerStats(c *gin.Context) {
	containerID := c.Param("id")
	ctx := c.Request.Context()

	containerStats, err := h.ContainerService.GetContainerStats(ctx, containerID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get container stats")
		return
	}

	// 计算 CPU 使用率
	cpuPercent := h.ContainerService.CalculateCPUPercent(&containerStats)

	// 计算内存使用率
	memoryUsedBytes := h.ContainerService.CalculateMemoryUsedBytes(&containerStats)

	data := model.ContainerStatsData{
		ContainerID: containerID,
		Timestamp:   containerStats.Read,
		CPU:         cpuPercent,
		Memory:      memoryUsedBytes,
		Network:     0.0, // TODO: 计算网络使用率
	}

	Success(c, data)
}

// HandleTerminal 处理容器终端连接
func (h *Handler) HandleTerminal(c *gin.Context) {
	containerID := c.Param("id")
	ctx := c.Request.Context()

	// 检查容器是否存在且运行中
	containerJSON, err := h.ContainerService.GetContainer(ctx, containerID)
	if err != nil {
		Error(c, http.StatusNotFound, "Container not found")
		return
	}

	if !containerJSON.State.Running {
		Error(c, http.StatusBadRequest, "Container is not running")
		return
	}

	// 升级到 WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to upgrade to WebSocket")
		return
	}
	defer conn.Close()

	// 尝试不同的shell命令
	shells := []string{"/bin/bash", "/bin/sh", "sh", "bash"}
	execID, err := h.ContainerService.CreateExec(ctx, containerID, shells)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("No valid shell found in container"))
		return
	}

	// 连接到 exec 实例
	hijackedResp, err := h.ContainerService.AttachExec(ctx, execID.ID)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("Failed to attach to exec instance"))
		return
	}
	defer hijackedResp.Close()

	// 启动 exec
	if err := h.ContainerService.StartExec(ctx, execID.ID); err != nil {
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
						conn.WriteJSON(model.TerminalMessage{
							Type: "error",
							Data: "Failed to read from container: " + err.Error(),
						})
					}
					return
				}
				if n > 0 {
					err = conn.WriteJSON(model.TerminalMessage{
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
			var msg model.TerminalMessage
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
					h.ContainerService.ResizeExec(ctx, execID.ID, uint(msg.Rows), uint(msg.Cols))
				}
			}
		}
	}
}
