package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func RequestLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		method := c.Request.Method
		clientIP := c.ClientIP()

		c.Next()

		status := c.Writer.Status()
		latency := time.Since(start)

		fields := []zap.Field{
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("client_ip", clientIP),
		}

		if reqID, ok := GetRequestID(c); ok && reqID != "" {
			fields = append(fields, zap.String("request_id", reqID))
		}

		if userID, ok := GetUserID(c); ok && userID != "" {
			fields = append(fields, zap.String("user_id", userID))
		}

		if role, ok := GetRole(c); ok && role != "" {
			fields = append(fields, zap.String("role", role))
		}

		logger.Info("request", fields...)
	}
}
