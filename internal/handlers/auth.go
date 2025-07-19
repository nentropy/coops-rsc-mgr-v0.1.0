package handlers

import (
        "crypto/rand"
        "encoding/hex"
        "net/http"
        "strconv"
        "time"

        "github.com/gin-gonic/gin"
        "github.com/go-playground/validator/v10"
        "github.com/yourorg/coopres-mvp/internal/auth"
        "github.com/yourorg/coopres-mvp/internal/middleware"
        "github.com/yourorg/coopres-mvp/internal/models"
        "github.com/yourorg/coopres-mvp/internal/storage"
        "github.com/yourorg/coopres-mvp/pkg/errors"
        "github.com/yourorg/coopres-mvp/pkg/logger"
)

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
        userRepo   storage.UserRepository
        jwtService *auth.JWTService
        validator  *validator.Validate
        logger     *logger.Logger
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(userRepo storage.UserRepository, jwtService *auth.JWTService, log *logger.Logger) *AuthHandler {
        return &AuthHandler{
                userRepo:   userRepo,
                jwtService: jwtService,
                validator:  validator.New(),
                logger:     log,
        }
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
        var req models.UserCreateRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Validate request
        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Generate user ID
        userID, err := generateUserID()
        if err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to generate user ID", err)
                return
        }

        // Create user model
        user := &models.User{
                ID:         userID,
                Email:      req.Email,
                Username:   req.Username,
                Role:       req.Role,
                Active:     true,
                FirstName:  req.FirstName,
                LastName:   req.LastName,
                Department: req.Department,
                Metadata:   req.Metadata,
        }

        // Hash password
        if err := user.SetPassword(req.Password); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to hash password", err)
                return
        }

        // Create user in repository
        if err := h.userRepo.CreateUser(user); err != nil {
                if err == storage.ErrUserAlreadyExists {
                        h.handleError(c, "USER_ALREADY_EXISTS", "User with this email or username already exists", err)
                        return
                }
                h.handleError(c, "INTERNAL_ERROR", "Failed to create user", err)
                return
        }

        h.logger.Info("User registered", "user_id", user.ID, "email", user.Email, "role", user.Role)

        // Return user without sensitive information
        c.JSON(http.StatusCreated, gin.H{
                "message": "User registered successfully",
                "user": gin.H{
                        "id":         user.ID,
                        "email":      user.Email,
                        "username":   user.Username,
                        "role":       user.Role,
                        "active":     user.Active,
                        "created_at": user.CreatedAt,
                },
        })
}

// Login handles user authentication
func (h *AuthHandler) Login(c *gin.Context) {
        var req models.LoginRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Validate request
        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Validate credentials
        user, err := h.userRepo.ValidateCredentials(req.Email, req.Password)
        if err != nil {
                h.logger.Warn("Login failed", "email", req.Email, "error", err)
                h.handleError(c, "INVALID_CREDENTIALS", "Invalid email or password", nil)
                return
        }

        // Generate token pair
        accessToken, refreshToken, expiresAt, err := h.jwtService.GenerateTokenPair(user)
        if err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to generate tokens", err)
                return
        }

        // Update last login
        if err := h.userRepo.UpdateLastLogin(user.ID); err != nil {
                h.logger.Warn("Failed to update last login", "user_id", user.ID, "error", err)
        }

        h.logger.Info("User logged in", "user_id", user.ID, "email", user.Email)

        // Return login response
        response := models.LoginResponse{
                Token:        accessToken,
                RefreshToken: refreshToken,
                ExpiresAt:    expiresAt,
                User:         *user,
        }

        c.JSON(http.StatusOK, response)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
        var req struct {
                RefreshToken string `json:"refresh_token" validate:"required"`
        }

        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Refresh the access token
        newAccessToken, expiresAt, err := h.jwtService.RefreshAccessToken(req.RefreshToken)
        if err != nil {
                h.logger.Warn("Token refresh failed", "error", err)
                h.handleError(c, "INVALID_TOKEN", "Invalid or expired refresh token", err)
                return
        }

        c.JSON(http.StatusOK, gin.H{
                "token":      newAccessToken,
                "expires_at": expiresAt,
        })
}

// Logout handles user logout (mainly for logging purposes)
func (h *AuthHandler) Logout(c *gin.Context) {
        user, exists := middleware.GetCurrentUser(c)
        if exists {
                h.logger.Info("User logged out", "user_id", user.ID)
        }

        c.JSON(http.StatusOK, gin.H{
                "message": "Logged out successfully",
        })
}

// Profile returns the current user's profile
func (h *AuthHandler) Profile(c *gin.Context) {
        user, exists := middleware.GetCurrentUser(c)
        if !exists {
                h.handleError(c, "UNAUTHORIZED", "Authentication required", nil)
                return
        }

        c.JSON(http.StatusOK, user)
}

// UpdateProfile updates the current user's profile
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
        user, exists := middleware.GetCurrentUser(c)
        if !exists {
                h.handleError(c, "UNAUTHORIZED", "Authentication required", nil)
                return
        }

        var req models.UserUpdateRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Update user fields
        if req.Email != nil {
                user.Email = *req.Email
        }
        if req.Username != nil {
                user.Username = *req.Username
        }
        if req.FirstName != nil {
                user.FirstName = *req.FirstName
        }
        if req.LastName != nil {
                user.LastName = *req.LastName
        }
        if req.Department != nil {
                user.Department = *req.Department
        }
        if req.Metadata != nil {
                user.Metadata = req.Metadata
        }

        // Update in repository
        if err := h.userRepo.UpdateUser(user); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to update profile", err)
                return
        }

        h.logger.Info("Profile updated", "user_id", user.ID)
        c.JSON(http.StatusOK, user)
}

// ChangePassword handles password changes
func (h *AuthHandler) ChangePassword(c *gin.Context) {
        user, exists := middleware.GetCurrentUser(c)
        if !exists {
                h.handleError(c, "UNAUTHORIZED", "Authentication required", nil)
                return
        }

        var req models.PasswordChangeRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Get current user from repository to verify current password
        currentUser, err := h.userRepo.GetUserByID(user.ID)
        if err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to get user", err)
                return
        }

        // Verify current password
        if !currentUser.CheckPassword(req.CurrentPassword) {
                h.handleError(c, "INVALID_CREDENTIALS", "Current password is incorrect", nil)
                return
        }

        // Hash new password
        if err := currentUser.SetPassword(req.NewPassword); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to hash new password", err)
                return
        }

        // Update password in repository
        if err := h.userRepo.UpdatePassword(user.ID, currentUser.PasswordHash); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to update password", err)
                return
        }

        h.logger.Info("Password changed", "user_id", user.ID)
        c.JSON(http.StatusOK, gin.H{
                "message": "Password changed successfully",
        })
}

// GenerateAPIKey generates a new API key for the current user
func (h *AuthHandler) GenerateAPIKey(c *gin.Context) {
        user, exists := middleware.GetCurrentUser(c)
        if !exists {
                h.handleError(c, "UNAUTHORIZED", "Authentication required", nil)
                return
        }

        var req models.APIKeyRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                // If no body provided, use empty description
                req.Description = ""
        } else {
                if err := h.validator.Struct(req); err != nil {
                        h.handleValidationError(c, err)
                        return
                }
        }

        // Generate API key
        apiKey, err := h.userRepo.GenerateAPIKey(user.ID)
        if err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to generate API key", err)
                return
        }

        h.logger.Info("API key generated", "user_id", user.ID)

        response := models.APIKeyResponse{
                APIKey:      apiKey,
                Description: req.Description,
                CreatedAt:   time.Now().UTC(),
                User:        *user,
        }

        c.JSON(http.StatusCreated, response)
}

// RevokeAPIKey revokes the current user's API key
func (h *AuthHandler) RevokeAPIKey(c *gin.Context) {
        user, exists := middleware.GetCurrentUser(c)
        if !exists {
                h.handleError(c, "UNAUTHORIZED", "Authentication required", nil)
                return
        }

        if err := h.userRepo.RevokeAPIKey(user.ID); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to revoke API key", err)
                return
        }

        h.logger.Info("API key revoked", "user_id", user.ID)
        c.JSON(http.StatusOK, gin.H{
                "message": "API key revoked successfully",
        })
}

// GetUsers returns a list of users (admin only)
func (h *AuthHandler) GetUsers(c *gin.Context) {
        // Parse query parameters
        limitStr := c.DefaultQuery("limit", "20")
        offsetStr := c.DefaultQuery("offset", "0")
        role := c.Query("role")
        search := c.Query("search")

        limit, err := strconv.Atoi(limitStr)
        if err != nil || limit < 1 || limit > 100 {
                limit = 20
        }

        offset, err := strconv.Atoi(offsetStr)
        if err != nil || offset < 0 {
                offset = 0
        }

        var users []*models.User
        var total int

        // Handle different query types
        if search != "" {
                users, total, err = h.userRepo.SearchUsers(search, limit, offset)
        } else if role != "" {
                userRole := models.UserRole(role)
                users, total, err = h.userRepo.GetUsersByRole(userRole, limit, offset)
        } else {
                users, total, err = h.userRepo.ListUsers(limit, offset)
        }

        if err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to get users", err)
                return
        }

        response := models.UserListResponse{
                Users:  make([]models.User, len(users)),
                Total:  total,
                Limit:  limit,
                Offset: offset,
        }

        // Convert to non-pointer slice and remove sensitive info
        for i, user := range users {
                response.Users[i] = *user
                response.Users[i].PasswordHash = "" // Never expose password hash
                response.Users[i].APIKey = ""       // Never expose API key
        }

        c.JSON(http.StatusOK, response)
}

// CreateUser creates a new user (admin only)
func (h *AuthHandler) CreateUser(c *gin.Context) {
        var req models.UserCreateRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }

        // Generate user ID
        userID, err := generateUserID()
        if err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to generate user ID", err)
                return
        }

        // Create user
        user := &models.User{
                ID:         userID,
                Email:      req.Email,
                Username:   req.Username,
                Role:       req.Role,
                Active:     true,
                FirstName:  req.FirstName,
                LastName:   req.LastName,
                Department: req.Department,
                Metadata:   req.Metadata,
        }

        // Hash password
        if err := user.SetPassword(req.Password); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to hash password", err)
                return
        }

        // Create in repository
        if err := h.userRepo.CreateUser(user); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to create user", err)
                return
        }

        currentUser, _ := middleware.GetCurrentUser(c)
        h.logger.Info("User created by admin", 
                "created_user_id", user.ID,
                "created_by", currentUser.ID,
                "role", user.Role,
        )

        // Return without sensitive information
        user.PasswordHash = ""
        c.JSON(http.StatusCreated, user)
}

// UpdateUserRole updates a user's role (admin only)
func (h *AuthHandler) UpdateUserRole(c *gin.Context) {
        userID := c.Param("id")
        
        var req struct {
                Role models.UserRole `json:"role" validate:"required,oneof=admin manager user readonly"`
        }
        
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }
        
        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }
        
        // Get user
        user, err := h.userRepo.GetUserByID(userID)
        if err != nil {
                if err == storage.ErrUserNotFound {
                        h.handleError(c, "USER_NOT_FOUND", "User not found", err)
                        return
                }
                h.handleError(c, "INTERNAL_ERROR", "Failed to get user", err)
                return
        }
        
        // Update role
        user.Role = req.Role
        
        if err := h.userRepo.UpdateUser(user); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to update user role", err)
                return
        }
        
        currentUser, _ := middleware.GetCurrentUser(c)
        h.logger.Info("User role updated", 
                "target_user_id", userID,
                "updated_by", currentUser.ID,
                "new_role", req.Role,
        )
        
        c.JSON(http.StatusOK, gin.H{
                "message": "User role updated successfully",
                "user_id": userID,
                "new_role": req.Role,
        })
}

// DeactivateUser deactivates a user account (admin only)
func (h *AuthHandler) DeactivateUser(c *gin.Context) {
        userID := c.Param("id")
        
        if err := h.userRepo.DeactivateUser(userID); err != nil {
                if err == storage.ErrUserNotFound {
                        h.handleError(c, "USER_NOT_FOUND", "User not found", err)
                        return
                }
                h.handleError(c, "INTERNAL_ERROR", "Failed to deactivate user", err)
                return
        }
        
        currentUser, _ := middleware.GetCurrentUser(c)
        h.logger.Info("User deactivated", 
                "target_user_id", userID,
                "deactivated_by", currentUser.ID,
        )
        
        c.JSON(http.StatusOK, gin.H{
                "message": "User deactivated successfully",
        })
}

// Error handling helpers
func (h *AuthHandler) handleValidationError(c *gin.Context, err error) {
        errorResponse := &errors.ErrorResponse{
                Code:    "VALIDATION_ERROR",
                Message: "Validation failed",
                Details: map[string]interface{}{
                        "validation_errors": err.Error(),
                },
                TraceID: c.GetString("trace_id"),
        }

        h.logger.Error("Validation error", "trace_id", c.GetString("trace_id"), "error", err)
        c.JSON(http.StatusBadRequest, errorResponse)
}

func (h *AuthHandler) handleError(c *gin.Context, code, message string, err error) {
        errorResponse := &errors.ErrorResponse{
                Code:    code,
                Message: message,
                TraceID: c.GetString("trace_id"),
        }

        var statusCode int
        switch code {
        case "UNAUTHORIZED", "INVALID_CREDENTIALS", "INVALID_TOKEN":
                statusCode = http.StatusUnauthorized
        case "USER_NOT_FOUND":
                statusCode = http.StatusNotFound
        case "USER_ALREADY_EXISTS":
                statusCode = http.StatusConflict
        default:
                statusCode = http.StatusInternalServerError
        }

        if err != nil {
                h.logger.Error("Request error", "trace_id", c.GetString("trace_id"), "error_code", code, "message", message, "error", err)
        } else {
                h.logger.Warn("Request error", "trace_id", c.GetString("trace_id"), "error_code", code, "message", message)
        }

        c.JSON(statusCode, errorResponse)
}

// GetUserByID returns a single user by ID (admin only)
func (h *AuthHandler) GetUserByID(c *gin.Context) {
        userID := c.Param("id")
        
        user, err := h.userRepo.GetUserByID(userID)
        if err != nil {
                if err == storage.ErrUserNotFound {
                        h.handleError(c, "USER_NOT_FOUND", "User not found", err)
                        return
                }
                h.handleError(c, "INTERNAL_ERROR", "Failed to get user", err)
                return
        }
        
        // Remove sensitive information
        user.PasswordHash = ""
        user.APIKey = ""
        
        c.JSON(http.StatusOK, user)
}

// UpdateUser updates user information (admin only)
func (h *AuthHandler) UpdateUser(c *gin.Context) {
        userID := c.Param("id")
        
        var req models.UserUpdateRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleValidationError(c, err)
                return
        }
        
        if err := h.validator.Struct(req); err != nil {
                h.handleValidationError(c, err)
                return
        }
        
        // Get existing user
        user, err := h.userRepo.GetUserByID(userID)
        if err != nil {
                if err == storage.ErrUserNotFound {
                        h.handleError(c, "USER_NOT_FOUND", "User not found", err)
                        return
                }
                h.handleError(c, "INTERNAL_ERROR", "Failed to get user", err)
                return
        }
        
        // Update fields
        if req.Email != nil {
                user.Email = *req.Email
        }
        if req.Username != nil {
                user.Username = *req.Username
        }
        if req.Role != nil {
                user.Role = *req.Role
        }
        if req.Active != nil {
                user.Active = *req.Active
        }
        if req.FirstName != nil {
                user.FirstName = *req.FirstName
        }
        if req.LastName != nil {
                user.LastName = *req.LastName
        }
        if req.Department != nil {
                user.Department = *req.Department
        }
        if req.Metadata != nil {
                user.Metadata = req.Metadata
        }
        
        // Update in repository
        if err := h.userRepo.UpdateUser(user); err != nil {
                h.handleError(c, "INTERNAL_ERROR", "Failed to update user", err)
                return
        }
        
        currentUser, _ := middleware.GetCurrentUser(c)
        h.logger.Info("User updated by admin", 
                "target_user_id", userID,
                "updated_by", currentUser.ID,
        )
        
        // Remove sensitive information before returning
        user.PasswordHash = ""
        user.APIKey = ""
        
        c.JSON(http.StatusOK, user)
}

// generateUserID generates a unique user ID
func generateUserID() (string, error) {
        bytes := make([]byte, 16)
        _, err := rand.Read(bytes)
        if err != nil {
                return "", err
        }
        return "user_" + hex.EncodeToString(bytes), nil
}