package models

import (
	"time"
)

// AllocationRequest represents a request to allocate a resource
type AllocationRequest struct {
	ResourceID  string    `json:"resource_id" validate:"required"`
	Amount      float64   `json:"amount" validate:"required,min=0.1"`
	StartTime   time.Time `json:"start_time" validate:"required"`
	EndTime     time.Time `json:"end_time" validate:"required,gtfield=StartTime"`
	Priority    int       `json:"priority" validate:"min=1,max=10"`
	RequestedBy string    `json:"requested_by" validate:"required,email"`
	Purpose     string    `json:"purpose" validate:"max=500"`
}

// Allocation represents an allocated resource
type Allocation struct {
	ID         string    `json:"id"`
	ResourceID string    `json:"resource_id"`
	Amount     float64   `json:"amount"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Priority   int       `json:"priority"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Purpose    string    `json:"purpose"`
	AllocatedBy string   `json:"allocated_by"`
}

// AllocationStatus defines the status of an allocation
type AllocationStatus string

const (
	AllocationStatusPending   AllocationStatus = "pending"
	AllocationStatusActive    AllocationStatus = "active"
	AllocationStatusCompleted AllocationStatus = "completed"
	AllocationStatusCanceled  AllocationStatus = "canceled"
)

// ValidateAllocationWindow validates the allocation time window
func (ar *AllocationRequest) ValidateAllocationWindow() error {
	now := time.Now()
	
	// Start time should be in the future or within 5 minutes of now
	if ar.StartTime.Before(now.Add(-5 * time.Minute)) {
		return NewValidationError("Start time cannot be in the past")
	}
	
	// Maximum allocation duration is 24 hours
	duration := ar.EndTime.Sub(ar.StartTime)
	if duration > 24*time.Hour {
		return NewValidationError("Maximum allocation duration is 24 hours")
	}
	
	// Minimum allocation duration is 15 minutes
	if duration < 15*time.Minute {
		return NewValidationError("Minimum allocation duration is 15 minutes")
	}
	
	return nil
}

// NewAllocation creates a new allocation from a request
func NewAllocation(id string, req *AllocationRequest) *Allocation {
	now := time.Now()
	status := AllocationStatusPending
	
	// If start time is now or in the past, make it active
	if req.StartTime.Before(now) || req.StartTime.Equal(now) {
		status = AllocationStatusActive
	}
	
	return &Allocation{
		ID:          id,
		ResourceID:  req.ResourceID,
		Amount:      req.Amount,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Priority:    req.Priority,
		Status:      string(status),
		Purpose:     req.Purpose,
		AllocatedBy: req.RequestedBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// IsActive checks if the allocation is currently active
func (a *Allocation) IsActive() bool {
	now := time.Now()
	return a.Status == string(AllocationStatusActive) &&
		now.After(a.StartTime) &&
		now.Before(a.EndTime)
}

// IsExpired checks if the allocation has expired
func (a *Allocation) IsExpired() bool {
	return time.Now().After(a.EndTime)
}

// SetStatus updates the allocation status
func (a *Allocation) SetStatus(status AllocationStatus) {
	a.Status = string(status)
	a.UpdatedAt = time.Now()
}

// Release releases the allocation
func (a *Allocation) Release() {
	a.SetStatus(AllocationStatusCompleted)
}
