package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/yourorg/coopers-mvp/internal/models"
	"github.com/yourorg/coopers-mvp/internal/storage"
	"github.com/yourorg/coopers-mvp/pkg/errors"
	"github.com/yourorg/coopers-mvp/pkg/logger"
	"github.com/yourorg/coopers-mvp/pkg/metrics"
)

// AllocationService handles resource allocation business logic
type AllocationService struct {
	repo           storage.Repository
	logger         *logger.Logger
	analyzerService *AnalysisService
}

// ListOptions defines options for listing allocations
type ListOptions struct {
	Limit      int
	Offset     int
	Status     string
	ResourceID string
}

// NewAllocationService creates a new allocation service
func NewAllocationService(repo storage.Repository, logger *logger.Logger) *AllocationService {
	return &AllocationService{
		repo:   repo,
		logger: logger,
	}
}

// SetAnalyzerService sets the analyzer service (for circular dependency resolution)
func (s *AllocationService) SetAnalyzerService(analyzer *AnalysisService) {
	s.analyzerService = analyzer
}

// AllocateResource allocates a resource based on the request
func (s *AllocationService) AllocateResource(ctx context.Context, req *models.AllocationRequest) (*models.Allocation, error) {
	timer := prometheus.NewTimer(metrics.AllocationDuration.WithLabelValues(""))
	defer timer.ObserveDuration()
	
	// Validate request
	if err := s.validateAllocation(req); err != nil {
		s.logger.Error("Allocation validation failed", "error", err)
		return nil, &errors.AppError{
			Code:    errors.ErrCodeValidation,
			Message: "Invalid allocation request",
			Details: map[string]interface{}{"validation_errors": err.Error()},
		}
	}
	
	// Check resource availability
	resource, err := s.repo.GetResource(ctx, req.ResourceID)
	if err != nil {
		return nil, err
	}
	
	if resource.Status != string(models.ResourceStatusAvailable) {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeConflict,
			Message: "Resource not available for allocation",
			Details: map[string]interface{}{
				"resource_id":     req.ResourceID,
				"current_status":  resource.Status,
				"required_status": string(models.ResourceStatusAvailable),
			},
		}
	}
	
	// Check if requested amount exceeds resource capacity
	if req.Amount > resource.Capacity {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeValidation,
			Message: "Requested amount exceeds resource capacity",
			Details: map[string]interface{}{
				"requested_amount": req.Amount,
				"resource_capacity": resource.Capacity,
				"resource_unit":    resource.Unit,
			},
		}
	}
	
	// Check for conflicting allocations
	if err := s.checkAllocationConflicts(ctx, req); err != nil {
		return nil, err
	}
	
	// Generate unique ID for allocation
	allocationID := s.generateAllocationID()
	
	// Create allocation
	allocation := models.NewAllocation(allocationID, req)
	
	createdAllocation, err := s.repo.CreateAllocation(ctx, allocation)
	if err != nil {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeInternal,
			Message: "Failed to create allocation",
			Details: map[string]interface{}{"error": err.Error()},
		}
	}
	
	// Update resource status if allocation is active
	if createdAllocation.IsActive() {
		resource.SetStatus(models.ResourceStatusAllocated)
		if _, err := s.repo.UpdateResource(ctx, resource); err != nil {
			s.logger.Error("Failed to update resource status", "error", err, "resource_id", resource.ID)
		}
	}
	
	s.logger.Info("Resource allocated successfully",
		"allocation_id", createdAllocation.ID,
		"resource_id", req.ResourceID,
		"amount", req.Amount,
		"start_time", req.StartTime,
		"end_time", req.EndTime,
	)
	
	// Update metrics
	metrics.RequestsTotal.WithLabelValues("POST", "/allocations", "201").Inc()
	
	return createdAllocation, nil
}

// GetAllocation retrieves an allocation by ID
func (s *AllocationService) GetAllocation(ctx context.Context, id string) (*models.Allocation, error) {
	allocation, err := s.repo.GetAllocation(ctx, id)
	if err != nil {
		return nil, err
	}
	
	// Update status if allocation has expired
	if allocation.IsExpired() && allocation.Status != string(models.AllocationStatusCompleted) {
		allocation.SetStatus(models.AllocationStatusCompleted)
		if _, err := s.repo.UpdateAllocation(ctx, allocation); err != nil {
			s.logger.Error("Failed to update expired allocation", "error", err, "allocation_id", id)
		}
		
		// Release the resource
		if err := s.releaseResourceFromAllocation(ctx, allocation); err != nil {
			s.logger.Error("Failed to release resource from expired allocation", "error", err, "allocation_id", id)
		}
	}
	
	return allocation, nil
}

// ListAllocations lists allocations with filtering options
func (s *AllocationService) ListAllocations(ctx context.Context, opts ListOptions) ([]*models.Allocation, error) {
	storageOpts := storage.ListOptions{
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
	
	if opts.Status != "" || opts.ResourceID != "" {
		storageOpts.Filters = make(map[string]interface{})
		if opts.Status != "" {
			storageOpts.Filters["status"] = opts.Status
		}
		if opts.ResourceID != "" {
			storageOpts.Filters["resource_id"] = opts.ResourceID
		}
	}
	
	allocations, err := s.repo.ListAllocations(ctx, storageOpts)
	if err != nil {
		return nil, err
	}
	
	// Update expired allocations
	for _, allocation := range allocations {
		if allocation.IsExpired() && allocation.Status != string(models.AllocationStatusCompleted) {
			allocation.SetStatus(models.AllocationStatusCompleted)
			if _, err := s.repo.UpdateAllocation(ctx, allocation); err != nil {
				s.logger.Error("Failed to update expired allocation", "error", err, "allocation_id", allocation.ID)
			}
		}
	}
	
	return allocations, nil
}

// ReleaseAllocation releases an allocation and makes the resource available
func (s *AllocationService) ReleaseAllocation(ctx context.Context, id string) error {
	allocation, err := s.repo.GetAllocation(ctx, id)
	if err != nil {
		return err
	}
	
	if allocation.Status == string(models.AllocationStatusCompleted) {
		return &errors.AppError{
			Code:    errors.ErrCodeConflict,
			Message: "Allocation is already completed",
			Details: map[string]interface{}{"allocation_id": id},
		}
	}
	
	// Release allocation
	allocation.Release()
	if _, err := s.repo.UpdateAllocation(ctx, allocation); err != nil {
		return &errors.AppError{
			Code:    errors.ErrCodeInternal,
			Message: "Failed to release allocation",
			Details: map[string]interface{}{"error": err.Error()},
		}
	}
	
	// Release the resource
	if err := s.releaseResourceFromAllocation(ctx, allocation); err != nil {
		s.logger.Error("Failed to release resource", "error", err, "allocation_id", id)
		return err
	}
	
	s.logger.Info("Allocation released successfully", "allocation_id", id)
	return nil
}

// TriggerAnalysis triggers system analysis
func (s *AllocationService) TriggerAnalysis(ctx context.Context) error {
	if s.analyzerService == nil {
		return &errors.AppError{
			Code:    errors.ErrCodeInternal,
			Message: "Analysis service not available",
		}
	}
	
	// Collect system metrics
	systemMetrics := s.collectSystemMetrics(ctx)
	
	return s.analyzerService.GenerateAnalysis(ctx, systemMetrics)
}

// validateAllocation validates allocation request
func (s *AllocationService) validateAllocation(req *models.AllocationRequest) error {
	// Basic validation is handled by struct tags, additional business logic here
	
	// Check priority bounds
	if req.Priority < 1 || req.Priority > 10 {
		return fmt.Errorf("priority must be between 1 and 10")
	}
	
	// Validate time window
	if err := req.ValidateAllocationWindow(); err != nil {
		return err
	}
	
	return nil
}

// checkAllocationConflicts checks for conflicting allocations
func (s *AllocationService) checkAllocationConflicts(ctx context.Context, req *models.AllocationRequest) error {
	// Get existing allocations for the resource
	allocations, err := s.repo.ListAllocations(ctx, storage.ListOptions{
		Filters: map[string]interface{}{
			"resource_id": req.ResourceID,
			"status":      string(models.AllocationStatusActive),
		},
	})
	if err != nil {
		return err
	}
	
	// Check for time overlaps
	for _, allocation := range allocations {
		if s.hasTimeOverlap(req.StartTime, req.EndTime, allocation.StartTime, allocation.EndTime) {
			return &errors.AppError{
				Code:    errors.ErrCodeConflict,
				Message: "Allocation conflicts with existing allocation",
				Details: map[string]interface{}{
					"conflicting_allocation_id": allocation.ID,
					"existing_start":           allocation.StartTime,
					"existing_end":             allocation.EndTime,
					"requested_start":          req.StartTime,
					"requested_end":            req.EndTime,
				},
			}
		}
	}
	
	return nil
}

// hasTimeOverlap checks if two time ranges overlap
func (s *AllocationService) hasTimeOverlap(start1, end1, start2, end2 time.Time) bool {
	return start1.Before(end2) && end1.After(start2)
}

// releaseResourceFromAllocation releases a resource from an allocation
func (s *AllocationService) releaseResourceFromAllocation(ctx context.Context, allocation *models.Allocation) error {
	resource, err := s.repo.GetResource(ctx, allocation.ResourceID)
	if err != nil {
		return err
	}
	
	resource.SetStatus(models.ResourceStatusAvailable)
	if _, err := s.repo.UpdateResource(ctx, resource); err != nil {
		return err
	}
	
	return nil
}

// generateAllocationID generates a unique allocation ID
func (s *AllocationService) generateAllocationID() string {
	return "alloc-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

// collectSystemMetrics collects current system metrics
func (s *AllocationService) collectSystemMetrics(ctx context.Context) map[string]interface{} {
	resources, _ := s.repo.ListResources(ctx, storage.ListOptions{})
	allocations, _ := s.repo.ListAllocations(ctx, storage.ListOptions{})
	
	resourceStats := make(map[string]int)
	allocationStats := make(map[string]int)
	resourceTypeStats := make(map[string]int)
	
	for _, resource := range resources {
		resourceStats[resource.Status]++
		resourceTypeStats[resource.Type]++
	}
	
	for _, allocation := range allocations {
		allocationStats[allocation.Status]++
	}
	
	return map[string]interface{}{
		"timestamp":           time.Now().Unix(),
		"total_resources":     len(resources),
		"total_allocations":   len(allocations),
		"resource_stats":      resourceStats,
		"allocation_stats":    allocationStats,
		"resource_type_stats": resourceTypeStats,
	}
}
