package handler

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"whale-deck/backend/model"

	"github.com/docker/docker/api/types/container"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ListContainers 获取容器列表
func (h *Handler) ListContainers(c *gin.Context) {
	ctx := context.Background()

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
	ctx := context.Background()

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

	ctx := context.Background()

	resp, err := h.ContainerService.CreateContainer(ctx, req)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to create container: "+err.Error())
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

	ctx := context.Background()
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
	ctx := context.Background()

	if err := h.ContainerService.StartContainer(ctx, containerID); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to start container")
		return
	}

	Success(c, gin.H{"message": "Container started successfully"})
}

// StopContainer 停止容器
func (h *Handler) StopContainer(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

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
	ctx := context.Background()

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
	ctx := context.Background()

	force := c.Query("force") == "true"

	if err := h.ContainerService.DeleteContainer(ctx, containerID, force); err != nil {
		Error(c, http.StatusInternalServerError, "Failed to delete container")
		return
	}

	Success(c, gin.H{"message": "Container deleted successfully"})
}

// GetContainerLogs 获取容器日志
func (h *Handler) GetContainerLogs(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	// 检查容器是否存在
	_, err := h.ContainerService.GetContainer(ctx, containerID)
	if err != nil {
		Error(c, http.StatusNotFound, "Container not found")
		return
	}

	// 获取查询参数
	tail := c.DefaultQuery("tail", "100")
	follow := c.Query("follow") == "true"

	logs, err := h.ContainerService.GetContainerLogs(ctx, containerID, tail, follow)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get container logs")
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
				if logLine, err := h.ContainerService.ProcessLogLine(header, buffer[:contentLength]); err == nil && logLine != "" {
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
			if logLine, err := h.ContainerService.ProcessLogLine(header, buffer[:contentLength]); err == nil && logLine != "" {
				logLines = append(logLines, logLine)
			}
		}

		Success(c, gin.H{
			"logs": logLines,
		})
	}
}

// GetContainerStats 获取容器统计信息
func (h *Handler) GetContainerStats(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

	containerStats, err := h.ContainerService.GetContainerStats(ctx, containerID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get container stats")
		return
	}

	// 计算 CPU 使用率
	cpuPercent := h.ContainerService.CalculateCPUPercent(&containerStats)

	// 计算内存使用率
	memoryPercent := h.ContainerService.CalculateMemoryPercent(&containerStats)

	data := model.ContainerStatsData{
		ContainerID: containerID,
		Timestamp:   containerStats.Read,
		CPU:         cpuPercent,
		Memory:      memoryPercent,
		Network:     0.0, // TODO: 计算网络使用率
	}

	Success(c, data)
}

// HandleTerminal 处理容器终端连接
func (h *Handler) HandleTerminal(c *gin.Context) {
	containerID := c.Param("id")
	ctx := context.Background()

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
