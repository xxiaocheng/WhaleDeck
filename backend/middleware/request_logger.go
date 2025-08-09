package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"whale-deck/backend/utils"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 预取字段
		rid, _ := c.Get(CtxKeyRequestID)
		scheme := "http"
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			scheme = "https"
		}

		// 读取入站字节数（可能为 -1）
		bytesIn := c.Request.ContentLength
		if bytesIn < 0 {
			bytesIn = 0
		}

		// 执行业务
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		bytesOut := c.Writer.Size()
		if bytesOut < 0 {
			bytesOut = 0
		}

		entry := utils.Logger.WithFields(logrus.Fields{
			"request_id": rid,
			"ts":         start.UTC().Format(time.RFC3339Nano),

			// 请求维度
			"method": c.Request.Method,
			"path":   c.FullPath(), // 若路由未命中，可能为空
			"raw":    c.Request.URL.Path,
			"query":  c.Request.URL.RawQuery,
			"host":   c.Request.Host,
			"scheme": scheme,
			"proto":  c.Request.Proto,

			// 客户端维度
			"client_ip":   c.ClientIP(),
			"remote_addr": c.Request.RemoteAddr,
			"ua":          c.GetHeader("User-Agent"),
			"referer":     c.GetHeader("Referer"),

			// 结果维度
			"status":     status,
			"latency_ms": float64(latency) / 1e6,
			"bytes_in":   bytesIn,
			"bytes_out":  bytesOut,
		})

		// Gin 收集到的错误（c.Error）统一打到 error
		if len(c.Errors) > 0 {
			entry = entry.WithField("errors", c.Errors.String())
			entry.Error("request completed with errors")
			return
		}

		// 状态级别分级
		switch {
		case status >= 500:
			entry.Error("request completed")
		case status >= 400:
			entry.Warn("request completed")
		default:
			entry.Info("request completed")
		}
	}
}
