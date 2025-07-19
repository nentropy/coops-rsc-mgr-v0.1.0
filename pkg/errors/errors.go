package errors

import (
        "fmt"
)

// ErrorCode represents a specific error type
type ErrorCode string

// Predefined error codes
const (
        ErrCodeValidation   ErrorCode = "VALIDATION_ERROR"
        ErrCodeNotFound     ErrorCode = "NOT_FOUND"
        ErrCodeConflict     ErrorCode = "RESOURCE_CONFLICT"
        ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"
        ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
        ErrCodeForbidden    ErrorCode = "FORBIDDEN"
        ErrCodeTimeout      ErrorCode = "TIMEOUT"
        ErrCodeUnavailable  ErrorCode = "SERVICE_UNAVAILABLE"
)

// AppError represents an application-specific error with context
type AppError struct {
        Code    ErrorCode              `json:"code"`
        Message string                 `json:"message"`
        Details map[string]interface{} `json:"details,omitempty"`
        TraceID string                 `json:"trace_id"`
}

// ErrorResponse represents the standard error response structure
type ErrorResponse struct {
        Code    string                 `json:"code"`
        Message string                 `json:"message"`
        Details map[string]interface{} `json:"details,omitempty"`
        TraceID string                 `json:"trace_id,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
        return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewAppError creates a new AppError
func NewAppError(code ErrorCode, message string) *AppError {
        return &AppError{
                Code:    code,
                Message: message,
                Details: make(map[string]interface{}),
        }
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(key string, value interface{}) *AppError {
        if e.Details == nil {
                e.Details = make(map[string]interface{})
        }
        e.Details[key] = value
        return e
}

// WithTraceID adds a trace ID to the error
func (e *AppError) WithTraceID(traceID string) *AppError {
        e.TraceID = traceID
        return e
}

// Validation errors

// NewValidationError creates a new validation error
func NewValidationError(message string) *AppError {
        return NewAppError(ErrCodeValidation, message)
}

// NewValidationErrorWithDetails creates a validation error with details
func NewValidationErrorWithDetails(message string, details map[string]interface{}) *AppError {
        err := NewValidationError(message)
        err.Details = details
        return err
}

// Resource errors

// NewNotFoundError creates a new not found error
func NewNotFoundError(resource string) *AppError {
        return NewAppError(ErrCodeNotFound, fmt.Sprintf("%s not found", resource))
}

// NewConflictError creates a new conflict error
func NewConflictError(message string) *AppError {
        return NewAppError(ErrCodeConflict, message)
}

// System errors

// NewInternalError creates a new internal error
func NewInternalError(message string) *AppError {
        return NewAppError(ErrCodeInternal, message)
}

// NewTimeoutError creates a new timeout error
func NewTimeoutError(operation string) *AppError {
        return NewAppError(ErrCodeTimeout, fmt.Sprintf("%s operation timed out", operation))
}

// NewUnavailableError creates a new service unavailable error
func NewUnavailableError(service string) *AppError {
        return NewAppError(ErrCodeUnavailable, fmt.Sprintf("%s service is currently unavailable", service))
}

// Authorization errors

// NewUnauthorizedError creates a new unauthorized error
func NewUnauthorizedError(message string) *AppError {
        if message == "" {
                message = "Unauthorized access"
        }
        return NewAppError(ErrCodeUnauthorized, message)
}

// NewForbiddenError creates a new forbidden error
func NewForbiddenError(message string) *AppError {
        if message == "" {
                message = "Access forbidden"
        }
        return NewAppError(ErrCodeForbidden, message)
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
        _, ok := err.(*AppError)
        return ok
}

// GetAppError converts an error to AppError, or creates a new one if it's not
func GetAppError(err error) *AppError {
        if appErr, ok := err.(*AppError); ok {
                return appErr
        }
        return NewInternalError(err.Error())
}
