package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"runtime"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type SystemStats struct {
	Timestamp time.Time `json:"timestamp"`
	CPU       float64   `json:"cpu"`
	Memory    float64   `json:"memory"`
	Network   float64   `json:"network"`
}

type ContainerStatsData struct {
	ContainerID string    `json:"containerId"`
	Timestamp   time.Time `json:"timestamp"`
	CPU         float64   `json:"cpu"`
	Memory      float64   `json:"memory"`
	Network     float64   `json:"network"`
}

func (h *Handler) HandleWebSocket(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	// 心跳检测
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("WebSocket ping failed: %v", err)
				return
			}
		}
	}
}

func (h *Handler) HandleStatsWebSocket(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Stats WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			stats := h.getSystemStats()
			data, err := json.Marshal(stats)
			if err != nil {
				log.Printf("Failed to marshal stats: %v", err)
				continue
			}

			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				log.Printf("WebSocket write failed: %v", err)
				return
			}
		}
	}
}

func (h *Handler) getSystemStats() SystemStats {
	// 获取系统统计信息
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 简化的 CPU 使用率计算（实际项目中应该使用更精确的方法）
	cpuUsage := 0.0 // TODO: 实现真实的 CPU 使用率获取

	// 内存使用率计算
	memoryUsage := float64(m.Alloc) / float64(m.Sys) * 100

	return SystemStats{
		Timestamp: time.Now(),
		CPU:       cpuUsage,
		Memory:    memoryUsage,
		Network:   0.0, // TODO: 实现网络使用率获取
	}
}

func (h *Handler) GetContainerStats(c *gin.Context) {
	containerID := c.Param("id")

	ctx := context.Background()
	stats, err := h.dockerClient.ContainerStats(ctx, containerID, false)
	if err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to get container stats")
		return
	}
	defer stats.Body.Close()

	var containerStats container.StatsResponse
	if err := json.NewDecoder(stats.Body).Decode(&containerStats); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to decode container stats")
		return
	}

	// 计算 CPU 使用率
	cpuPercent := calculateCPUPercent(&containerStats)

	// 计算内存使用率
	memoryPercent := calculateMemoryPercent(&containerStats)

	data := ContainerStatsData{
		ContainerID: containerID,
		Timestamp:   time.Now(),
		CPU:         cpuPercent,
		Memory:      memoryPercent,
		Network:     0.0, // TODO: 计算网络使用率
	}

	h.Success(c, data)
}

func calculateCPUPercent(stats *container.StatsResponse) float64 {
	// 简化的 CPU 使用率计算
	if stats.PreCPUStats.CPUUsage.TotalUsage == 0 {
		return 0.0
	}

	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)

	if systemDelta > 0.0 && cpuDelta > 0.0 {
		return (cpuDelta / systemDelta) * float64(len(stats.CPUStats.CPUUsage.PercpuUsage)) * 100.0
	}
	return 0.0
}

func calculateMemoryPercent(stats *container.StatsResponse) float64 {
	if stats.MemoryStats.Limit == 0 {
		return 0.0
	}
	return float64(stats.MemoryStats.Usage) / float64(stats.MemoryStats.Limit) * 100.0
}
