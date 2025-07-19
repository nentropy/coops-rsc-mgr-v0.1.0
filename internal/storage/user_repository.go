package storage

import (
        "errors"
        "strings"
        "sync"
        "time"

        "github.com/yourorg/coopres-mvp/internal/models"
        "github.com/yourorg/coopres-mvp/pkg/logger"
)

var (
        ErrUserNotFound      = errors.New("user not found")
        ErrUserAlreadyExists = errors.New("user already exists")
        ErrInvalidAPIKey     = errors.New("invalid API key")
)

// UserRepository defines the interface for user storage operations
type UserRepository interface {
        // User CRUD operations
        CreateUser(user *models.User) error
        GetUserByID(id string) (*models.User, error)
        GetUserByEmail(email string) (*models.User, error)
        GetUserByUsername(username string) (*models.User, error)
        GetUserByAPIKey(apiKey string) (*models.User, error)
        UpdateUser(user *models.User) error
        DeleteUser(id string) error
        ListUsers(limit, offset int) ([]*models.User, int, error)
        
        // Authentication operations
        ValidateCredentials(email, password string) (*models.User, error)
        UpdatePassword(userID, newPasswordHash string) error
        GenerateAPIKey(userID string) (string, error)
        RevokeAPIKey(userID string) error
        
        // User management
        ActivateUser(userID string) error
        DeactivateUser(userID string) error
        UpdateLastLogin(userID string) error
        
        // Search and filtering
        SearchUsers(query string, limit, offset int) ([]*models.User, int, error)
        GetUsersByRole(role models.UserRole, limit, offset int) ([]*models.User, int, error)
}

// MemoryUserRepository implements UserRepository using in-memory storage
type MemoryUserRepository struct {
        users    map[string]*models.User
        apiKeys  map[string]string // apiKey -> userID mapping
        emails   map[string]string // email -> userID mapping
        usernames map[string]string // username -> userID mapping
        mutex    sync.RWMutex
        logger   *logger.Logger
}

// NewMemoryUserRepository creates a new in-memory user repository
func NewMemoryUserRepository(log *logger.Logger) *MemoryUserRepository {
        return &MemoryUserRepository{
                users:     make(map[string]*models.User),
                apiKeys:   make(map[string]string),
                emails:    make(map[string]string),
                usernames: make(map[string]string),
                logger:    log,
        }
}

// CreateUser creates a new user
func (r *MemoryUserRepository) CreateUser(user *models.User) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        // Check if user already exists
        if _, exists := r.users[user.ID]; exists {
                return ErrUserAlreadyExists
        }
        
        // Check if email already exists
        if _, exists := r.emails[user.Email]; exists {
                return errors.New("email already exists")
        }
        
        // Check if username already exists
        if _, exists := r.usernames[user.Username]; exists {
                return errors.New("username already exists")
        }
        
        // Set timestamps
        now := time.Now().UTC()
        user.CreatedAt = now
        user.UpdatedAt = now
        
        // Store user
        r.users[user.ID] = user
        r.emails[user.Email] = user.ID
        r.usernames[user.Username] = user.ID
        
        // Store API key mapping if present
        if user.APIKey != "" {
                r.apiKeys[user.APIKey] = user.ID
        }
        
        r.logger.Info("User created", "user_id", user.ID, "email", user.Email)
        return nil
}

// GetUserByID retrieves a user by ID
func (r *MemoryUserRepository) GetUserByID(id string) (*models.User, error) {
        r.mutex.RLock()
        defer r.mutex.RUnlock()
        
        user, exists := r.users[id]
        if !exists {
                return nil, ErrUserNotFound
        }
        
        // Return a copy to prevent external modifications
        userCopy := *user
        return &userCopy, nil
}

// GetUserByEmail retrieves a user by email
func (r *MemoryUserRepository) GetUserByEmail(email string) (*models.User, error) {
        r.mutex.RLock()
        defer r.mutex.RUnlock()
        
        userID, exists := r.emails[email]
        if !exists {
                return nil, ErrUserNotFound
        }
        
        user := r.users[userID]
        userCopy := *user
        return &userCopy, nil
}

// GetUserByUsername retrieves a user by username
func (r *MemoryUserRepository) GetUserByUsername(username string) (*models.User, error) {
        r.mutex.RLock()
        defer r.mutex.RUnlock()
        
        userID, exists := r.usernames[username]
        if !exists {
                return nil, ErrUserNotFound
        }
        
        user := r.users[userID]
        userCopy := *user
        return &userCopy, nil
}

// GetUserByAPIKey retrieves a user by API key
func (r *MemoryUserRepository) GetUserByAPIKey(apiKey string) (*models.User, error) {
        r.mutex.RLock()
        defer r.mutex.RUnlock()
        
        userID, exists := r.apiKeys[apiKey]
        if !exists {
                return nil, ErrInvalidAPIKey
        }
        
        user := r.users[userID]
        userCopy := *user
        return &userCopy, nil
}

// UpdateUser updates an existing user
func (r *MemoryUserRepository) UpdateUser(user *models.User) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        existingUser, exists := r.users[user.ID]
        if !exists {
                return ErrUserNotFound
        }
        
        // Update email mapping if changed
        if existingUser.Email != user.Email {
                delete(r.emails, existingUser.Email)
                
                // Check if new email already exists
                if _, emailExists := r.emails[user.Email]; emailExists {
                        return errors.New("email already exists")
                }
                
                r.emails[user.Email] = user.ID
        }
        
        // Update username mapping if changed
        if existingUser.Username != user.Username {
                delete(r.usernames, existingUser.Username)
                
                // Check if new username already exists
                if _, usernameExists := r.usernames[user.Username]; usernameExists {
                        return errors.New("username already exists")
                }
                
                r.usernames[user.Username] = user.ID
        }
        
        // Update API key mapping if changed
        if existingUser.APIKey != user.APIKey {
                if existingUser.APIKey != "" {
                        delete(r.apiKeys, existingUser.APIKey)
                }
                if user.APIKey != "" {
                        r.apiKeys[user.APIKey] = user.ID
                }
        }
        
        // Update timestamp
        user.UpdatedAt = time.Now().UTC()
        
        // Store updated user
        r.users[user.ID] = user
        
        r.logger.Info("User updated", "user_id", user.ID)
        return nil
}

// DeleteUser deletes a user
func (r *MemoryUserRepository) DeleteUser(id string) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        user, exists := r.users[id]
        if !exists {
                return ErrUserNotFound
        }
        
        // Remove from all mappings
        delete(r.users, id)
        delete(r.emails, user.Email)
        delete(r.usernames, user.Username)
        if user.APIKey != "" {
                delete(r.apiKeys, user.APIKey)
        }
        
        r.logger.Info("User deleted", "user_id", id)
        return nil
}

// ListUsers returns a paginated list of users
func (r *MemoryUserRepository) ListUsers(limit, offset int) ([]*models.User, int, error) {
        r.mutex.RLock()
        defer r.mutex.RUnlock()
        
        total := len(r.users)
        users := make([]*models.User, 0, limit)
        
        count := 0
        for _, user := range r.users {
                if count < offset {
                        count++
                        continue
                }
                
                if len(users) >= limit {
                        break
                }
                
                userCopy := *user
                users = append(users, &userCopy)
                count++
        }
        
        return users, total, nil
}

// ValidateCredentials validates user email and password
func (r *MemoryUserRepository) ValidateCredentials(email, password string) (*models.User, error) {
        user, err := r.GetUserByEmail(email)
        if err != nil {
                return nil, err
        }
        
        if !user.CheckPassword(password) {
                return nil, errors.New("invalid credentials")
        }
        
        if !user.Active {
                return nil, errors.New("account is disabled")
        }
        
        return user, nil
}

// UpdatePassword updates a user's password
func (r *MemoryUserRepository) UpdatePassword(userID, newPasswordHash string) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        user, exists := r.users[userID]
        if !exists {
                return ErrUserNotFound
        }
        
        user.PasswordHash = newPasswordHash
        user.UpdatedAt = time.Now().UTC()
        
        r.logger.Info("Password updated", "user_id", userID)
        return nil
}

// GenerateAPIKey generates a new API key for a user
func (r *MemoryUserRepository) GenerateAPIKey(userID string) (string, error) {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        user, exists := r.users[userID]
        if !exists {
                return "", ErrUserNotFound
        }
        
        // Remove old API key if exists
        if user.APIKey != "" {
                delete(r.apiKeys, user.APIKey)
        }
        
        // Generate new API key
        apiKey, err := generateAPIKey()
        if err != nil {
                return "", err
        }
        
        // Update user
        user.APIKey = apiKey
        user.APIKeyActive = true
        user.UpdatedAt = time.Now().UTC()
        
        // Store mapping
        r.apiKeys[apiKey] = userID
        
        r.logger.Info("API key generated", "user_id", userID)
        return apiKey, nil
}

// RevokeAPIKey revokes a user's API key
func (r *MemoryUserRepository) RevokeAPIKey(userID string) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        user, exists := r.users[userID]
        if !exists {
                return ErrUserNotFound
        }
        
        // Remove API key mapping
        if user.APIKey != "" {
                delete(r.apiKeys, user.APIKey)
        }
        
        // Update user
        user.APIKey = ""
        user.APIKeyActive = false
        user.UpdatedAt = time.Now().UTC()
        
        r.logger.Info("API key revoked", "user_id", userID)
        return nil
}

// ActivateUser activates a user account
func (r *MemoryUserRepository) ActivateUser(userID string) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        user, exists := r.users[userID]
        if !exists {
                return ErrUserNotFound
        }
        
        user.Active = true
        user.UpdatedAt = time.Now().UTC()
        
        r.logger.Info("User activated", "user_id", userID)
        return nil
}

// DeactivateUser deactivates a user account
func (r *MemoryUserRepository) DeactivateUser(userID string) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        user, exists := r.users[userID]
        if !exists {
                return ErrUserNotFound
        }
        
        user.Active = false
        user.UpdatedAt = time.Now().UTC()
        
        r.logger.Info("User deactivated", "user_id", userID)
        return nil
}

// UpdateLastLogin updates a user's last login timestamp
func (r *MemoryUserRepository) UpdateLastLogin(userID string) error {
        r.mutex.Lock()
        defer r.mutex.Unlock()
        
        user, exists := r.users[userID]
        if !exists {
                return ErrUserNotFound
        }
        
        user.UpdateLastLogin()
        
        return nil
}

// SearchUsers searches for users by query (email, username, or name)
func (r *MemoryUserRepository) SearchUsers(query string, limit, offset int) ([]*models.User, int, error) {
        r.mutex.RLock()
        defer r.mutex.RUnlock()
        
        var matchingUsers []*models.User
        
        for _, user := range r.users {
                if matchesQuery(user, query) {
                        userCopy := *user
                        matchingUsers = append(matchingUsers, &userCopy)
                }
        }
        
        total := len(matchingUsers)
        
        // Apply pagination
        start := offset
        if start > total {
                start = total
        }
        
        end := start + limit
        if end > total {
                end = total
        }
        
        return matchingUsers[start:end], total, nil
}

// GetUsersByRole returns users filtered by role
func (r *MemoryUserRepository) GetUsersByRole(role models.UserRole, limit, offset int) ([]*models.User, int, error) {
        r.mutex.RLock()
        defer r.mutex.RUnlock()
        
        var matchingUsers []*models.User
        
        for _, user := range r.users {
                if user.Role == role {
                        userCopy := *user
                        matchingUsers = append(matchingUsers, &userCopy)
                }
        }
        
        total := len(matchingUsers)
        
        // Apply pagination
        start := offset
        if start > total {
                start = total
        }
        
        end := start + limit
        if end > total {
                end = total
        }
        
        return matchingUsers[start:end], total, nil
}

// Helper functions
func matchesQuery(user *models.User, query string) bool {
        query = strings.ToLower(query)
        return strings.Contains(strings.ToLower(user.Email), query) ||
                strings.Contains(strings.ToLower(user.Username), query) ||
                strings.Contains(strings.ToLower(user.FirstName), query) ||
                strings.Contains(strings.ToLower(user.LastName), query)
}

func generateAPIKey() (string, error) {
        const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
        b := make([]byte, 64)
        for i := range b {
                b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
        }
        return "coop_" + string(b), nil
}