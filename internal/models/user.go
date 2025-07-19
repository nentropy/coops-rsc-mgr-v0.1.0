package models

import (
	"time"
	"golang.org/x/crypto/bcrypt"
)

// UserRole represents different user roles in the system
type UserRole string

const (
	RoleAdmin     UserRole = "admin"
	RoleManager   UserRole = "manager" 
	RoleUser      UserRole = "user"
	RoleReadOnly  UserRole = "readonly"
)

// User represents a system user with authentication credentials
type User struct {
	ID           string    `json:"id" validate:"required,alphanum"`
	Email        string    `json:"email" validate:"required,email"`
	Username     string    `json:"username" validate:"required,alphanum,min=3,max=50"`
	PasswordHash string    `json:"-"` // Never expose in JSON
	Role         UserRole  `json:"role" validate:"required,oneof=admin manager user readonly"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastLogin    *time.Time `json:"last_login,omitempty"`
	
	// API Key for programmatic access
	APIKey       string    `json:"-"` // Never expose in JSON
	APIKeyActive bool      `json:"api_key_active"`
	
	// Rate limiting fields
	RequestCount    int       `json:"-"`
	WindowStart     time.Time `json:"-"`
	
	// Metadata
	FirstName   string            `json:"first_name,omitempty"`
	LastName    string            `json:"last_name,omitempty"`
	Department  string            `json:"department,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// UserCreateRequest represents the request to create a new user
type UserCreateRequest struct {
	Email      string            `json:"email" validate:"required,email"`
	Username   string            `json:"username" validate:"required,alphanum,min=3,max=50"`
	Password   string            `json:"password" validate:"required,min=8,max=128"`
	Role       UserRole          `json:"role" validate:"required,oneof=admin manager user readonly"`
	FirstName  string            `json:"first_name,omitempty" validate:"max=50"`
	LastName   string            `json:"last_name,omitempty" validate:"max=50"`
	Department string            `json:"department,omitempty" validate:"max=100"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// UserUpdateRequest represents the request to update user information
type UserUpdateRequest struct {
	Email      *string           `json:"email,omitempty" validate:"omitempty,email"`
	Username   *string           `json:"username,omitempty" validate:"omitempty,alphanum,min=3,max=50"`
	Role       *UserRole         `json:"role,omitempty" validate:"omitempty,oneof=admin manager user readonly"`
	Active     *bool             `json:"active,omitempty"`
	FirstName  *string           `json:"first_name,omitempty" validate:"omitempty,max=50"`
	LastName   *string           `json:"last_name,omitempty" validate:"omitempty,max=50"`
	Department *string           `json:"department,omitempty" validate:"omitempty,max=100"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// PasswordChangeRequest represents a password change request
type PasswordChangeRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents the response after successful authentication
type LoginResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         User      `json:"user"`
}

// APIKeyRequest represents a request for API key generation
type APIKeyRequest struct {
	Description string `json:"description,omitempty" validate:"max=200"`
}

// APIKeyResponse represents the response containing the API key
type APIKeyResponse struct {
	APIKey      string    `json:"api_key"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	User        User      `json:"user"`
}

// SetPassword hashes and sets the password for the user
func (u *User) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hashedPassword)
	return nil
}

// CheckPassword verifies if the provided password matches the user's password
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// HasRole checks if the user has the specified role
func (u *User) HasRole(role UserRole) bool {
	return u.Role == role
}

// HasPermission checks if the user has permission for specific operations
func (u *User) HasPermission(permission string) bool {
	switch u.Role {
	case RoleAdmin:
		return true // Admin has all permissions
	case RoleManager:
		switch permission {
		case "resource:create", "resource:read", "resource:update", "resource:delete",
			 "allocation:create", "allocation:read", "allocation:update", "allocation:release",
			 "analysis:read", "analysis:trigger":
			return true
		}
	case RoleUser:
		switch permission {
		case "resource:read", "allocation:create", "allocation:read", "allocation:release", "analysis:read":
			return true
		}
	case RoleReadOnly:
		switch permission {
		case "resource:read", "allocation:read", "analysis:read":
			return true
		}
	}
	return false
}

// GetRolePermissions returns the list of permissions for the user's role
func (u *User) GetRolePermissions() []string {
	switch u.Role {
	case RoleAdmin:
		return []string{
			"resource:create", "resource:read", "resource:update", "resource:delete",
			"allocation:create", "allocation:read", "allocation:update", "allocation:release",
			"analysis:read", "analysis:trigger", "user:create", "user:read", "user:update", "user:delete",
		}
	case RoleManager:
		return []string{
			"resource:create", "resource:read", "resource:update", "resource:delete",
			"allocation:create", "allocation:read", "allocation:update", "allocation:release",
			"analysis:read", "analysis:trigger",
		}
	case RoleUser:
		return []string{
			"resource:read", "allocation:create", "allocation:read", "allocation:release", "analysis:read",
		}
	case RoleReadOnly:
		return []string{
			"resource:read", "allocation:read", "analysis:read",
		}
	default:
		return []string{}
	}
}

// IsActive checks if the user account is active
func (u *User) IsActive() bool {
	return u.Active
}

// UpdateLastLogin updates the user's last login timestamp
func (u *User) UpdateLastLogin() {
	now := time.Now().UTC()
	u.LastLogin = &now
	u.UpdatedAt = now
}

// UserListResponse represents a paginated list of users
type UserListResponse struct {
	Users  []User `json:"users"`
	Total  int    `json:"total"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}