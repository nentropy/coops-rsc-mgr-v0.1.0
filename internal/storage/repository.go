package storage

import (
	"context"

	"github.com/yourorg/coopres-mvp/internal/models"
)

// Repository defines the interface for data persistence operations
type Repository interface {
	// Resource operations
	CreateResource(ctx context.Context, resource *models.Resource) (*models.Resource, error)
	GetResource(ctx context.Context, id string) (*models.Resource, error)
	UpdateResource(ctx context.Context, resource *models.Resource) (*models.Resource, error)
	DeleteResource(ctx context.Context, id string) error
	ListResources(ctx context.Context, opts ListOptions) ([]*models.Resource, error)
	
	// Allocation operations
	CreateAllocation(ctx context.Context, allocation *models.Allocation) (*models.Allocation, error)
	GetAllocation(ctx context.Context, id string) (*models.Allocation, error)
	UpdateAllocation(ctx context.Context, allocation *models.Allocation) (*models.Allocation, error)
	DeleteAllocation(ctx context.Context, id string) error
	ListAllocations(ctx context.Context, opts ListOptions) ([]*models.Allocation, error)
	
	// Statistics
	GetStats(ctx context.Context) (map[string]interface{}, error)
}

// ListOptions defines options for listing operations
type ListOptions struct {
	Limit   int                    // Maximum number of items to return (0 = no limit)
	Offset  int                    // Number of items to skip
	Filters map[string]interface{} // Filters to apply
	OrderBy string                 // Field to order by
	OrderDesc bool                 // Order in descending order
}

// NewListOptions creates a new ListOptions with defaults
func NewListOptions() ListOptions {
	return ListOptions{
		Limit:     0,
		Offset:    0,
		Filters:   make(map[string]interface{}),
		OrderBy:   "created_at",
		OrderDesc: true,
	}
}

// WithLimit sets the limit for list operations
func (opts ListOptions) WithLimit(limit int) ListOptions {
	opts.Limit = limit
	return opts
}

// WithOffset sets the offset for list operations
func (opts ListOptions) WithOffset(offset int) ListOptions {
	opts.Offset = offset
	return opts
}

// WithFilter adds a filter to list operations
func (opts ListOptions) WithFilter(key string, value interface{}) ListOptions {
	if opts.Filters == nil {
		opts.Filters = make(map[string]interface{})
	}
	opts.Filters[key] = value
	return opts
}

// WithOrderBy sets the ordering for list operations
func (opts ListOptions) WithOrderBy(field string, desc bool) ListOptions {
	opts.OrderBy = field
	opts.OrderDesc = desc
	return opts
}
