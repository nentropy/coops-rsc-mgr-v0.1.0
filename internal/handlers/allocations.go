package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/coopers-mvp/internal/models"
	"github.com/yourorg/coopers-mvp/internal/services"
	"github.com/yourorg/coopers-mvp/pkg/errors"
	"github.com/yourorg/coopers-mvp/pkg/logger"
)

// AllocationHandler handles allocation-related HTTP requests
type AllocationHandler struct {
	allocatorService *services.AllocationService
	logger           *logger.Logger
	validator        *models.Validator
}

// NewAllocationHandler creates a new allocation handler
func NewAllocationHandler(allocatorService *services.AllocationService, logger *logger.Logger) *AllocationHandler {
	return &AllocationHandler{
		allocatorService: allocatorService,
		logger:           logger,
		validator:        models.NewValidator(),
	}
}

// CreateAllocation handles POST /api/v1/allocations
func (h *AllocationHandler) CreateAllocation(c *gin.Context) {
	traceID := generateTraceID()
	c.Set("trace_id", traceID)
	
	var req models.AllocationRequest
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
	
	// Additional allocation-specific validation
	if err := req.ValidateAllocationWindow(); err != nil {
		h.handleValidationError(c, err, traceID)
		return
	}
	
	// Create allocation
	allocation, err := h.allocatorService.AllocateResource(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	
	h.logger.Info("Allocation created", 
		"allocation_id", allocation.ID,
		"resource_id", allocation.ResourceID,
		"amount", allocation.Amount,
		"trace_id", traceID,
	)
	
	c.JSON(http.StatusCreated, allocation)
}

// GetAllocation handles GET /api/v1/allocations/:id
func (h *AllocationHandler) GetAllocation(c *gin.Context) {
	traceID := generateTraceID()
	c.Set("trace_id", traceID)
	
	id := c.Param("id")
	if id == "" {
		h.handleError(c, &errors.AppError{
			Code:    errors.ErrCodeValidation,
			Message: "Allocation ID is required",
			TraceID: traceID,
		})
		return
	}
	
	allocation, err := h.allocatorService.GetAllocation(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	
	c.JSON(http.StatusOK, allocation)
}

// ListAllocations handles GET /api/v1/allocations
func (h *AllocationHandler) ListAllocations(c *gin.Context) {
	traceID := generateTraceID()
	c.Set("trace_id", traceID)
	
	// Parse query parameters
	opts := services.ListOptions{}
	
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
	
	if status := c.Query("status"); status != "" {
		opts.Status = status
	}
	
	if resourceID := c.Query("resource_id"); resourceID != "" {
		opts.ResourceID = resourceID
	}
	
	allocations, err := h.allocatorService.ListAllocations(c.Request.Context(), opts)
	if err != nil {
		h.handleError(c, err)
		return
	}
	
	response := map[string]interface{}{
		"allocations": allocations,
		"total":       len(allocations),
		"limit":       opts.Limit,
		"offset":      opts.Offset,
	}
	
	c.JSON(http.StatusOK, response)
}

// ReleaseAllocation handles PUT /api/v1/allocations/:id/release
func (h *AllocationHandler) ReleaseAllocation(c *gin.Context) {
	traceID := generateTraceID()
	c.Set("trace_id", traceID)
	
	id := c.Param("id")
	if id == "" {
		h.handleError(c, &errors.AppError{
			Code:    errors.ErrCodeValidation,
			Message: "Allocation ID is required",
			TraceID: traceID,
		})
		return
	}
	
	err := h.allocatorService.ReleaseAllocation(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	
	h.logger.Info("Allocation released", 
		"allocation_id", id,
		"trace_id", traceID,
	)
	
	c.JSON(http.StatusOK, map[string]string{
		"message": "Allocation released successfully",
		"id":      id,
	})
}

// TriggerAnalysis handles POST /api/v1/analysis
func (h *AllocationHandler) TriggerAnalysis(c *gin.Context) {
	traceID := generateTraceID()
	c.Set("trace_id", traceID)
	
	// Trigger analysis in background
	go func() {
		if err := h.allocatorService.TriggerAnalysis(c.Request.Context()); err != nil {
			h.logger.Error("Failed to trigger analysis", "error", err, "trace_id", traceID)
		}
	}()
	
	c.JSON(http.StatusAccepted, map[string]string{
		"message":  "Analysis triggered successfully",
		"trace_id": traceID,
	})
}

// handleError handles errors and sends appropriate HTTP responses
func (h *AllocationHandler) handleError(c *gin.Context, err error) {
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
func (h *AllocationHandler) handleValidationError(c *gin.Context, err error, traceID string) {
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
func (h *AllocationHandler) getStatusCode(code errors.ErrorCode) int {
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
