package tests

import (
        "encoding/json"
        "testing"
        "time"
)

// Example Resource struct for testing demonstration
// In real project, this would be imported from internal/models
type Resource struct {
        ID       string            `json:"id"`
        Name     string            `json:"name"`
        Type     string            `json:"type"`
        Capacity ResourceCapacity  `json:"capacity"`
        Location string            `json:"location"`
        Status   string            `json:"status"`
        CreatedAt time.Time        `json:"created_at"`
        UpdatedAt time.Time        `json:"updated_at"`
}

type ResourceCapacity struct {
        CPU     int64 `json:"cpu"`
        Memory  int64 `json:"memory"`
        Storage int64 `json:"storage"`
        Network int64 `json:"network"`
}

// Resource statuses
const (
        StatusAvailable   = "available"
        StatusAllocated   = "allocated"
        StatusMaintenance = "maintenance"
        StatusOffline     = "offline"
)

// Resource types
const (
        ResourceTypeCompute = "compute"
        ResourceTypeStorage = "storage"
        ResourceTypeNetwork = "network"
)

// Validate checks if the resource is valid
func (r *Resource) Validate() bool {
        // Basic validation logic
        if r.Name == "" {
                return false
        }
        if r.Capacity.CPU <= 0 {
                return false
        }
        return true
}

// IsAvailable checks if resource is available
func (r *Resource) IsAvailable() bool {
        return r.Status == StatusAvailable
}

// TestResourceValidation tests the validation logic for Resource model
// This demonstrates basic struct validation testing
func TestResourceValidation(t *testing.T) {
        // Test cases using table-driven test pattern
        // This is a common Go testing pattern for testing multiple scenarios
        tests := []struct {
                name        string
                resource    *Resource
                expectValid bool
                description string
        }{
                {
                        name: "valid_resource",
                        resource: &Resource{
                                ID:   "resource-123",
                                Name: "Test Server",
                                Type: ResourceTypeCompute,
                                Capacity: ResourceCapacity{
                                        CPU:     8,
                                        Memory:  16384,
                                        Storage: 512000,
                                        Network: 1000,
                                },
                                Location:  "datacenter-1",
                                Status:    StatusAvailable,
                                CreatedAt: time.Now(),
                                UpdatedAt: time.Now(),
                        },
                        expectValid: true,
                        description: "A properly formed resource should pass validation",
                },
                {
                        name: "empty_name",
                        resource: &Resource{
                                ID:   "resource-123",
                                Name: "", // Empty name should fail validation
                                Type: ResourceTypeCompute,
                                Capacity: ResourceCapacity{
                                        CPU:     8,
                                        Memory:  16384,
                                        Storage: 512000,
                                        Network: 1000,
                                },
                                Location: "datacenter-1",
                                Status:   StatusAvailable,
                        },
                        expectValid: false,
                        description: "Resource with empty name should fail validation",
                },
                {
                        name: "invalid_cpu_capacity",
                        resource: &Resource{
                                ID:   "resource-123",
                                Name: "Test Server",
                                Type: ResourceTypeCompute,
                                Capacity: ResourceCapacity{
                                        CPU:     0, // Invalid CPU capacity
                                        Memory:  16384,
                                        Storage: 512000,
                                        Network: 1000,
                                },
                                Location: "datacenter-1",
                                Status:   StatusAvailable,
                        },
                        expectValid: false,
                        description: "Resource with zero CPU should fail validation",
                },
        }

        // Run each test case
        for _, tt := range tests {
                // t.Run creates a subtest - helps with debugging failed tests
                t.Run(tt.name, func(t *testing.T) {
                        // Act: Validate the resource
                        isValid := tt.resource.Validate()

                        // Assert: Check if the result matches expectations (manual assertion)
                        if tt.expectValid && !isValid {
                                t.Errorf("Expected resource to be valid, but validation failed: %s", tt.description)
                        } else if !tt.expectValid && isValid {
                                t.Errorf("Expected resource to be invalid, but validation passed: %s", tt.description)
                        }
                })
        }
}

// TestResourceIsAvailable tests the business logic method
// This shows how to test methods attached to structs
func TestResourceIsAvailable(t *testing.T) {
        // Arrange: Create test data
        // Using a helper function to create consistent test data
        resource := createTestResource()

        // Test different status values
        testCases := []struct {
                status    string
                available bool
        }{
                {StatusAvailable, true},
                {StatusAllocated, false},
                {StatusMaintenance, false},
                {StatusOffline, false},
        }

        for _, tc := range testCases {
                t.Run(tc.status, func(t *testing.T) {
                        // Arrange: Set the status
                        resource.Status = tc.status

                        // Act: Call the method we're testing
                        result := resource.IsAvailable()

                        // Assert: Verify the result (manual assertion)
                        if tc.available && !result {
                                t.Errorf("Resource with status %s should be available", tc.status)
                        } else if !tc.available && result {
                                t.Errorf("Resource with status %s should not be available", tc.status)
                        }
                })
        }
}

// TestResourceCapacityCalculations tests capacity-related calculations
// This demonstrates testing methods that perform calculations
func TestResourceCapacityCalculations(t *testing.T) {
        // Arrange: Create a resource with known capacity
        resource := &Resource{
                Capacity: ResourceCapacity{
                        CPU:     8,
                        Memory:  16384, // 16 GB
                        Storage: 512000, // 512 GB
                        Network: 1000,   // 1 Gbps
                },
        }

        // Test total capacity calculation (if such method exists)
        // Note: This is a hypothetical method for demonstration
        t.Run("total_memory_in_gb", func(t *testing.T) {
                // Act: Calculate memory in GB
                memoryGB := resource.Capacity.Memory / 1024

                // Assert: Verify calculation (manual assertion)
                expected := int64(16)
                if memoryGB != expected {
                        t.Errorf("Expected memory to be %d GB, got %d GB", expected, memoryGB)
                }
        })

        t.Run("storage_in_tb", func(t *testing.T) {
                // Act: Calculate storage in TB
                storageTB := resource.Capacity.Storage / 1000

                // Assert: Verify calculation (manual assertion)
                expected := int64(512)
                if storageTB != expected {
                        t.Errorf("Expected storage to be %d GB, got %d GB", expected, storageTB)
                }
        })
}

// TestResourceTimestamps tests timestamp handling
// This shows how to test time-related functionality
func TestResourceTimestamps(t *testing.T) {
        // Arrange: Create a new resource
        now := time.Now()
        resource := &Resource{
                ID:        "test-123",
                Name:      "Test Resource",
                CreatedAt: now,
                UpdatedAt: now,
        }

        t.Run("created_at_set", func(t *testing.T) {
                // Assert: CreatedAt should be set (manual assertion)
                if resource.CreatedAt.IsZero() {
                        t.Error("CreatedAt should be set when resource is created")
                }
        })

        t.Run("updated_at_set", func(t *testing.T) {
                // Assert: UpdatedAt should be set (manual assertion)
                if resource.UpdatedAt.IsZero() {
                        t.Error("UpdatedAt should be set when resource is created")
                }
        })

        t.Run("timestamps_recent", func(t *testing.T) {
                // Assert: Timestamps should be recent (within last minute)
                if time.Since(resource.CreatedAt) >= time.Minute {
                        t.Error("CreatedAt should be recent")
                }
                if time.Since(resource.UpdatedAt) >= time.Minute {
                        t.Error("UpdatedAt should be recent")
                }
        })
}

// TestResourceJSONSerialization tests JSON marshaling/unmarshaling
// This is important for API endpoints that send/receive JSON
func TestResourceJSONSerialization(t *testing.T) {
        // Arrange: Create a resource with all fields populated
        original := createTestResource()

        // Act: Convert to JSON and back
        jsonData, err := json.Marshal(original)
        if err != nil {
                t.Fatalf("Should be able to marshal resource to JSON: %v", err)
        }

        var deserialized Resource
        err = json.Unmarshal(jsonData, &deserialized)
        if err != nil {
                t.Fatalf("Should be able to unmarshal JSON to resource: %v", err)
        }

        // Assert: All important fields should be preserved (manual assertions)
        if original.ID != deserialized.ID {
                t.Errorf("ID should be preserved: expected %s, got %s", original.ID, deserialized.ID)
        }
        if original.Name != deserialized.Name {
                t.Errorf("Name should be preserved: expected %s, got %s", original.Name, deserialized.Name)
        }
        if original.Type != deserialized.Type {
                t.Errorf("Type should be preserved: expected %s, got %s", original.Type, deserialized.Type)
        }
        if original.Capacity.CPU != deserialized.Capacity.CPU {
                t.Errorf("CPU capacity should be preserved: expected %d, got %d", original.Capacity.CPU, deserialized.Capacity.CPU)
        }
        if original.Location != deserialized.Location {
                t.Errorf("Location should be preserved: expected %s, got %s", original.Location, deserialized.Location)
        }
        if original.Status != deserialized.Status {
                t.Errorf("Status should be preserved: expected %s, got %s", original.Status, deserialized.Status)
        }

        // Note: Time fields might need special handling due to precision
        if !original.CreatedAt.Equal(deserialized.CreatedAt) {
                t.Error("CreatedAt should be preserved (allowing for time precision differences)")
        }
}

// TestResourceUpdate tests updating resource fields
// This demonstrates testing state mutations
func TestResourceUpdate(t *testing.T) {
        // Arrange: Create initial resource
        resource := createTestResource()
        originalUpdatedAt := resource.UpdatedAt

        // Wait a small amount to ensure timestamp difference
        time.Sleep(time.Millisecond)

        // Act: Update the resource
        resource.Name = "Updated Resource Name"
        resource.Status = StatusMaintenance
        resource.UpdatedAt = time.Now()

        // Assert: Changes should be applied (manual assertions)
        expectedName := "Updated Resource Name"
        if resource.Name != expectedName {
                t.Errorf("Name should be updated: expected %s, got %s", expectedName, resource.Name)
        }
        
        if resource.Status != StatusMaintenance {
                t.Errorf("Status should be updated: expected %s, got %s", StatusMaintenance, resource.Status)
        }
        
        if !resource.UpdatedAt.After(originalUpdatedAt) {
                t.Error("UpdatedAt should be more recent after update")
        }
}

// Helper function to create consistent test data
// This reduces duplication and makes tests more maintainable
func createTestResource() *Resource {
        return &Resource{
                ID:   "test-resource-123",
                Name: "Test Compute Server",
                Type: ResourceTypeCompute,
                Capacity: ResourceCapacity{
                        CPU:     8,
                        Memory:  16384,  // 16 GB
                        Storage: 512000, // 512 GB
                        Network: 1000,   // 1 Gbps
                },
                Location:  "datacenter-east-1",
                Status:    StatusAvailable,
                CreatedAt: time.Now(),
                UpdatedAt: time.Now(),
        }
}

// createTestResourceWithStatus is a helper that creates a resource with specific status
// This shows how to create focused helper functions for different test scenarios
func createTestResourceWithStatus(status string) *Resource {
        resource := createTestResource()
        resource.Status = status
        return resource
}

// createMinimalResource creates a resource with only required fields
// Useful for testing validation of optional fields
func createMinimalResource() *Resource {
        return &Resource{
                ID:   "minimal-123",
                Name: "Minimal Resource",
                Type: ResourceTypeCompute,
                Capacity: ResourceCapacity{
                        CPU:     1,
                        Memory:  1024,
                        Storage: 10000,
                        Network: 100,
                },
                Location: "test-location",
        }
}

// Benchmark test to measure performance of resource operations
// Run with: go test -bench=BenchmarkResourceCreation
func BenchmarkResourceCreation(b *testing.B) {
        // Reset timer to exclude setup time
        b.ResetTimer()

        // Run the operation b.N times
        for i := 0; i < b.N; i++ {
                resource := createTestResource()
                _ = resource.Validate() // Simulate some operation
        }
}

// Example of testing error conditions
func TestResourceValidationErrors(t *testing.T) {
        // Test that validation catches various error conditions
        errorCases := []struct {
                name     string
                resource *Resource
                field    string
        }{
                {
                        name: "missing_id",
                        resource: &Resource{
                                Name: "Valid Name",
                                Type: ResourceTypeCompute,
                                // ID is missing, but we're testing name validation primarily
                        },
                        field: "ID",
                },
                {
                        name: "invalid_type",
                        resource: &Resource{
                                ID:   "valid-id",
                                Name: "Valid Name",
                                Type: "invalid-type", // Invalid type
                        },
                        field: "Type",
                },
        }

        for _, tc := range errorCases {
                t.Run(tc.name, func(t *testing.T) {
                        isValid := tc.resource.Validate()
                        // For demonstration, our simple validation only checks name and CPU
                        // In a real implementation, you would check all fields
                        if isValid {
                                t.Errorf("Resource with invalid %s should fail validation", tc.field)  
                        }
                })
        }
}