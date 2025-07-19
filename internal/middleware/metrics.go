package middleware

import (
        "strconv"
        "time"

        "github.com/gin-gonic/gin"
        "github.com/yourorg/coopres-mvp/pkg/metrics"
)

// MetricsMiddleware creates a middleware for collecting HTTP metrics
func MetricsMiddleware() gin.HandlerFunc {
        return func(c *gin.Context) {
                start := time.Now()
                
                // Process request
                c.Next()
                
                // Record metrics after request is processed
                duration := time.Since(start)
                method := c.Request.Method
                endpoint := c.FullPath()
                status := strconv.Itoa(c.Writer.Status())
                
                // Skip metrics endpoint to avoid recursive metrics
                if endpoint != "/metrics" {
                        // Increment request counter
                        metrics.RequestsTotal.WithLabelValues(method, endpoint, status).Inc()
                        
                        // Record request duration (converted to seconds for Prometheus)
                        // Note: This is a simple duration recording. For production,
                        // you might want to use a histogram for better percentile tracking
                        metrics.AllocationDuration.WithLabelValues(endpoint).Observe(duration.Seconds())
                }
        }
}

// updateResourceMetrics updates resource availability metrics
func updateResourceMetrics(resourceType string, available int) {
        metrics.ResourcesAvailable.WithLabelValues(resourceType).Set(float64(available))
}
