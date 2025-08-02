# Unit Testing Guide for Go Applications

## Overview
This guide explains unit testing in Go using the Coopres MVP project as examples. Go has excellent built-in testing support with the `testing` package.

## Basic Testing Concepts

### Test File Naming Convention
- Test files end with `_test.go`
- Usually in the same package as the code being tested
- Example: `resource.go` → `resource_test.go`

### Test Function Naming
- Test functions start with `Test`
- Take `*testing.T` parameter
- Example: `func TestCreateResource(t *testing.T)`

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific test
go test -run TestCreateResource

# Run with coverage
go test -cover ./...
```

## Test Categories in Coopres

### 1. Model/Struct Tests
Test data structures and their methods

### 2. Repository Tests  
Test data access layer with in-memory implementations

### 3. Service Tests
Test business logic with mocked dependencies

### 4. Handler Tests
Test HTTP endpoints with mock HTTP requests

### 5. Middleware Tests
Test cross-cutting concerns like authentication

## Testing Best Practices

### 1. **Arrange, Act, Assert (AAA) Pattern**
```go
func TestSomething(t *testing.T) {
    // Arrange - Set up test data
    input := "test data"
    expected := "expected result"
    
    // Act - Execute the function
    actual := functionUnderTest(input)
    
    // Assert - Verify the result
    if actual != expected {
        t.Errorf("Expected %s, got %s", expected, actual)
    }
}
```

### 2. **Table-Driven Tests**
Test multiple scenarios with one test function:
```go
func TestMultipleScenarios(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {"valid input", "hello", "HELLO"},
        {"empty input", "", ""},
        {"special chars", "hello!", "HELLO!"},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := toUpper(tt.input)
            if result != tt.expected {
                t.Errorf("Expected %s, got %s", tt.expected, result)
            }
        })
    }
}
```

### 3. **Use testify for Better Assertions**
```bash
go get github.com/stretchr/testify
```

```go
import (
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestWithTestify(t *testing.T) {
    result := someFunction()
    
    assert.NotNil(t, result, "Result should not be nil")
    assert.Equal(t, "expected", result.Value, "Values should match")
    require.NoError(t, result.Error, "Should not have error")
}
```

## Mocking and Test Doubles

### Interface-Based Mocking
```go
// Create mock implementation of interface
type MockRepository struct {
    resources map[string]*Resource
}

func (m *MockRepository) GetResource(id string) (*Resource, error) {
    resource, exists := m.resources[id]
    if !exists {
        return nil, errors.New("not found")
    }
    return resource, nil
}

// Use in tests
func TestServiceWithMock(t *testing.T) {
    mockRepo := &MockRepository{
        resources: map[string]*Resource{
            "1": {ID: "1", Name: "Test Resource"},
        },
    }
    
    service := NewResourceService(mockRepo)
    result, err := service.ProcessResource("1")
    
    assert.NoError(t, err)
    assert.Equal(t, "Test Resource", result.Name)
}
```

## Common Test Utilities

### Test Helper Functions
```go
// Helper to create test resources
func createTestResource() *Resource {
    return &Resource{
        ID:   "test-123",
        Name: "Test Resource",
        Type: "compute",
        Capacity: ResourceCapacity{
            CPU:     4,
            Memory:  8192,
            Storage: 100000,
            Network: 1000,
        },
        Location:  "test-dc",
        Status:    StatusAvailable,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
}

// Helper to create test user
func createTestUser(role UserRole) *User {
    user := &User{
        ID:       "user-123",
        Email:    "test@example.com",
        Role:     role,
        Active:   true,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    user.SetPassword("testpass123")
    return user
}
```

### HTTP Testing Utilities
```go
// Helper to create authenticated request
func createAuthenticatedRequest(method, url string, body io.Reader, token string) *http.Request {
    req := httptest.NewRequest(method, url, body)
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+token)
    return req
}

// Helper to parse JSON response
func parseJSONResponse(t *testing.T, w *httptest.ResponseRecorder, target interface{}) {
    err := json.Unmarshal(w.Body.Bytes(), target)
    require.NoError(t, err, "Failed to parse JSON response")
}
```

## Test Organization

### Directory Structure
```
tests/
├── unit_test_guide.md          # This guide
├── resource_test.go            # Resource model tests
├── user_test.go                # User model tests  
├── memory_repository_test.go   # Repository tests
├── resource_service_test.go    # Service layer tests
├── auth_handler_test.go        # Authentication handler tests
├── resource_handler_test.go    # Resource handler tests
└── middleware_test.go          # Middleware tests
```

### Test Naming Conventions
```go
// Test function names should be descriptive
func TestCreateResource_ValidInput_ReturnsSuccess(t *testing.T)
func TestCreateResource_DuplicateID_ReturnsError(t *testing.T) 
func TestCreateResource_InvalidCapacity_ReturnsValidationError(t *testing.T)

// Group related tests with subtests
func TestResourceRepository(t *testing.T) {
    t.Run("CreateResource", func(t *testing.T) {
        // Test creation logic
    })
    
    t.Run("GetResource", func(t *testing.T) {
        // Test retrieval logic  
    })
}
```

## Performance Testing

### Benchmark Tests
```go
// Benchmark function names start with Benchmark
func BenchmarkResourceCreation(b *testing.B) {
    repo := NewMemoryRepository()
    
    b.ResetTimer() // Reset timer after setup
    
    for i := 0; i < b.N; i++ {
        resource := &Resource{
            ID:   fmt.Sprintf("resource-%d", i),
            Name: fmt.Sprintf("Resource %d", i),
            Type: "compute",
        }
        repo.CreateResource(resource)
    }
}

// Run benchmarks
// go test -bench=.
// go test -bench=BenchmarkResourceCreation
```

## Integration Testing

### Testing with Real HTTP Server
```go
func TestResourceAPI_Integration(t *testing.T) {
    // Setup test server
    router := setupTestRouter()
    server := httptest.NewServer(router)
    defer server.Close()
    
    // Test endpoint
    resp, err := http.Get(server.URL + "/api/v1/resources")
    require.NoError(t, err)
    
    assert.Equal(t, http.StatusOK, resp.StatusCode)
}
```

## Test Coverage

### Generating Coverage Reports
```bash
# Generate coverage profile
go test -coverprofile=coverage.out ./...

# View coverage in browser
go tool cover -html=coverage.out

# Show coverage per function
go tool cover -func=coverage.out
```

### Coverage Goals
- **Unit Tests**: Aim for 80%+ coverage
- **Critical Paths**: 100% coverage for authentication, payments, security
- **Business Logic**: High coverage for services and models
- **HTTP Handlers**: Cover success and error paths

## Testing Anti-Patterns to Avoid

### 1. **Testing Implementation Details**
```go
// Bad - testing internal implementation
func TestBadExample(t *testing.T) {
    service := NewService()
    assert.Equal(t, 0, len(service.internalCache)) // Don't test internals
}

// Good - testing behavior
func TestGoodExample(t *testing.T) {
    service := NewService()
    result := service.ProcessData("input")
    assert.Equal(t, "expected", result) // Test observable behavior
}
```

### 2. **Brittle Tests**
```go
// Bad - too specific, breaks easily
func TestBrittleExample(t *testing.T) {
    result := getTimestamp()
    assert.Equal(t, "2023-07-19T10:30:45.123456789Z", result) // Will break!
}

// Good - test the important parts
func TestFlexibleExample(t *testing.T) {
    result := getTimestamp()
    parsed, err := time.Parse(time.RFC3339, result)
    assert.NoError(t, err)
    assert.True(t, time.Since(parsed) < time.Minute) // Reasonable assertion
}
```

### 3. **Testing Multiple Things**
```go
// Bad - testing too much in one test
func TestEverything(t *testing.T) {
    // Tests creation, validation, persistence, retrieval, updates...
    // Hard to debug when it fails
}

// Good - focused tests
func TestResourceCreation(t *testing.T) {
    // Only test creation
}

func TestResourceValidation(t *testing.T) {
    // Only test validation
}
```

## Continuous Integration

### GitHub Actions Example
```yaml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v2
    - uses: actions/setup-go@v2
      with:
        go-version: 1.19
    - run: go test -v -cover ./...
```

## Test Data Management

### Using Test Fixtures
```go
// Load test data from files
func loadTestFixture(filename string) []byte {
    data, err := ioutil.ReadFile(filepath.Join("testdata", filename))
    if err != nil {
        panic(err)
    }
    return data
}

// Use in tests
func TestWithFixture(t *testing.T) {
    jsonData := loadTestFixture("sample_resource.json")
    var resource Resource
    err := json.Unmarshal(jsonData, &resource)
    require.NoError(t, err)
    
    // Test with loaded data
}
```

## Summary

Good unit tests are:
1. **Fast** - Run quickly in CI/CD
2. **Independent** - Don't depend on other tests
3. **Repeatable** - Same results every time
4. **Self-Validating** - Clear pass/fail
5. **Timely** - Written with or before the code

Remember: Tests are code too - keep them clean, readable, and maintainable!