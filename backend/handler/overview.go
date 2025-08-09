package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// GetOverviewSummary 获取总览摘要
func (h *Handler) GetOverviewSummary(c *gin.Context) {
	ctx := context.Background()

	summary, err := h.OverviewService.GetSummary(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get overview summary")
		return
	}

	Success(c, summary)
}

// HandleWebSocket 处理 WebSocket 连接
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

// HandleStatsWebSocket 处理统计信息 WebSocket 连接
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
			stats := h.OverviewService.GetSystemStats()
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
