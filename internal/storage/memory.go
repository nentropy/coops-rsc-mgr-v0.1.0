package storage

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yourorg/coopers-mvp/internal/models"
	"github.com/yourorg/coopers-mvp/pkg/errors"
	"github.com/yourorg/coopers-mvp/pkg/logger"
)

// MemoryRepository implements Repository interface using in-memory storage
type MemoryRepository struct {
	resources   map[string]*models.Resource
	allocations map[string]*models.Allocation
	mutex       sync.RWMutex
	logger      *logger.Logger
}

// NewMemoryRepository creates a new in-memory repository
func NewMemoryRepository(logger *logger.Logger) *MemoryRepository {
	return &MemoryRepository{
		resources:   make(map[string]*models.Resource),
		allocations: make(map[string]*models.Allocation),
		logger:      logger,
	}
}

// Resource operations

// CreateResource creates a new resource
func (r *MemoryRepository) CreateResource(ctx context.Context, resource *models.Resource) (*models.Resource, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	// Check if resource already exists
	if _, exists := r.resources[resource.ID]; exists {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeConflict,
			Message: "Resource already exists",
			Details: map[string]interface{}{"resource_id": resource.ID},
		}
	}
	
	// Set timestamps
	now := time.Now()
	resource.CreatedAt = now
	resource.UpdatedAt = now
	
	// Store resource
	r.resources[resource.ID] = resource
	
	r.logger.Debug("Resource created in memory storage", "resource_id", resource.ID)
	return resource, nil
}

// GetResource retrieves a resource by ID
func (r *MemoryRepository) GetResource(ctx context.Context, id string) (*models.Resource, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	
	resource, exists := r.resources[id]
	if !exists {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeNotFound,
			Message: "Resource not found",
			Details: map[string]interface{}{"resource_id": id},
		}
	}
	
	return resource, nil
}

// UpdateResource updates an existing resource
func (r *MemoryRepository) UpdateResource(ctx context.Context, resource *models.Resource) (*models.Resource, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	// Check if resource exists
	existing, exists := r.resources[resource.ID]
	if !exists {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeNotFound,
			Message: "Resource not found",
			Details: map[string]interface{}{"resource_id": resource.ID},
		}
	}
	
	// Preserve creation time
	resource.CreatedAt = existing.CreatedAt
	resource.UpdatedAt = time.Now()
	
	// Update resource
	r.resources[resource.ID] = resource
	
	r.logger.Debug("Resource updated in memory storage", "resource_id", resource.ID)
	return resource, nil
}

// DeleteResource deletes a resource
func (r *MemoryRepository) DeleteResource(ctx context.Context, id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	// Check if resource exists
	if _, exists := r.resources[id]; !exists {
		return &errors.AppError{
			Code:    errors.ErrCodeNotFound,
			Message: "Resource not found",
			Details: map[string]interface{}{"resource_id": id},
		}
	}
	
	// Check if resource has active allocations
	for _, allocation := range r.allocations {
		if allocation.ResourceID == id && 
		   (allocation.Status == string(models.AllocationStatusActive) || 
		    allocation.Status == string(models.AllocationStatusPending)) {
			return &errors.AppError{
				Code:    errors.ErrCodeConflict,
				Message: "Cannot delete resource with active allocations",
				Details: map[string]interface{}{
					"resource_id":    id,
					"allocation_id":  allocation.ID,
					"allocation_status": allocation.Status,
				},
			}
		}
	}
	
	delete(r.resources, id)
	
	r.logger.Debug("Resource deleted from memory storage", "resource_id", id)
	return nil
}

// ListResources lists resources with filtering and pagination
func (r *MemoryRepository) ListResources(ctx context.Context, opts ListOptions) ([]*models.Resource, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	
	var resources []*models.Resource
	
	// Convert map to slice and apply filters
	for _, resource := range r.resources {
		if r.matchesFilters(resource, opts.Filters) {
			resources = append(resources, resource)
		}
	}
	
	// Sort by creation time (newest first)
	sort.Slice(resources, func(i, j int) bool {
		return resources[i].CreatedAt.After(resources[j].CreatedAt)
	})
	
	// Apply pagination
	return r.applyPagination(resources, opts.Limit, opts.Offset), nil
}

// Allocation operations

// CreateAllocation creates a new allocation
func (r *MemoryRepository) CreateAllocation(ctx context.Context, allocation *models.Allocation) (*models.Allocation, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	// Check if allocation already exists
	if _, exists := r.allocations[allocation.ID]; exists {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeConflict,
			Message: "Allocation already exists",
			Details: map[string]interface{}{"allocation_id": allocation.ID},
		}
	}
	
	// Verify resource exists
	if _, exists := r.resources[allocation.ResourceID]; !exists {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeValidation,
			Message: "Referenced resource does not exist",
			Details: map[string]interface{}{"resource_id": allocation.ResourceID},
		}
	}
	
	// Set timestamps
	now := time.Now()
	allocation.CreatedAt = now
	allocation.UpdatedAt = now
	
	// Store allocation
	r.allocations[allocation.ID] = allocation
	
	r.logger.Debug("Allocation created in memory storage", "allocation_id", allocation.ID)
	return allocation, nil
}

// GetAllocation retrieves an allocation by ID
func (r *MemoryRepository) GetAllocation(ctx context.Context, id string) (*models.Allocation, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	
	allocation, exists := r.allocations[id]
	if !exists {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeNotFound,
			Message: "Allocation not found",
			Details: map[string]interface{}{"allocation_id": id},
		}
	}
	
	return allocation, nil
}

// UpdateAllocation updates an existing allocation
func (r *MemoryRepository) UpdateAllocation(ctx context.Context, allocation *models.Allocation) (*models.Allocation, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	// Check if allocation exists
	existing, exists := r.allocations[allocation.ID]
	if !exists {
		return nil, &errors.AppError{
			Code:    errors.ErrCodeNotFound,
			Message: "Allocation not found",
			Details: map[string]interface{}{"allocation_id": allocation.ID},
		}
	}
	
	// Preserve creation time
	allocation.CreatedAt = existing.CreatedAt
	allocation.UpdatedAt = time.Now()
	
	// Update allocation
	r.allocations[allocation.ID] = allocation
	
	r.logger.Debug("Allocation updated in memory storage", "allocation_id", allocation.ID)
	return allocation, nil
}

// DeleteAllocation deletes an allocation
func (r *MemoryRepository) DeleteAllocation(ctx context.Context, id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	// Check if allocation exists
	if _, exists := r.allocations[id]; !exists {
		return &errors.AppError{
			Code:    errors.ErrCodeNotFound,
			Message: "Allocation not found",
			Details: map[string]interface{}{"allocation_id": id},
		}
	}
	
	delete(r.allocations, id)
	
	r.logger.Debug("Allocation deleted from memory storage", "allocation_id", id)
	return nil
}

// ListAllocations lists allocations with filtering and pagination
func (r *MemoryRepository) ListAllocations(ctx context.Context, opts ListOptions) ([]*models.Allocation, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	
	var allocations []*models.Allocation
	
	// Convert map to slice and apply filters
	for _, allocation := range r.allocations {
		if r.matchesAllocationFilters(allocation, opts.Filters) {
			allocations = append(allocations, allocation)
		}
	}
	
	// Sort by creation time (newest first)
	sort.Slice(allocations, func(i, j int) bool {
		return allocations[i].CreatedAt.After(allocations[j].CreatedAt)
	})
	
	// Apply pagination
	return r.applyAllocationPagination(allocations, opts.Limit, opts.Offset), nil
}

// Helper methods

// matchesFilters checks if a resource matches the given filters
func (r *MemoryRepository) matchesFilters(resource *models.Resource, filters map[string]interface{}) bool {
	if filters == nil {
		return true
	}
	
	for key, value := range filters {
		switch key {
		case "type":
			if resource.Type != fmt.Sprintf("%v", value) {
				return false
			}
		case "status":
			if resource.Status != fmt.Sprintf("%v", value) {
				return false
			}
		case "name":
			if !strings.Contains(strings.ToLower(resource.Name), strings.ToLower(fmt.Sprintf("%v", value))) {
				return false
			}
		}
	}
	
	return true
}

// matchesAllocationFilters checks if an allocation matches the given filters
func (r *MemoryRepository) matchesAllocationFilters(allocation *models.Allocation, filters map[string]interface{}) bool {
	if filters == nil {
		return true
	}
	
	for key, value := range filters {
		switch key {
		case "status":
			if allocation.Status != fmt.Sprintf("%v", value) {
				return false
			}
		case "resource_id":
			if allocation.ResourceID != fmt.Sprintf("%v", value) {
				return false
			}
		case "allocated_by":
			if !strings.Contains(strings.ToLower(allocation.AllocatedBy), strings.ToLower(fmt.Sprintf("%v", value))) {
				return false
			}
		}
	}
	
	return true
}

// applyPagination applies pagination to a slice of resources
func (r *MemoryRepository) applyPagination(resources []*models.Resource, limit, offset int) []*models.Resource {
	if offset >= len(resources) {
		return []*models.Resource{}
	}
	
	end := len(resources)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	
	return resources[offset:end]
}

// applyAllocationPagination applies pagination to a slice of allocations
func (r *MemoryRepository) applyAllocationPagination(allocations []*models.Allocation, limit, offset int) []*models.Allocation {
	if offset >= len(allocations) {
		return []*models.Allocation{}
	}
	
	end := len(allocations)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	
	return allocations[offset:end]
}

// GetStats returns repository statistics
func (r *MemoryRepository) GetStats(ctx context.Context) (map[string]interface{}, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	
	resourceStats := make(map[string]int)
	allocationStats := make(map[string]int)
	
	for _, resource := range r.resources {
		resourceStats[resource.Status]++
	}
	
	for _, allocation := range r.allocations {
		allocationStats[allocation.Status]++
	}
	
	return map[string]interface{}{
		"total_resources":     len(r.resources),
		"total_allocations":   len(r.allocations),
		"resource_stats":      resourceStats,
		"allocation_stats":    allocationStats,
		"timestamp":           time.Now(),
	}, nil
}
