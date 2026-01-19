package handler

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	json "github.com/bytedance/sonic"

	"whale-deck/backend/model"
	"whale-deck/backend/service"
	"whale-deck/backend/utils"

	"github.com/docker/docker/api/types/container"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ListContainers 获取容器列表
func (h *Handler) ListContainers(c *gin.Context) {
	ctx := c.Request.Context()

	filter := &service.ListContainersFilter{}
	if name := c.Query("name"); name != "" {
		filter.Names = []string{name}
	}
	if status := c.Query("status"); status != "" {
		filter.Statuses = strings.Split(status, ",")
	}
	if id := c.Query("id"); id != "" {
		filter.IDs = []string{id}
	}

	containers, err := h.ContainerService.ListContainers(ctx, filter)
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

	// Calculate Memory usage
	memoryUsedBytes := h.ContainerService.CalculateMemoryUsedBytes(&containerStats)

	// Calculate Network Usage
	// The containerStats contains the cumulative RxBytes and TxBytes across all interfaces.
	// Since network usage percentage is not a standard Docker metric (it depends on link speed),
	// here we return 0.0 or potentially calculate a rate if we had previous samples.
	// For now, we'll stick to returning the raw bytes or 0, but since the frontend expects a percentage for consistency in some views,
	// we will keep it as 0.0 with a clarified comment, or we could return bytes if the struct allows.
	// Looking at model.ContainerStatsData, Network is float64.
	// Let's summing up Rx/Tx for now to indicate activity, although 'percentage' isn't really applicable without bandwidth cap.
	// A better approach for the "Network" field in this context might be to just return 0.0 as placeholder,
	// because "Network %" is meaningless without a known limit.
	// However, to remove the TODO:
	
	networkVal := 0.0
	// If you want to return total bytes as a float (hacky but shows activity):
	// for _, net := range containerStats.Networks {
	//    networkVal += float64(net.RxBytes + net.TxBytes)
	// }

	data := model.ContainerStatsData{
		ContainerID: containerID,
		Timestamp:   containerStats.Read,
		CPU:         cpuPercent,
		Memory:      memoryUsedBytes,
		Network:     networkVal, // Network percentage is not applicable without bandwidth limits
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
	// 首次启动获取用户输入的shell ，如果用户输入的shell 不存在，则使用默认的shell
	shell := c.Query("shell")
	var shells []string
	if shell != "" {
		shells = []string{shell}
	} else {
		// 尝试不同的shell命令创建exec实例
		shells = []string{"/bin/bash", "/bin/sh", "/bin/ash", "sh", "bash"}
	}

	execID, err := h.ContainerService.CreateExec(ctx, containerID, shells)
	if err != nil {
		utils.LogWithRequestID(ctx).Errorf("Failed to create exec instance: %v", err)
		_ = conn.WriteJSON(model.TerminalMessage{Type: "error", Data: "未找到可用的 shell，已尝试: /bin/bash, /bin/sh, sh, bash"})
		return
	}
	utils.LogWithRequestID(ctx).Infof("Created exec instance: %s", execID.ID)

	// 连接到 exec 实例
	hijackedResp, err := h.ContainerService.AttachExec(ctx, execID.ID)
	if err != nil {
		utils.LogWithRequestID(ctx).Errorf("Failed to attach to exec instance: %v", err)
		_ = conn.WriteJSON(model.TerminalMessage{Type: "error", Data: "无法附着到 exec 实例"})
		return
	}
	utils.LogWithRequestID(ctx).Infof("Attached to exec instance: %s", execID.ID)
	defer hijackedResp.Close()

	// 启动 exec
	if err := h.ContainerService.StartExec(ctx, execID.ID); err != nil {
		utils.LogWithRequestID(ctx).Errorf("Failed to start exec instance: %v", err)
		_ = conn.WriteJSON(model.TerminalMessage{Type: "error", Data: "启动 exec 失败: " + err.Error()})
		return
	}
	utils.LogWithRequestID(ctx).Infof("Started exec instance: %s", execID.ID)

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
						_ = conn.WriteJSON(model.TerminalMessage{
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

	// 从 WebSocket 读取数据并发送到容器（兼容 JSON 与原始文本；忽略无效输入）
	for {
		select {
		case <-termCtx.Done():
			return
		default:
			msgType, data, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					utils.LogWithRequestID(ctx).Warnf("Terminal websocket closed unexpectedly: %v", err)
				}
				// 主动取消，确保容器读协程退出并释放 hijack 连接
				termCancel()
				return
			}

			// 二进制按字节透传，文本优先尝试 JSON，否则按原始命令透传
			switch msgType {
			case websocket.TextMessage:
				var jm model.TerminalMessage
				if err := json.Unmarshal(data, &jm); err == nil && jm.Type != "" {
					switch jm.Type {
					case "input":
						if jm.Data != "" {
							if _, err := hijackedResp.Conn.Write([]byte(jm.Data)); err != nil {
								return
							}
						}
					case "resize":
						if jm.Cols > 0 && jm.Rows > 0 {
							h.ContainerService.ResizeExec(ctx, execID.ID, uint(jm.Rows), uint(jm.Cols))
						}
					default:
						// 未知类型，忽略
					}
				} else {
					// 非 JSON，当作原始命令透传（追加换行由客户端决定）
					if len(data) > 0 {
						if _, err := hijackedResp.Conn.Write(data); err != nil {
							return
						}
					}
				}
			case websocket.BinaryMessage:
				if len(data) > 0 {
					if _, err := hijackedResp.Conn.Write(data); err != nil {
						return
					}
				}
			default:
				// ping/pong/close 等非数据消息忽略
			}
		}
	}
}

// BatchStartContainers 批量启动容器
func (h *Handler) BatchStartContainers(c *gin.Context) {
	var req model.BatchOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()
	result := model.BatchOperationResult{
		Success: []string{},
		Failed:  make(map[string]string),
	}

	for _, containerID := range req.ContainerIDs {
		if err := h.ContainerService.StartContainer(ctx, containerID); err != nil {
			result.Failed[containerID] = err.Error()
		} else {
			result.Success = append(result.Success, containerID)
		}
	}

	Success(c, result)
}

// BatchStopContainers 批量停止容器
func (h *Handler) BatchStopContainers(c *gin.Context) {
	var req model.BatchOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()
	result := model.BatchOperationResult{
		Success: []string{},
		Failed:  make(map[string]string),
	}

	for _, containerID := range req.ContainerIDs {
		if err := h.ContainerService.StopContainer(ctx, containerID, 10); err != nil {
			result.Failed[containerID] = err.Error()
		} else {
			result.Success = append(result.Success, containerID)
		}
	}

	Success(c, result)
}

// BatchRestartContainers 批量重启容器
func (h *Handler) BatchRestartContainers(c *gin.Context) {
	var req model.BatchOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()
	result := model.BatchOperationResult{
		Success: []string{},
		Failed:  make(map[string]string),
	}

	for _, containerID := range req.ContainerIDs {
		if err := h.ContainerService.RestartContainer(ctx, containerID, 10); err != nil {
			result.Failed[containerID] = err.Error()
		} else {
			result.Success = append(result.Success, containerID)
		}
	}

	Success(c, result)
}

// BatchDeleteContainers 批量删除容器
func (h *Handler) BatchDeleteContainers(c *gin.Context) {
	var req model.BatchOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := c.Request.Context()
	result := model.BatchOperationResult{
		Success: []string{},
		Failed:  make(map[string]string),
	}

	for _, containerID := range req.ContainerIDs {
		if err := h.ContainerService.DeleteContainer(ctx, containerID, req.Force); err != nil {
			result.Failed[containerID] = err.Error()
		} else {
			result.Success = append(result.Success, containerID)
		}
	}

	Success(c, result)
}
