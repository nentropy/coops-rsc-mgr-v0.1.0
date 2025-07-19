package middleware

import (
        stderrors "errors"
        "net/http"
        "strings"

        "github.com/gin-gonic/gin"
        "github.com/yourorg/coopres-mvp/internal/auth"
        "github.com/yourorg/coopres-mvp/internal/models"
        "github.com/yourorg/coopres-mvp/internal/storage"
        "github.com/yourorg/coopres-mvp/pkg/errors"
        "github.com/yourorg/coopres-mvp/pkg/logger"
)

// AuthMiddleware struct holds dependencies for auth middleware
type AuthMiddleware struct {
        jwtService   *auth.JWTService
        userRepo     storage.UserRepository
        authRequired bool
        logger       *logger.Logger
}

// NewAuthMiddleware creates a new auth middleware instance
func NewAuthMiddleware(jwtService *auth.JWTService, userRepo storage.UserRepository, authRequired bool, log *logger.Logger) *AuthMiddleware {
        return &AuthMiddleware{
                jwtService:   jwtService,
                userRepo:     userRepo,
                authRequired: authRequired,
                logger:       log,
        }
}

// RequireAuth returns middleware that requires authentication
func (am *AuthMiddleware) RequireAuth() gin.HandlerFunc {
        return func(c *gin.Context) {
                authHeader := c.GetHeader("Authorization")
                apiKey := c.GetHeader("X-API-Key")
                
                var user *models.User
                var err error
                
                // Try API key authentication first
                if apiKey != "" {
                        user, err = authenticateAPIKey(apiKey, am.userRepo, am.logger)
                        if err != nil {
                                handleAuthError(c, "INVALID_API_KEY", "Invalid API key", err, am.logger)
                                return
                        }
                        c.Set("auth_method", "api_key")
                } else if authHeader != "" {
                        // Try JWT authentication
                        user, err = authenticateJWT(authHeader, am.jwtService, am.logger)
                        if err != nil {
                                handleAuthError(c, "INVALID_TOKEN", "Invalid or expired token", err, am.logger)
                                return
                        }
                        c.Set("auth_method", "jwt")
                } else {
                        handleAuthError(c, "MISSING_AUTH", "Authorization header or API key required", nil, am.logger)
                        return
                }
                
                // Check if user is active
                if !user.Active {
                        handleAuthError(c, "ACCOUNT_DISABLED", "User account is disabled", nil, am.logger)
                        return
                }
                
                // Set user context
                c.Set("user", user)
                c.Set("user_id", user.ID)
                c.Set("user_role", string(user.Role))
                
                am.logger.Debug("Authentication successful", 
                        "user_id", user.ID, 
                        "role", user.Role,
                        "method", c.GetString("auth_method"),
                )
                
                c.Next()
        }
}

// OptionalAuth returns middleware that provides optional authentication
func (am *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
        return func(c *gin.Context) {
                authHeader := c.GetHeader("Authorization")
                apiKey := c.GetHeader("X-API-Key")
                
                // If no auth provided, continue without setting user context
                if authHeader == "" && apiKey == "" {
                        c.Next()
                        return
                }
                
                var user *models.User
                var err error
                
                // Try API key authentication first
                if apiKey != "" {
                        user, err = authenticateAPIKey(apiKey, am.userRepo, am.logger)
                        if err != nil {
                                am.logger.Warn("Invalid API key in optional auth", "error", err)
                                c.Next()
                                return
                        }
                        c.Set("auth_method", "api_key")
                } else if authHeader != "" {
                        // Try JWT authentication
                        user, err = authenticateJWT(authHeader, am.jwtService, am.logger)
                        if err != nil {
                                am.logger.Warn("Invalid JWT token in optional auth", "error", err)
                                c.Next()
                                return
                        }
                        c.Set("auth_method", "jwt")
                }
                
                // Check if user is active
                if user != nil && !user.Active {
                        am.logger.Warn("Inactive user attempted authentication", "user_id", user.ID)
                        c.Next()
                        return
                }
                
                // Set user context if authentication was successful
                if user != nil {
                        c.Set("user", user)
                        c.Set("user_id", user.ID)
                        c.Set("user_role", string(user.Role))
                }
                
                c.Next()
        }
}

// RequireRole middleware ensures the user has the specified role
func (am *AuthMiddleware) RequireRole(roles ...models.UserRole) gin.HandlerFunc {
        return func(c *gin.Context) {
                user, exists := c.Get("user")
                if !exists {
                        handleAuthError(c, "UNAUTHORIZED", "Authentication required", nil, nil)
                        return
                }
                
                u, ok := user.(*models.User)
                if !ok {
                        handleAuthError(c, "INVALID_USER_CONTEXT", "Invalid user context", nil, am.logger)
                        return
                }
                
                // Check if user has any of the required roles
                hasRole := false
                for _, role := range roles {
                        if u.Role == role {
                                hasRole = true
                                break
                        }
                }
                
                if !hasRole {
                        handleAuthError(c, "INSUFFICIENT_PERMISSIONS", "Insufficient permissions for this operation", nil, am.logger)
                        return
                }
                
                c.Next()
        }
}

// RequirePermission middleware ensures the user has the specified permission
func RequirePermission(permission string) gin.HandlerFunc {
        return func(c *gin.Context) {
                user, exists := c.Get("user")
                if !exists {
                        handleAuthError(c, "UNAUTHORIZED", "Authentication required", nil, nil)
                        return
                }
                
                u, ok := user.(*models.User)
                if !ok {
                        handleAuthError(c, "INVALID_USER_CONTEXT", "Invalid user context", nil, nil)
                        return
                }
                
                if !u.HasPermission(permission) {
                        handleAuthError(c, "INSUFFICIENT_PERMISSIONS", "Insufficient permissions for this operation", nil, nil)
                        return
                }
                
                c.Next()
        }
}

// AdminOnly middleware restricts access to admin users only
func (am *AuthMiddleware) AdminOnly() gin.HandlerFunc {
        return am.RequireRole(models.RoleAdmin)
}

// ManagerOrAdmin middleware allows managers and admins
func (am *AuthMiddleware) ManagerOrAdmin() gin.HandlerFunc {
        return am.RequireRole(models.RoleAdmin, models.RoleManager)
}

// authenticateJWT validates JWT token and returns the user
func authenticateJWT(authHeader string, jwtService *auth.JWTService, log *logger.Logger) (*models.User, error) {
        // Extract token from "Bearer <token>" format
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
                return nil, stderrors.New("invalid authorization header format")
        }
        
        token := parts[1]
        claims, err := jwtService.ValidateToken(token)
        if err != nil {
                return nil, err
        }
        
        // Ensure it's an access token
        if claims.TokenType != "access" {
                return nil, stderrors.New("invalid token type")
        }
        
        // Extract user info from claims
        user := jwtService.ExtractUserInfo(claims)
        return user, nil
}

// authenticateAPIKey validates API key and returns the user
func authenticateAPIKey(apiKey string, userRepo storage.UserRepository, log *logger.Logger) (*models.User, error) {
        // Validate API key format
        if !auth.ValidateAPIKey(apiKey) {
                return nil, stderrors.New("invalid API key format")
        }
        
        // Find user by API key
        user, err := userRepo.GetUserByAPIKey(apiKey)
        if err != nil {
                return nil, err
        }
        
        // Check if API key is active
        if !user.APIKeyActive {
                return nil, stderrors.New("API key is disabled")
        }
        
        return user, nil
}

// handleAuthError handles authentication errors consistently
func handleAuthError(c *gin.Context, code, message string, err error, log *logger.Logger) {
        if log != nil {
                if err != nil {
                        log.Warn("Authentication error", "error", err, "code", code)
                } else {
                        log.Warn("Authentication error", "code", code, "message", message)
                }
        }
        
        errorResponse := &errors.ErrorResponse{
                Code:    code,
                Message: message,
                TraceID: c.GetString("trace_id"),
        }
        
        var statusCode int
        switch code {
        case "MISSING_AUTH", "INVALID_TOKEN", "INVALID_API_KEY":
                statusCode = http.StatusUnauthorized
        case "INSUFFICIENT_PERMISSIONS", "ACCOUNT_DISABLED":
                statusCode = http.StatusForbidden
        default:
                statusCode = http.StatusUnauthorized
        }
        
        c.JSON(statusCode, errorResponse)
        c.Abort()
}

// GetCurrentUser returns the current authenticated user from context
func GetCurrentUser(c *gin.Context) (*models.User, bool) {
        user, exists := c.Get("user")
        if !exists {
                return nil, false
        }
        
        u, ok := user.(*models.User)
        return u, ok
}

// IsAuthenticated checks if the request is from an authenticated user
func IsAuthenticated(c *gin.Context) bool {
        _, exists := GetCurrentUser(c)
        return exists
}

// HasRole checks if the current user has the specified role
func HasRole(c *gin.Context, role models.UserRole) bool {
        user, exists := GetCurrentUser(c)
        if !exists {
                return false
        }
        return user.HasRole(role)
}

// HasPermission checks if the current user has the specified permission
func HasPermission(c *gin.Context, permission string) bool {
        user, exists := GetCurrentUser(c)
        if !exists {
                return false
        }
        return user.HasPermission(permission)
}