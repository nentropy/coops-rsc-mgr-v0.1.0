package middleware

import (
        "fmt"
        "net/http"
        "strconv"
        "sync"
        "time"

        "github.com/gin-gonic/gin"
        "github.com/yourorg/coopers-mvp/internal/models"
        "github.com/yourorg/coopers-mvp/pkg/errors"
        "github.com/yourorg/coopers-mvp/pkg/logger"
)

// RateLimitConfig holds the configuration for rate limiting
type RateLimitConfig struct {
        // Global rate limits (applied to all users)
        GlobalEnabled        bool          `yaml:"global_enabled"`
        GlobalRequestsPerMin int           `yaml:"global_requests_per_min"`
        GlobalBurstSize      int           `yaml:"global_burst_size"`
        GlobalWindow         time.Duration `yaml:"global_window"`
        
        // Per-user rate limits
        UserEnabled          bool          `yaml:"user_enabled"`
        UserRequestsPerMin   int           `yaml:"user_requests_per_min"`
        UserBurstSize        int           `yaml:"user_burst_size"`
        UserWindow           time.Duration `yaml:"user_window"`
        
        // Role-based limits
        RoleLimits map[models.UserRole]RoleLimit `yaml:"role_limits"`
        
        // API Key specific limits
        APIKeyEnabled        bool          `yaml:"api_key_enabled"`
        APIKeyRequestsPerMin int           `yaml:"api_key_requests_per_min"`
        APIKeyBurstSize      int           `yaml:"api_key_burst_size"`
        APIKeyWindow         time.Duration `yaml:"api_key_window"`
        
        // IP-based limits (fallback for unauthenticated requests)
        IPEnabled            bool          `yaml:"ip_enabled"`
        IPRequestsPerMin     int           `yaml:"ip_requests_per_min"`
        IPBurstSize          int           `yaml:"ip_burst_size"`
        IPWindow             time.Duration `yaml:"ip_window"`
        
        // Whitelist
        WhitelistIPs         []string      `yaml:"whitelist_ips"`
        WhitelistUsers       []string      `yaml:"whitelist_users"`
}

// RoleLimit defines rate limits for specific user roles
type RoleLimit struct {
        RequestsPerMin int           `yaml:"requests_per_min"`
        BurstSize      int           `yaml:"burst_size"`
        Window         time.Duration `yaml:"window"`
}

// RateLimiter manages rate limiting for different entities
type RateLimiter struct {
        config       *RateLimitConfig
        logger       *logger.Logger
        
        // Global rate limiter
        globalBucket *TokenBucket
        
        // Per-user rate limiters
        userBuckets  map[string]*TokenBucket
        userMutex    sync.RWMutex
        
        // Per-IP rate limiters  
        ipBuckets    map[string]*TokenBucket
        ipMutex      sync.RWMutex
        
        // Cleanup ticker
        cleanupTicker *time.Ticker
        stopCleanup   chan bool
}

// NewRateLimitMiddleware creates a new rate limit middleware instance
func NewRateLimitMiddleware(config *RateLimitConfig, logger *logger.Logger) *RateLimiter {
        rl := &RateLimiter{
                config:      config,
                logger:      logger,
                userBuckets: make(map[string]*TokenBucket),
                ipBuckets:   make(map[string]*TokenBucket),
                stopCleanup: make(chan bool),
        }
        
        // Initialize global bucket
        if config.GlobalEnabled {
                rl.globalBucket = NewTokenBucket(
                        config.GlobalRequestsPerMin,
                        config.GlobalBurstSize,
                        config.GlobalWindow,
                )
        }
        
        // Start cleanup routine
        go rl.startCleanup()
        
        return rl
}

func (rl *RateLimiter) startCleanup() {
        rl.cleanupTicker = time.NewTicker(5 * time.Minute)
        defer rl.cleanupTicker.Stop()
        
        for {
                select {
                case <-rl.cleanupTicker.C:
                        rl.cleanup()
                case <-rl.stopCleanup:
                        return
                }
        }
}

// TokenBucket implements a token bucket algorithm for rate limiting
type TokenBucket struct {
        capacity    int
        tokens      int
        refillRate  int // tokens per minute
        lastRefill  time.Time
        window      time.Duration
        mutex       sync.Mutex
}

// NewRateLimiter creates a new rate limiter with the given configuration
func NewRateLimiter(config *RateLimitConfig, log *logger.Logger) *RateLimiter {
        rl := &RateLimiter{
                config:      config,
                logger:      log,
                userBuckets: make(map[string]*TokenBucket),
                ipBuckets:   make(map[string]*TokenBucket),
                stopCleanup: make(chan bool),
        }
        
        // Initialize global bucket if enabled
        if config.GlobalEnabled {
                rl.globalBucket = NewTokenBucket(config.GlobalBurstSize, config.GlobalRequestsPerMin, config.GlobalWindow)
        }
        
        // Start cleanup routine
        rl.cleanupTicker = time.NewTicker(5 * time.Minute)
        go rl.cleanupRoutine()
        
        return rl
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity, refillRate int, window time.Duration) *TokenBucket {
        return &TokenBucket{
                capacity:   capacity,
                tokens:     capacity,
                refillRate: refillRate,
                lastRefill: time.Now(),
                window:     window,
        }
}

// TryConsume attempts to consume a token from the bucket
func (tb *TokenBucket) TryConsume() bool {
        tb.mutex.Lock()
        defer tb.mutex.Unlock()
        
        // Refill tokens based on time elapsed
        now := time.Now()
        elapsed := now.Sub(tb.lastRefill)
        
        // Calculate tokens to add based on refill rate
        tokensToAdd := int(elapsed.Minutes() * float64(tb.refillRate))
        if tokensToAdd > 0 {
                tb.tokens = min(tb.capacity, tb.tokens+tokensToAdd)
                tb.lastRefill = now
        }
        
        // Try to consume a token
        if tb.tokens > 0 {
                tb.tokens--
                return true
        }
        
        return false
}

// GetStatus returns the current status of the token bucket
func (tb *TokenBucket) GetStatus() (available int, capacity int, nextRefill time.Duration) {
        tb.mutex.Lock()
        defer tb.mutex.Unlock()
        
        now := time.Now()
        nextRefillTime := tb.lastRefill.Add(time.Minute / time.Duration(tb.refillRate))
        if nextRefillTime.Before(now) {
                nextRefillTime = now
        }
        
        return tb.tokens, tb.capacity, nextRefillTime.Sub(now)
}

// RateLimit returns a Gin middleware for rate limiting
func (rl *RateLimiter) RateLimit() gin.HandlerFunc {
        return func(c *gin.Context) {
                // Check if rate limiting should be applied
                if !rl.shouldApplyRateLimit(c) {
                        c.Next()
                        return
                }
                
                // Apply rate limiting
                allowed, rateLimitInfo := rl.checkRateLimit(c)
                
                // Add rate limit headers
                c.Header("X-RateLimit-Limit", strconv.Itoa(rateLimitInfo.Limit))
                c.Header("X-RateLimit-Remaining", strconv.Itoa(rateLimitInfo.Remaining))
                c.Header("X-RateLimit-Reset", strconv.FormatInt(rateLimitInfo.ResetTime.Unix(), 10))
                
                if !allowed {
                        rl.logger.Warn("Rate limit exceeded", 
                                "ip", c.ClientIP(),
                                "user_id", getUserID(c),
                                "endpoint", c.FullPath(),
                                "limit", rateLimitInfo.Limit,
                        )
                        
                        errorResponse := &errors.ErrorResponse{
                                Code:    "RATE_LIMIT_EXCEEDED",
                                Message: fmt.Sprintf("Rate limit exceeded. Try again in %v", rateLimitInfo.RetryAfter),
                                Details: map[string]interface{}{
                                        "limit":       rateLimitInfo.Limit,
                                        "window":      rateLimitInfo.Window,
                                        "retry_after": rateLimitInfo.RetryAfter.Seconds(),
                                },
                                TraceID: c.GetString("trace_id"),
                        }
                        
                        c.Header("Retry-After", strconv.Itoa(int(rateLimitInfo.RetryAfter.Seconds())))
                        c.JSON(http.StatusTooManyRequests, errorResponse)
                        c.Abort()
                        return
                }
                
                rl.logger.Debug("Rate limit check passed",
                        "ip", c.ClientIP(),
                        "user_id", getUserID(c),
                        "remaining", rateLimitInfo.Remaining,
                )
                
                c.Next()
        }
}

// RateLimitInfo contains information about rate limiting status
type RateLimitInfo struct {
        Limit      int
        Remaining  int
        ResetTime  time.Time
        Window     time.Duration
        RetryAfter time.Duration
}

// checkRateLimit checks if the request should be rate limited
func (rl *RateLimiter) checkRateLimit(c *gin.Context) (bool, *RateLimitInfo) {
        var bucket *TokenBucket
        var limit int
        var window time.Duration
        
        // Determine which rate limit to apply
        userID := getUserID(c)
        clientIP := c.ClientIP()
        
        // Check global limit first
        if rl.config.GlobalEnabled && rl.globalBucket != nil {
                if !rl.globalBucket.TryConsume() {
                        available, capacity, nextRefill := rl.globalBucket.GetStatus()
                        return false, &RateLimitInfo{
                                Limit:      capacity,
                                Remaining:  available,
                                ResetTime:  time.Now().Add(nextRefill),
                                Window:     rl.config.GlobalWindow,
                                RetryAfter: nextRefill,
                        }
                }
        }
        
        // Determine appropriate bucket and limits
        if userID != "" {
                // User-specific rate limiting
                bucket = rl.getUserBucket(userID)
                limit = rl.getUserLimit(c)
                window = rl.config.UserWindow
        } else {
                // IP-based rate limiting for unauthenticated requests
                bucket = rl.getIPBucket(clientIP)
                limit = rl.config.IPRequestsPerMin
                window = rl.config.IPWindow
        }
        
        // Use limit to avoid unused variable error
        _ = limit
        
        // Try to consume token
        allowed := bucket.TryConsume()
        available, capacity, nextRefill := bucket.GetStatus()
        
        return allowed, &RateLimitInfo{
                Limit:      capacity,
                Remaining:  available,
                ResetTime:  time.Now().Add(nextRefill),
                Window:     window,
                RetryAfter: nextRefill,
        }
}

// shouldApplyRateLimit determines if rate limiting should be applied
func (rl *RateLimiter) shouldApplyRateLimit(c *gin.Context) bool {
        // Check whitelist
        clientIP := c.ClientIP()
        for _, whitelistIP := range rl.config.WhitelistIPs {
                if clientIP == whitelistIP {
                        return false
                }
        }
        
        userID := getUserID(c)
        if userID != "" {
                for _, whitelistUser := range rl.config.WhitelistUsers {
                        if userID == whitelistUser {
                                return false
                        }
                }
        }
        
        // Skip rate limiting for health checks
        path := c.FullPath()
        if path == "/health" || path == "/health/ready" || path == "/metrics" {
                return false
        }
        
        return true
}

// getUserBucket gets or creates a token bucket for a user
func (rl *RateLimiter) getUserBucket(userID string) *TokenBucket {
        rl.userMutex.RLock()
        bucket, exists := rl.userBuckets[userID]
        rl.userMutex.RUnlock()
        
        if !exists {
                rl.userMutex.Lock()
                // Double-check after acquiring write lock
                if bucket, exists = rl.userBuckets[userID]; !exists {
                        bucket = NewTokenBucket(rl.config.UserBurstSize, rl.config.UserRequestsPerMin, rl.config.UserWindow)
                        rl.userBuckets[userID] = bucket
                }
                rl.userMutex.Unlock()
        }
        
        return bucket
}

// getIPBucket gets or creates a token bucket for an IP address
func (rl *RateLimiter) getIPBucket(ip string) *TokenBucket {
        rl.ipMutex.RLock()
        bucket, exists := rl.ipBuckets[ip]
        rl.ipMutex.RUnlock()
        
        if !exists {
                rl.ipMutex.Lock()
                // Double-check after acquiring write lock
                if bucket, exists = rl.ipBuckets[ip]; !exists {
                        bucket = NewTokenBucket(rl.config.IPBurstSize, rl.config.IPRequestsPerMin, rl.config.IPWindow)
                        rl.ipBuckets[ip] = bucket
                }
                rl.ipMutex.Unlock()
        }
        
        return bucket
}

// getUserLimit determines the rate limit for a specific user based on their role
func (rl *RateLimiter) getUserLimit(c *gin.Context) int {
        user, exists := c.Get("user")
        if !exists {
                return rl.config.UserRequestsPerMin
        }
        
        u, ok := user.(*models.User)
        if !ok {
                return rl.config.UserRequestsPerMin
        }
        
        if roleLimit, exists := rl.config.RoleLimits[u.Role]; exists {
                return roleLimit.RequestsPerMin
        }
        
        return rl.config.UserRequestsPerMin
}

// cleanupRoutine periodically cleans up old buckets
func (rl *RateLimiter) cleanupRoutine() {
        for {
                select {
                case <-rl.cleanupTicker.C:
                        rl.cleanup()
                case <-rl.stopCleanup:
                        rl.cleanupTicker.Stop()
                        return
                }
        }
}

// cleanup removes old, unused token buckets
func (rl *RateLimiter) cleanup() {
        cutoff := time.Now().Add(-10 * time.Minute)
        
        // Cleanup user buckets
        rl.userMutex.Lock()
        for userID, bucket := range rl.userBuckets {
                bucket.mutex.Lock()
                if bucket.lastRefill.Before(cutoff) {
                        delete(rl.userBuckets, userID)
                }
                bucket.mutex.Unlock()
        }
        rl.userMutex.Unlock()
        
        // Cleanup IP buckets
        rl.ipMutex.Lock()
        for ip, bucket := range rl.ipBuckets {
                bucket.mutex.Lock()
                if bucket.lastRefill.Before(cutoff) {
                        delete(rl.ipBuckets, ip)
                }
                bucket.mutex.Unlock()
        }
        rl.ipMutex.Unlock()
}

// Stop gracefully stops the rate limiter
func (rl *RateLimiter) Stop() {
        close(rl.stopCleanup)
}

// Helper functions
func getUserID(c *gin.Context) string {
        if user, exists := c.Get("user"); exists {
                if u, ok := user.(*models.User); ok {
                        return u.ID
                }
        }
        return ""
}

func min(a, b int) int {
        if a < b {
                return a
        }
        return b
}