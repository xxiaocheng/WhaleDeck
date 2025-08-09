package utils

import (
	"context"
	"io"
	"os"
	"time"
	"whale-deck/backend/config"

	"github.com/sirupsen/logrus"
)

var Logger *logrus.Logger

// logPath 为空则仅输出到 stdout。想要日志滚动，见下方注释。
func InitLogger(logConfig config.LogConfig) error {
	Logger = logrus.New()
	level, err := logrus.ParseLevel(logConfig.Level)
	if err != nil {
		return err
	}
	Logger.SetLevel(level)
	Logger.SetReportCaller(false) // 如需 filename:line，可设为 true

	if logConfig.Format == "json" {
		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339Nano,
		})
	} else {
		Logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: time.RFC3339Nano,
		})
	}

	out := io.Writer(os.Stdout)

	// 如需本地文件 + stdout 双写：
	if logConfig.EnableFile {
		f, err := os.OpenFile(logConfig.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
		if err != nil {
			return err
		}
		out = io.MultiWriter(os.Stdout, f)

	}
	Logger.SetOutput(out)
	return nil
}

// 从 context 里取 request_id 并返回带字段的 logger.Entry
func LogWithRequestID(ctx context.Context) *logrus.Entry {
	if ctx == nil {
		return Logger.WithField("request_id", "")
	}
	if rid, ok := ctx.Value("request_id").(string); ok && rid != "" {
		return Logger.WithField("request_id", rid)
	}
	return Logger.WithField("request_id", "")
}
