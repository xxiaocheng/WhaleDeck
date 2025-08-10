package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"whale-deck/backend/utils"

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
		utils.Logger.Errorf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	// 心跳检测
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	ctx := c.Request.Context()

	for range ticker.C {
		if err := ctx.Err(); err != nil {
			return
		}
		if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
			utils.Logger.Errorf("WebSocket ping failed: %v", err)
			return
		}
	}

}

// HandleStatsWebSocket 处理统计信息 WebSocket 连接
func (h *Handler) HandleStatsWebSocket(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		utils.Logger.Errorf("Stats WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	ctx := c.Request.Context()

	for range ticker.C { // 等价于：for { <-ticker.C ... }，不会触发 S1000
		if err := ctx.Err(); err != nil { // 请求结束/断开，退出
			return
		}

		stats, err := h.OverviewService.GetSystemStats(ctx)
		if err != nil {
			utils.Logger.Errorf("Failed to get system stats: %v", err)
			continue
		}

		data, err := json.Marshal(stats) // 你项目里用哪个 json 实现都可以
		if err != nil {
			utils.Logger.Errorf("Failed to marshal stats: %v", err)
			continue
		}

		// 防止写阻塞：给 WS 写操作加个截止时间
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			utils.Logger.Errorf("WebSocket write failed: %v", err)
			return
		}
	}
}

func (h *Handler) GetSystemInfo(c *gin.Context) {
	ctx := c.Request.Context()

	info, err := h.OverviewService.GetSystemInfo(ctx)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to get system info")
		return
	}

	Success(c, info)
}
