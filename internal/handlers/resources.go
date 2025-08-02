package handlers

import (
        "net/http"
        "strconv"
        "time"

        "github.com/gin-gonic/gin"
        "github.com/yourorg/coopers-mvp/internal/models"
        "github.com/yourorg/coopers-mvp/internal/storage"
        "github.com/yourorg/coopers-mvp/pkg/errors"
        "github.com/yourorg/coopers-mvp/pkg/logger"
)

// ResourceHandler handles resource-related HTTP requests
type ResourceHandler struct {
        repo      storage.Repository
        logger    *logger.Logger
        validator *models.Validator
}

// NewResourceHandler creates a new resource handler
func NewResourceHandler(repo storage.Repository, logger *logger.Logger) *ResourceHandler {
        return &ResourceHandler{
                repo:      repo,
                logger:    logger,
                validator: models.NewValidator(),
        }
}

// CreateResource handles POST /api/v1/resources
func (h *ResourceHandler) CreateResource(c *gin.Context) {
        traceID := generateTraceID()
        c.Set("trace_id", traceID)
        
        var req models.Resource
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleError(c, &errors.AppError{
                        Code:    errors.ErrCodeValidation,
                        Message: "Invalid JSON payload",
                        TraceID: traceID,
                })
                return
        }
        
        // Validate using struct tags
        if err := h.validator.Struct(&req); err != nil {
                h.handleValidationError(c, err, traceID)
                return
        }
        
        // Additional resource-specific validation
        if err := req.ValidateResourceConstraints(); err != nil {
                h.handleValidationError(c, err, traceID)
                return
        }
        
        // Create resource
        resource, err := h.repo.CreateResource(c.Request.Context(), &req)
        if err != nil {
                h.handleError(c, err)
                return
        }
        
        h.logger.Info("Resource created", 
                "resource_id", resource.ID,
                "resource_type", resource.Type,
                "trace_id", traceID,
        )
        
        c.JSON(http.StatusCreated, resource)
}

// GetResource handles GET /api/v1/resources/:id
func (h *ResourceHandler) GetResource(c *gin.Context) {
        traceID := generateTraceID()
        c.Set("trace_id", traceID)
        
        id := c.Param("id")
        if id == "" {
                h.handleError(c, &errors.AppError{
                        Code:    errors.ErrCodeValidation,
                        Message: "Resource ID is required",
                        TraceID: traceID,
                })
                return
        }
        
        resource, err := h.repo.GetResource(c.Request.Context(), id)
        if err != nil {
                h.handleError(c, err)
                return
        }
        
        c.JSON(http.StatusOK, resource)
}

// ListResources handles GET /api/v1/resources
func (h *ResourceHandler) ListResources(c *gin.Context) {
        traceID := generateTraceID()
        c.Set("trace_id", traceID)
        
        // Parse query parameters
        opts := storage.ListOptions{}
        
        if limit := c.Query("limit"); limit != "" {
                if l, err := strconv.Atoi(limit); err == nil && l > 0 {
                        opts.Limit = l
                }
        }
        
        if offset := c.Query("offset"); offset != "" {
                if o, err := strconv.Atoi(offset); err == nil && o >= 0 {
                        opts.Offset = o
                }
        }
        
        if resourceType := c.Query("type"); resourceType != "" {
                opts.Filters = map[string]interface{}{"type": resourceType}
        }
        
        if status := c.Query("status"); status != "" {
                if opts.Filters == nil {
                        opts.Filters = make(map[string]interface{})
                }
                opts.Filters["status"] = status
        }
        
        resources, err := h.repo.ListResources(c.Request.Context(), opts)
        if err != nil {
                h.handleError(c, err)
                return
        }
        
        response := map[string]interface{}{
                "resources": resources,
                "total":     len(resources),
                "limit":     opts.Limit,
                "offset":    opts.Offset,
        }
        
        c.JSON(http.StatusOK, response)
}

// UpdateResource handles PUT /api/v1/resources/:id
func (h *ResourceHandler) UpdateResource(c *gin.Context) {
        traceID := generateTraceID()
        c.Set("trace_id", traceID)
        
        id := c.Param("id")
        if id == "" {
                h.handleError(c, &errors.AppError{
                        Code:    errors.ErrCodeValidation,
                        Message: "Resource ID is required",
                        TraceID: traceID,
                })
                return
        }
        
        var req models.Resource
        if err := c.ShouldBindJSON(&req); err != nil {
                h.handleError(c, &errors.AppError{
                        Code:    errors.ErrCodeValidation,
                        Message: "Invalid JSON payload",
                        TraceID: traceID,
                })
                return
        }
        
        // Set the ID from URL parameter
        req.ID = id
        
        // Validate using struct tags
        if err := h.validator.Struct(&req); err != nil {
                h.handleValidationError(c, err, traceID)
                return
        }
        
        // Additional resource-specific validation
        if err := req.ValidateResourceConstraints(); err != nil {
                h.handleValidationError(c, err, traceID)
                return
        }
        
        resource, err := h.repo.UpdateResource(c.Request.Context(), &req)
        if err != nil {
                h.handleError(c, err)
                return
        }
        
        h.logger.Info("Resource updated", 
                "resource_id", resource.ID,
                "trace_id", traceID,
        )
        
        c.JSON(http.StatusOK, resource)
}

// DeleteResource handles DELETE /api/v1/resources/:id
func (h *ResourceHandler) DeleteResource(c *gin.Context) {
        traceID := generateTraceID()
        c.Set("trace_id", traceID)
        
        id := c.Param("id")
        if id == "" {
                h.handleError(c, &errors.AppError{
                        Code:    errors.ErrCodeValidation,
                        Message: "Resource ID is required",
                        TraceID: traceID,
                })
                return
        }
        
        err := h.repo.DeleteResource(c.Request.Context(), id)
        if err != nil {
                h.handleError(c, err)
                return
        }
        
        h.logger.Info("Resource deleted", 
                "resource_id", id,
                "trace_id", traceID,
        )
        
        c.JSON(http.StatusNoContent, nil)
}

// handleError handles errors and sends appropriate HTTP responses
func (h *ResourceHandler) handleError(c *gin.Context, err error) {
        appErr, ok := err.(*errors.AppError)
        if !ok {
                appErr = &errors.AppError{
                        Code:    errors.ErrCodeInternal,
                        Message: "Internal server error",
                        TraceID: c.GetString("trace_id"),
                }
        }
        
        statusCode := h.getStatusCode(appErr.Code)
        c.JSON(statusCode, appErr)
        
        h.logger.Error("Request error",
                "trace_id", appErr.TraceID,
                "error_code", string(appErr.Code),
                "message", appErr.Message,
        )
}

// handleValidationError handles validation errors specifically
func (h *ResourceHandler) handleValidationError(c *gin.Context, err error, traceID string) {
        appErr := &errors.AppError{
                Code:    errors.ErrCodeValidation,
                Message: err.Error(),
                TraceID: traceID,
        }
        
        c.JSON(http.StatusBadRequest, appErr)
        
        h.logger.Error("Validation error",
                "trace_id", traceID,
                "error", err.Error(),
        )
}

// getStatusCode maps error codes to HTTP status codes
func (h *ResourceHandler) getStatusCode(code errors.ErrorCode) int {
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

// generateTraceID generates a unique trace ID for request tracking
func generateTraceID() string {
        // Simple implementation - in production, use a proper UUID library
        return "trace-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
