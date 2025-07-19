package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/coopres-mvp/pkg/errors"
	"github.com/yourorg/coopres-mvp/pkg/logger"
)

// RecoveryMiddleware creates a middleware that recovers from panics
func RecoveryMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		traceID := c.GetString("trace_id")
		if traceID == "" {
			traceID = generateTraceID()
			c.Set("trace_id", traceID)
		}
		
		// Log the panic with stack trace
		logger.Error("Panic recovered",
			"panic", recovered,
			"trace_id", traceID,
			"path", c.Request.URL.Path,
			"method", c.Request.Method,
			"stack", string(debug.Stack()),
		)
		
		// Create error response
		appError := &errors.AppError{
			Code:    errors.ErrCodeInternal,
			Message: "Internal server error - panic recovered",
			TraceID: traceID,
		}
		
		c.JSON(http.StatusInternalServerError, appError)
	})
}

// ErrorHandlerMiddleware creates a middleware for centralized error handling
func ErrorHandlerMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		
		// Check if there are any errors
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			traceID := c.GetString("trace_id")
			if traceID == "" {
				traceID = generateTraceID()
			}
			
			// Convert to AppError if not already
			var appErr *errors.AppError
			if appError, ok := err.(*errors.AppError); ok {
				appErr = appError
				if appErr.TraceID == "" {
					appErr.TraceID = traceID
				}
			} else {
				appErr = &errors.AppError{
					Code:    errors.ErrCodeInternal,
					Message: err.Error(),
					TraceID: traceID,
				}
			}
			
			// Determine status code
			statusCode := getStatusCode(appErr.Code)
			
			// Log error
			logger.Error("Request error handled",
				"trace_id", appErr.TraceID,
				"error_code", string(appErr.Code),
				"message", appErr.Message,
				"status_code", statusCode,
			)
			
			// Send error response if not already sent
			if !c.Writer.Written() {
				c.JSON(statusCode, appErr)
			}
		}
	}
}

// CORSMiddleware creates a middleware for handling CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Trace-ID")
		c.Header("Access-Control-Expose-Headers", "X-Trace-ID")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		
		c.Next()
	}
}

// getStatusCode maps error codes to HTTP status codes
func getStatusCode(code errors.ErrorCode) int {
	switch code {
	case errors.ErrCodeValidation:
		return http.StatusBadRequest
	case errors.ErrCodeNotFound:
		return http.StatusNotFound
	case errors.ErrCodeConflict:
		return http.StatusConflict
	case errors.ErrCodeInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
