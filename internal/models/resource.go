package models

import (
	"time"
)

// Resource represents a system resource that can be allocated
type Resource struct {
	ID        string    `json:"id" validate:"required,alphanum,min=3,max=50"`
	Name      string    `json:"name" validate:"required,hostname"`
	Type      string    `json:"type" validate:"required,oneof=cpu memory storage network"`
	Capacity  float64   `json:"capacity" validate:"required,min=0.1"`
	Unit      string    `json:"unit" validate:"required"`
	Status    string    `json:"status" validate:"required,oneof=available allocated maintenance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ResourceType defines the type of resource
type ResourceType string

const (
	ResourceTypeCPU     ResourceType = "cpu"
	ResourceTypeMemory  ResourceType = "memory"
	ResourceTypeStorage ResourceType = "storage"
	ResourceTypeNetwork ResourceType = "network"
)

// ResourceStatus defines the status of a resource
type ResourceStatus string

const (
	ResourceStatusAvailable   ResourceStatus = "available"
	ResourceStatusAllocated   ResourceStatus = "allocated"
	ResourceStatusMaintenance ResourceStatus = "maintenance"
)

// ValidateResourceConstraints validates resource-specific constraints
func (r *Resource) ValidateResourceConstraints() error {
	switch ResourceType(r.Type) {
	case ResourceTypeCPU:
		if r.Capacity < 0.1 || r.Capacity > 64 {
			return NewValidationError("CPU capacity must be between 0.1 and 64 cores")
		}
		if r.Unit != "cores" {
			return NewValidationError("CPU unit must be 'cores'")
		}
	case ResourceTypeMemory:
		if r.Capacity < 128 || r.Capacity > 524288 { // 128MB to 512GB in MB
			return NewValidationError("Memory capacity must be between 128MB and 512GB")
		}
		if r.Unit != "MB" && r.Unit != "GB" {
			return NewValidationError("Memory unit must be 'MB' or 'GB'")
		}
	case ResourceTypeStorage:
		if r.Capacity < 1 {
			return NewValidationError("Storage capacity must be greater than 0")
		}
		if r.Unit != "GB" && r.Unit != "TB" {
			return NewValidationError("Storage unit must be 'GB' or 'TB'")
		}
	case ResourceTypeNetwork:
		if r.Capacity < 1 {
			return NewValidationError("Network capacity must be greater than 0")
		}
		if r.Unit != "Mbps" && r.Unit != "Gbps" {
			return NewValidationError("Network unit must be 'Mbps' or 'Gbps'")
		}
	}
	return nil
}

// NewResource creates a new resource with timestamps
func NewResource(id, name, resourceType string, capacity float64, unit string) *Resource {
	now := time.Now()
	return &Resource{
		ID:        id,
		Name:      name,
		Type:      resourceType,
		Capacity:  capacity,
		Unit:      unit,
		Status:    string(ResourceStatusAvailable),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Update updates the resource fields and timestamp
func (r *Resource) Update(name string, capacity float64, unit string) {
	r.Name = name
	r.Capacity = capacity
	r.Unit = unit
	r.UpdatedAt = time.Now()
}

// SetStatus updates the resource status
func (r *Resource) SetStatus(status ResourceStatus) {
	r.Status = string(status)
	r.UpdatedAt = time.Now()
}
