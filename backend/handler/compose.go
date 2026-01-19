package handler

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"

	"whale-deck/backend/model"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ListComposes 获取 Compose 项目列表
func (h *Handler) ListComposes(c *gin.Context) {
	ctx := context.Background()

	composes, err := h.ComposeService.ListComposes(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to list compose projects")
		return
	}

	Success(c, composes)
}

// GetCompose 获取 Compose 项目详情
func (h *Handler) GetCompose(c *gin.Context) {
	projectName := c.Param("name")
	ctx := context.Background()

	project, containers, err := h.ComposeService.GetCompose(ctx, projectName)
	if err != nil {
		Error(c, http.StatusNotFound, "Compose project not found")
		return
	}

	Success(c, gin.H{
		"project":    project,
		"containers": containers,
	})
}

// GetComposeFile 获取 Compose 文件内容
func (h *Handler) GetComposeFile(c *gin.Context) {
	projectName := c.Param("name")

	foundFile, composeContent, err := h.ComposeService.GetComposeFile(projectName)
	if err != nil {
		Error(c, http.StatusNotFound, "Compose file not found for project")
		return
	}

	Success(c, gin.H{
		"file":    foundFile,
		"content": composeContent,
	})
}

// CreateCompose 创建 Compose 项目
func (h *Handler) CreateCompose(c *gin.Context) {
	var req model.CreateComposeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.ComposeService.CreateCompose(req); err != nil {
		if err.Error() == "project already exists" {
			Error(c, http.StatusConflict, "Project already exists")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to create project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project created and started successfully",
	})
}

// StartCompose 启动 Compose 项目
func (h *Handler) StartCompose(c *gin.Context) {
	projectName := c.Param("name")

	if err := h.ComposeService.StartCompose(projectName); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to start project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project started successfully",
	})
}

// StopCompose 停止 Compose 项目
func (h *Handler) StopCompose(c *gin.Context) {
	projectName := c.Param("name")
	ctx := context.Background()

	if err := h.ComposeService.StopCompose(ctx, projectName); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to stop project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project stopped successfully",
	})
}

// DeleteCompose 删除 Compose 项目
func (h *Handler) DeleteCompose(c *gin.Context) {
	projectName := c.Param("name")
	ctx := context.Background()

	if err := h.ComposeService.DeleteCompose(ctx, projectName); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to delete project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project deleted successfully",
	})
}

// UpdateCompose 更新 Compose 项目（修改 compose 文件并重新部署）
func (h *Handler) UpdateCompose(c *gin.Context) {
	projectName := c.Param("name")

	var req model.UpdateComposeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.ComposeService.UpdateCompose(projectName, req); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to update project: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Compose project updated successfully",
	})
}

// ScaleCompose 扩展 Compose 服务副本数
func (h *Handler) ScaleCompose(c *gin.Context) {
	projectName := c.Param("name")

	var req model.ScaleComposeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.ComposeService.ScaleCompose(projectName, req); err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to scale service: "+err.Error())
		return
	}

	Success(c, gin.H{
		"message": "Service scaled successfully",
	})
}

// GetComposeLogs 获取 Compose 项目日志
func (h *Handler) GetComposeLogs(c *gin.Context) {
	projectName := c.Param("name")
	tail := c.DefaultQuery("tail", "100")
	ctx := context.Background()

	logs, err := h.ComposeService.GetComposeLogs(ctx, projectName, tail)
	if err != nil {
		if err.Error() == "project not found" {
			Error(c, http.StatusNotFound, "Project not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to get project logs: "+err.Error())
		return
	}

	Success(c, gin.H{
		"logs": logs,
	})
}

// StreamComposeLogs streams aggregator logs from all containers in a compose project
func (h *Handler) StreamComposeLogs(c *gin.Context) {
	projectName := c.Param("name")

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ctx := c.Request.Context()
	// Create a new context for log streaming that we can cancel
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Get project containers
	// Note: We use GetCompose which returns ComposeInfo and Containers
	_, containers, err := h.ComposeService.GetCompose(streamCtx, projectName)
	if err != nil {
		_ = conn.WriteJSON(gin.H{"type": "error", "message": "Failed to get project info: " + err.Error()})
		return
	}

	if len(containers) == 0 {
		_ = conn.WriteJSON(gin.H{"type": "error", "message": "No containers found for project"})
		return
	}

	msgChan := make(chan gin.H)
	var wg sync.WaitGroup

	// Launch a goroutine for each container
	for _, cont := range containers {
		wg.Add(1)
		go func(containerID string, labels map[string]string) {
			defer wg.Done()
			serviceName := labels["com.docker.compose.service"]
			if serviceName == "" {
				serviceName = containerID[:12]
			}

			// Get logs stream (tail 20 lines history)
			reader, err := h.ContainerService.GetContainerLogs(streamCtx, containerID, "20", true)
			if err != nil {
				return
			}
			defer reader.Close()

			header := make([]byte, 8)
			buf := make([]byte, 32*1024)

			for {
				select {
				case <-streamCtx.Done():
					return
				default:
					if _, err := io.ReadFull(reader, header); err != nil {
						return
					}
					// Parse content length
					cl := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])
					if cl > len(buf) {
						buf = make([]byte, cl)
					}
					if _, err := io.ReadFull(reader, buf[:cl]); err != nil {
						return
					}

					// Process log line logic reused from container service helper if possible, 
					// but since it's simple enough we can duplicate small part or helper matches.
					// Actually the Service helper ProcessLogLine is perfect.
					logLine, err := h.ContainerService.ProcessLogLine(header, buf[:cl])
					if err == nil && logLine != "" {
						select {
						case msgChan <- gin.H{
							"type": "append",
							"data": gin.H{
								"service": serviceName,
								"log":     logLine,
							},
						}:
						case <-streamCtx.Done():
							return
						}
					}
				}
			}
		}(cont.ID, cont.Labels)
	}

	// Close msgChan when all workers are done
	go func() {
		wg.Wait()
		close(msgChan)
	}()

	// Heartbeat
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	go func() {
		for {
			select {
			case <-ticker.C:
				if err := conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second)); err != nil {
					cancel()
					return
				}
			case <-streamCtx.Done():
				return
			}
		}
	}()

	// Main loop: send messages to WS
	for msg := range msgChan {
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := conn.WriteJSON(msg); err != nil {
			break
		}
	}
	
	_ = conn.WriteJSON(gin.H{"type": "end"})
}
