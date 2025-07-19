package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/yourorg/coopres-mvp/internal/config"
	"github.com/yourorg/coopres-mvp/internal/handlers"
	"github.com/yourorg/coopres-mvp/internal/middleware"
	"github.com/yourorg/coopres-mvp/internal/services"
	"github.com/yourorg/coopres-mvp/internal/storage"
	"github.com/yourorg/coopres-mvp/pkg/logger"
	"github.com/yourorg/coopres-mvp/pkg/metrics"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	appLogger := logger.NewLogger(cfg.LogLevel)
	defer appLogger.Close()

	// Initialize metrics
	prometheus.MustRegister(metrics.RequestsTotal)
	prometheus.MustRegister(metrics.AllocationDuration)
	prometheus.MustRegister(metrics.ResourcesAvailable)

	// Initialize storage
	repo := storage.NewMemoryRepository(appLogger)

	// Initialize services
	allocatorService := services.NewAllocationService(repo, appLogger)
	analyzerService := services.NewAnalysisService(cfg.OpenAIKey, cfg.Version, appLogger)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler(appLogger)
	resourceHandler := handlers.NewResourceHandler(repo, appLogger)
	allocationHandler := handlers.NewAllocationHandler(allocatorService, appLogger)

	// Setup Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middleware
	router.Use(middleware.LoggingMiddleware(appLogger))
	router.Use(middleware.MetricsMiddleware())
	router.Use(middleware.RecoveryMiddleware(appLogger))
	router.Use(middleware.CORSMiddleware())

	// Health check routes
	router.GET("/health", healthHandler.Health)
	router.GET("/health/ready", healthHandler.Ready)

	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Resource routes
		v1.GET("/resources", resourceHandler.ListResources)
		v1.POST("/resources", resourceHandler.CreateResource)
		v1.GET("/resources/:id", resourceHandler.GetResource)
		v1.PUT("/resources/:id", resourceHandler.UpdateResource)
		v1.DELETE("/resources/:id", resourceHandler.DeleteResource)

		// Allocation routes
		v1.POST("/allocations", allocationHandler.CreateAllocation)
		v1.GET("/allocations", allocationHandler.ListAllocations)
		v1.GET("/allocations/:id", allocationHandler.GetAllocation)
		v1.PUT("/allocations/:id/release", allocationHandler.ReleaseAllocation)

		// Analysis routes
		v1.POST("/analysis", allocationHandler.TriggerAnalysis)
	}

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Start server in goroutine
	go func() {
		appLogger.Info("Starting server", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	// Start analysis service if enabled
	if cfg.AnalysisEnabled {
		go func() {
			ticker := time.NewTicker(cfg.AnalysisInterval)
			defer ticker.Stop()

			for {
				select {
				case <-ticker.C:
					systemMetrics := collectSystemMetrics(repo)
					if err := analyzerService.GenerateAnalysis(context.Background(), systemMetrics); err != nil {
						appLogger.Error("Failed to generate analysis", "error", err)
					}
				}
			}
		}()
	}

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		appLogger.Error("Server forced to shutdown", "error", err)
	}

	appLogger.Info("Server exited")
}

func collectSystemMetrics(repo storage.Repository) map[string]interface{} {
	ctx := context.Background()
	
	resources, _ := repo.ListResources(ctx, storage.ListOptions{})
	allocations, _ := repo.ListAllocations(ctx, storage.ListOptions{})

	resourceStats := make(map[string]int)
	allocationStats := make(map[string]int)

	for _, resource := range resources {
		resourceStats[resource.Status]++
	}

	for _, allocation := range allocations {
		allocationStats[allocation.Status]++
	}

	return map[string]interface{}{
		"timestamp":         time.Now().Unix(),
		"total_resources":   len(resources),
		"total_allocations": len(allocations),
		"resource_stats":    resourceStats,
		"allocation_stats":  allocationStats,
	}
}
