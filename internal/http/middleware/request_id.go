package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

const ctxRequestIDKey = "request.id"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.Request.Header.Get("X-Request-Id")

		if reqID == "" {
			reqID = generateRequestID()
		}

		c.Set(ctxRequestIDKey, reqID)
		c.Writer.Header().Set("X-Request-Id", reqID)

		c.Next()
	}
}

func GetRequestID(c *gin.Context) (string, bool) {
	res, ok := c.Get(ctxRequestIDKey)
	if !ok {
		return "", false
	}

	id, ok := res.(string)
	return id, ok
}

func generateRequestID() string {
	var b [16]byte

	if _, err := rand.Read(b[:]); err != nil {
		return "unknown"
	}

	return hex.EncodeToString(b[:])
}

