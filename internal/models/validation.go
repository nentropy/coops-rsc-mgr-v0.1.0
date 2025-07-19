package models

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ValidationError represents a validation error
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// NewValidationError creates a new validation error
func NewValidationError(message string) *ValidationError {
	return &ValidationError{Message: message}
}

// Validator wraps go-playground/validator with custom validations
type Validator struct {
	validate *validator.Validate
}

// NewValidator creates a new validator with custom rules
func NewValidator() *Validator {
	validate := validator.New()
	
	// Register custom validations
	validate.RegisterValidation("hostname", validateHostname)
	validate.RegisterValidation("resource_name", validateResourceName)
	
	return &Validator{validate: validate}
}

// Struct validates a struct
func (v *Validator) Struct(s interface{}) error {
	if err := v.validate.Struct(s); err != nil {
		return formatValidationError(err)
	}
	return nil
}

// validateHostname validates RFC 1123 compliant hostnames
func validateHostname(fl validator.FieldLevel) bool {
	hostname := fl.Field().String()
	
	// RFC 1123 hostname validation
	if len(hostname) == 0 || len(hostname) > 253 {
		return false
	}
	
	// Check for valid characters and format
	hostnameRegex := regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?)*$`)
	return hostnameRegex.MatchString(hostname)
}

// validateResourceName validates resource naming conventions
func validateResourceName(fl validator.FieldLevel) bool {
	name := fl.Field().String()
	
	// Resource names should be kebab-case and contain only alphanumeric characters and hyphens
	if len(name) < 3 || len(name) > 50 {
		return false
	}
	
	resourceNameRegex := regexp.MustCompile(`^[a-z0-9]([a-z0-9\-]*[a-z0-9])?$`)
	return resourceNameRegex.MatchString(name)
}

// formatValidationError formats validator errors into a readable format
func formatValidationError(err error) error {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		var messages []string
		for _, e := range validationErrors {
			message := formatFieldError(e)
			messages = append(messages, message)
		}
		return NewValidationError(strings.Join(messages, "; "))
	}
	return NewValidationError(err.Error())
}

// formatFieldError formats a single field validation error
func formatFieldError(e validator.FieldError) string {
	field := e.Field()
	tag := e.Tag()
	param := e.Param()
	
	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s", field, param)
	case "max":
		return fmt.Sprintf("%s must be at most %s", field, param)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "hostname":
		return fmt.Sprintf("%s must be a valid hostname (RFC 1123 compliant)", field)
	case "resource_name":
		return fmt.Sprintf("%s must be a valid resource name (kebab-case, 3-50 characters)", field)
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", field)
	case "gtfield":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	default:
		return fmt.Sprintf("%s validation failed for tag '%s'", field, tag)
	}
}

// ValidateResourceType checks if a resource type is valid
func ValidateResourceType(resourceType string) error {
	validTypes := []string{"cpu", "memory", "storage", "network"}
	for _, validType := range validTypes {
		if resourceType == validType {
			return nil
		}
	}
	return NewValidationError(fmt.Sprintf("Invalid resource type. Must be one of: %s", strings.Join(validTypes, ", ")))
}

// ValidateResourceStatus checks if a resource status is valid
func ValidateResourceStatus(status string) error {
	validStatuses := []string{"available", "allocated", "maintenance"}
	for _, validStatus := range validStatuses {
		if status == validStatus {
			return nil
		}
	}
	return NewValidationError(fmt.Sprintf("Invalid resource status. Must be one of: %s", strings.Join(validStatuses, ", ")))
}
