package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/coopers-mvp/pkg/logger"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	logger    *logger.Logger
	startTime time.Time
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(logger *logger.Logger) *HealthHandler {
	return &HealthHandler{
		logger:    logger,
		startTime: time.Now(),
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Uptime    string            `json:"uptime"`
	Version   string            `json:"version,omitempty"`
	Checks    map[string]string `json:"checks,omitempty"`
}

// Health handles the basic health check endpoint
func (h *HealthHandler) Health(c *gin.Context) {
	uptime := time.Since(h.startTime)
	
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Uptime:    uptime.String(),
		Version:   "1.0.0",
	}
	
	h.logger.Debug("Health check requested", "uptime", uptime.String())
	c.JSON(http.StatusOK, response)
}

// Ready handles the readiness check endpoint
func (h *HealthHandler) Ready(c *gin.Context) {
	checks := make(map[string]string)
	
	// Check if the service is ready to serve requests
	// For MVP, we'll do basic checks
	checks["storage"] = h.checkStorage()
	checks["memory"] = h.checkMemory()
	
	// Determine overall status
	status := "ready"
	statusCode := http.StatusOK
	
	for _, checkStatus := range checks {
		if checkStatus != "ok" {
			status = "not ready"
			statusCode = http.StatusServiceUnavailable
			break
		}
	}
	
	uptime := time.Since(h.startTime)
	response := HealthResponse{
		Status:    status,
		Timestamp: time.Now(),
		Uptime:    uptime.String(),
		Checks:    checks,
	}
	
	h.logger.Debug("Readiness check requested", 
		"status", status,
		"checks", checks,
	)
	
	c.JSON(statusCode, response)
}

// checkStorage performs a basic storage health check
func (h *HealthHandler) checkStorage() string {
	// For MVP with in-memory storage, always return ok
	// In production, this would check database connectivity
	return "ok"
}

// checkMemory performs a basic memory health check
func (h *HealthHandler) checkMemory() string {
	// Basic memory check - in production, you'd check memory usage
	return "ok"
}

// Liveness handles the liveness probe (Kubernetes style)
func (h *HealthHandler) Liveness(c *gin.Context) {
	// Simple liveness check - if we can respond, we're alive
	response := map[string]interface{}{
		"status":    "alive",
		"timestamp": time.Now(),
	}
	
	h.logger.Debug("Liveness check requested")
	c.JSON(http.StatusOK, response)
}
