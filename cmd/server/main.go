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

        "github.com/yourorg/coopres-mvp/internal/auth"
        "github.com/yourorg/coopres-mvp/internal/config"
        "github.com/yourorg/coopres-mvp/internal/handlers"
        "github.com/yourorg/coopres-mvp/internal/middleware"
        "github.com/yourorg/coopres-mvp/internal/models"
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
        userRepo := storage.NewMemoryUserRepository(appLogger)

        // Initialize JWT service
        jwtService := auth.NewJWTService(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL, "coopres-mvp")

        // Create default admin user if it doesn't exist
        if err := createDefaultAdminUser(userRepo, cfg, appLogger); err != nil {
                appLogger.Error("Failed to create default admin user", "error", err)
        }

        // Initialize rate limiting configuration
        rateLimitConfig := &middleware.RateLimitConfig{
                GlobalEnabled:        cfg.RateLimitEnabled,
                GlobalRequestsPerMin: cfg.GlobalRequestsPerMin,
                GlobalBurstSize:      cfg.GlobalBurstSize,
                GlobalWindow:         cfg.RateLimitWindow,
                UserEnabled:          cfg.RateLimitEnabled,
                UserRequestsPerMin:   cfg.UserRequestsPerMin,
                UserBurstSize:        cfg.UserBurstSize,
                UserWindow:           cfg.RateLimitWindow,
                IPEnabled:            cfg.RateLimitEnabled,
                IPRequestsPerMin:     cfg.IPRequestsPerMin,
                IPBurstSize:          cfg.IPBurstSize,
                IPWindow:             cfg.RateLimitWindow,
                RoleLimits: map[models.UserRole]middleware.RoleLimit{
                        models.RoleAdmin: {
                                RequestsPerMin: cfg.UserRequestsPerMin * 2,
                                BurstSize:      cfg.UserBurstSize * 2,
                                Window:         cfg.RateLimitWindow,
                        },
                        models.RoleManager: {
                                RequestsPerMin: cfg.UserRequestsPerMin,
                                BurstSize:      cfg.UserBurstSize,
                                Window:         cfg.RateLimitWindow,
                        },
                        models.RoleUser: {
                                RequestsPerMin: cfg.UserRequestsPerMin / 2,
                                BurstSize:      cfg.UserBurstSize / 2,
                                Window:         cfg.RateLimitWindow,
                        },
                        models.RoleReadOnly: {
                                RequestsPerMin: cfg.UserRequestsPerMin / 4,
                                BurstSize:      cfg.UserBurstSize / 4,
                                Window:         cfg.RateLimitWindow,
                        },
                },
        }

        // Initialize services
        allocatorService := services.NewAllocationService(repo, appLogger)
        analyzerService := services.NewAnalysisService(cfg.OpenAIKey, cfg.Version, appLogger)

        // Initialize handlers
        healthHandler := handlers.NewHealthHandler(appLogger)
        resourceHandler := handlers.NewResourceHandler(repo, appLogger)
        allocationHandler := handlers.NewAllocationHandler(allocatorService, appLogger)
        authHandler := handlers.NewAuthHandler(userRepo, jwtService, appLogger)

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

        // Initialize middleware components
        authMiddleware := middleware.NewAuthMiddleware(jwtService, userRepo, cfg.AuthRequired, appLogger)
        rateLimitMiddleware := middleware.NewRateLimitMiddleware(rateLimitConfig, appLogger)

        // Add global rate limiting middleware
        if cfg.RateLimitEnabled {
                router.Use(rateLimitMiddleware.RateLimit())
        }

        // Root route for basic connectivity test
        router.GET("/", func(c *gin.Context) {
                c.JSON(http.StatusOK, gin.H{
                        "service": "Coopres MVP Resource Management System",
                        "version": cfg.Version,
                        "status": "running",
                        "endpoints": gin.H{
                                "health": "/health",
                                "auth": "/auth/*",
                                "api": "/api/v1/*",
                        },
                })
        })
        
        // Health check routes (no authentication required)
        router.GET("/health", healthHandler.Health)
        router.GET("/health/ready", healthHandler.Ready)

        // Metrics endpoint (no authentication required)
        router.GET("/metrics", gin.WrapH(promhttp.Handler()))

        // Authentication routes (no authentication required)
        auth := router.Group("/auth")
        {
                auth.POST("/register", authHandler.Register)
                auth.POST("/login", authHandler.Login)
                auth.POST("/refresh", authHandler.RefreshToken)
                auth.POST("/logout", authMiddleware.RequireAuth(), authHandler.Logout)
                auth.GET("/profile", authMiddleware.RequireAuth(), authHandler.Profile)
                auth.PUT("/profile", authMiddleware.RequireAuth(), authHandler.UpdateProfile)
        }

        // API v1 routes
        v1 := router.Group("/api/v1")
        
        // Apply authentication middleware based on configuration
        if cfg.AuthRequired {
                v1.Use(authMiddleware.RequireAuth())
        } else {
                v1.Use(authMiddleware.OptionalAuth())
        }
        
        {
                // Resource routes (require Manager role or higher for modifications)
                v1.GET("/resources", resourceHandler.ListResources)
                v1.POST("/resources", authMiddleware.RequireRole(models.RoleManager), resourceHandler.CreateResource)
                v1.GET("/resources/:id", resourceHandler.GetResource)
                v1.PUT("/resources/:id", authMiddleware.RequireRole(models.RoleManager), resourceHandler.UpdateResource)
                v1.DELETE("/resources/:id", authMiddleware.RequireRole(models.RoleAdmin), resourceHandler.DeleteResource)

                // Allocation routes (require User role or higher)
                v1.POST("/allocations", authMiddleware.RequireRole(models.RoleUser), allocationHandler.CreateAllocation)
                v1.GET("/allocations", allocationHandler.ListAllocations)
                v1.GET("/allocations/:id", allocationHandler.GetAllocation)
                v1.PUT("/allocations/:id/release", authMiddleware.RequireRole(models.RoleUser), allocationHandler.ReleaseAllocation)

                // Analysis routes (require Admin role)
                v1.POST("/analysis", authMiddleware.RequireRole(models.RoleAdmin), allocationHandler.TriggerAnalysis)
                
                // User management routes (Admin only)
                users := v1.Group("/users")
                users.Use(authMiddleware.RequireRole(models.RoleAdmin))
                {
                        users.GET("", authHandler.GetUsers)
                        users.GET("/:id", authHandler.GetUserByID)
                        users.PUT("/:id", authHandler.UpdateUser)
                        users.DELETE("/:id", authHandler.DeactivateUser)
                        users.PUT("/:id/role", authHandler.UpdateUserRole)
                }
        }

        // Create server
        server := &http.Server{
                Addr:         fmt.Sprintf("0.0.0.0:%d", cfg.Port),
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

func createDefaultAdminUser(userRepo storage.UserRepository, cfg *config.Config, logger *logger.Logger) error {
        // Check if admin user already exists
        existingUser, err := userRepo.GetUserByEmail(cfg.DefaultAdminEmail)
        if err == nil && existingUser != nil {
                logger.Info("Default admin user already exists", "email", cfg.DefaultAdminEmail)
                return nil
        }
        
        // Create default admin user
        adminUser := &models.User{
                Email: cfg.DefaultAdminEmail,
                Role:  models.RoleAdmin,
                Active: true,
        }
        
        // Set password (will be hashed)
        if err := adminUser.SetPassword(cfg.DefaultAdminPass); err != nil {
                return fmt.Errorf("failed to set admin password: %w", err)
        }
        
        err = userRepo.CreateUser(adminUser)
        if err != nil {
                return fmt.Errorf("failed to create default admin user: %w", err)
        }
        
        logger.Info("Default admin user created successfully",
                "email", adminUser.Email,
                "role", adminUser.Role)
        
        return nil
}
