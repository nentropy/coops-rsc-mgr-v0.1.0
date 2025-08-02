package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/coopers-mvp/pkg/logger"
)

// LoggingMiddleware creates a middleware for request/response logging
func LoggingMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Log the request details using structured logging
		logger.LogRequest(
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
			param.Request.Header.Get("X-Trace-ID"),
		)
		
		// Return empty string since we're using our own logger
		return ""
	})
}

// TraceMiddleware adds trace IDs to requests
func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = generateTraceID()
		}
		
		c.Set("trace_id", traceID)
		c.Header("X-Trace-ID", traceID)
		
		c.Next()
	}
}

// generateTraceID generates a unique trace ID
func generateTraceID() string {
	return "trace-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
