// Package interfaces defines the core contracts for data repository services.
// These interfaces abstract data persistence operations, enabling consistent
// data access patterns across different storage implementations.
package interfaces

import (
	"context"
	"time"
)

// Repository defines the base contract for all repository implementations.
// It provides common operations that all repositories should support.
type Repository[T any, ID comparable] interface {
	// Create inserts a new entity and returns the created entity with ID assigned.
	Create(ctx context.Context, entity *T) (*T, error)

	// GetByID retrieves an entity by its unique identifier.
	GetByID(ctx context.Context, id ID) (*T, error)

	// Update modifies an existing entity and returns the updated entity.
	Update(ctx context.Context, entity *T) (*T, error)

	// Delete removes an entity by its unique identifier.
	Delete(ctx context.Context, id ID) error

	// List retrieves entities based on filter criteria with pagination.
	List(ctx context.Context, filter ListFilter) (*ListResult[T], error)

	// Count returns the total number of entities matching the filter.
	Count(ctx context.Context, filter ListFilter) (int64, error)

	// Exists checks if an entity exists by its unique identifier.
	Exists(ctx context.Context, id ID) (bool, error)

	// Close releases any resources held by the repository.
	Close() error
}

// ContactRepository defines operations for managing contact entities.
type ContactRepository interface {
	Repository[Contact, string]

	// GetByUserID retrieves all contacts for a specific user.
	GetByUserID(ctx context.Context, userID string) ([]Contact, error)

	// GetByPhoneNumber finds a contact by phone number.
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*Contact, error)

	// Search finds contacts matching search criteria.
	Search(ctx context.Context, query ContactSearchQuery) ([]Contact, error)

	// UpdateLastContacted updates the last contacted timestamp.
	UpdateLastContacted(ctx context.Context, contactID string, timestamp time.Time) error
}

// UserRepository defines operations for managing user entities.
type UserRepository interface {
	Repository[User, string]

	// GetByUsername retrieves a user by username.
	GetByUsername(ctx context.Context, username string) (*User, error)

	// GetByEmail retrieves a user by email address.
	GetByEmail(ctx context.Context, email string) (*User, error)

	// GetByPhoneNumber retrieves a user by phone number.
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*User, error)

	// UpdateLastLogin updates the user's last login timestamp.
	UpdateLastLogin(ctx context.Context, userID string, timestamp time.Time) error

	// UpdatePassword updates the user's password hash.
	UpdatePassword(ctx context.Context, userID string, passwordHash string) error

	// ActivateUser activates a user account.
	ActivateUser(ctx context.Context, userID string) error

	// DeactivateUser deactivates a user account.
	DeactivateUser(ctx context.Context, userID string) error
}

// ScheduleRepository defines operations for managing scheduled tasks.
type ScheduleRepository interface {
	Repository[Schedule, string]

	// GetByUserID retrieves all schedules for a specific user.
	GetByUserID(ctx context.Context, userID string) ([]Schedule, error)

	// GetActiveSchedules retrieves all active schedules ready for execution.
	GetActiveSchedules(ctx context.Context) ([]Schedule, error)

	// GetByNextExecution retrieves schedules that should execute before the given time.
	GetByNextExecution(ctx context.Context, before time.Time) ([]Schedule, error)

	// UpdateNextExecution updates the next execution time for a schedule.
	UpdateNextExecution(ctx context.Context, scheduleID string, nextExecution time.Time) error

	// UpdateStatus updates the status of a schedule.
	UpdateStatus(ctx context.Context, scheduleID string, status string) error

	// IncrementExecutionCount increments the execution count for a schedule.
	IncrementExecutionCount(ctx context.Context, scheduleID string) error
}

// ExecutionRepository defines operations for managing task execution records.
type ExecutionRepository interface {
	Repository[Execution, string]

	// GetByScheduleID retrieves all executions for a specific schedule.
	GetByScheduleID(ctx context.Context, scheduleID string, filter ExecutionFilter) ([]Execution, error)

	// GetLatestByScheduleID retrieves the most recent execution for a schedule.
	GetLatestByScheduleID(ctx context.Context, scheduleID string) (*Execution, error)

	// GetActiveExecutions retrieves all currently running executions.
	GetActiveExecutions(ctx context.Context) ([]Execution, error)

	// UpdateStatus updates the status of an execution.
	UpdateStatus(ctx context.Context, executionID string, status string) error

	// UpdateResult updates the result of an execution.
	UpdateResult(ctx context.Context, executionID string, result map[string]interface{}) error

	// UpdateError updates the error information for a failed execution.
	UpdateError(ctx context.Context, executionID string, err ExecutionError) error
}

// MessageRepository defines operations for managing SMS/voice messages.
type MessageRepository interface {
	Repository[Message, string]

	// GetByUserID retrieves all messages for a specific user.
	GetByUserID(ctx context.Context, userID string) ([]Message, error)

	// GetByContactID retrieves all messages for a specific contact.
	GetByContactID(ctx context.Context, contactID string) ([]Message, error)

	// GetByPhoneNumber retrieves messages by phone number.
	GetByPhoneNumber(ctx context.Context, phoneNumber string) ([]Message, error)

	// GetByStatus retrieves messages with a specific status.
	GetByStatus(ctx context.Context, status string) ([]Message, error)

	// UpdateStatus updates the status of a message.
	UpdateStatus(ctx context.Context, messageID string, status string) error

	// UpdateDeliveryInfo updates delivery information for a message.
	UpdateDeliveryInfo(ctx context.Context, messageID string, info DeliveryInfo) error
}

// VoiceAgentRepository defines operations for managing voice agents.
type VoiceAgentRepository interface {
	Repository[VoiceAgent, string]

	// GetByUserID retrieves all voice agents for a specific user.
	GetByUserID(ctx context.Context, userID string) ([]VoiceAgent, error)

	// GetByContactID retrieves voice agents associated with a contact.
	GetByContactID(ctx context.Context, contactID string) ([]VoiceAgent, error)

	// GetActiveAgents retrieves all active voice agents.
	GetActiveAgents(ctx context.Context) ([]VoiceAgent, error)

	// UpdateStatus updates the status of a voice agent.
	UpdateStatus(ctx context.Context, agentID string, status string) error

	// UpdatePhoneNumber updates the phone number for a voice agent.
	UpdatePhoneNumber(ctx context.Context, agentID string, phoneNumber string) error
}

// ConfigRepository defines operations for managing configuration settings.
type ConfigRepository interface {
	Repository[Config, string]

	// GetByKey retrieves a configuration value by key.
	GetByKey(ctx context.Context, key string) (*Config, error)

	// GetByPrefix retrieves all configuration values with a specific prefix.
	GetByPrefix(ctx context.Context, prefix string) ([]Config, error)

	// SetValue sets a configuration value.
	SetValue(ctx context.Context, key string, value interface{}) error

	// DeleteByKey removes a configuration entry by key.
	DeleteByKey(ctx context.Context, key string) error

	// GetUserConfig retrieves user-specific configuration.
	GetUserConfig(ctx context.Context, userID string, key string) (*Config, error)

	// SetUserConfig sets user-specific configuration.
	SetUserConfig(ctx context.Context, userID string, key string, value interface{}) error
}

// TransactionRepository defines operations for managing database transactions.
type TransactionRepository interface {
	// BeginTransaction starts a new database transaction.
	BeginTransaction(ctx context.Context) (Transaction, error)

	// WithTransaction executes a function within a transaction context.
	WithTransaction(ctx context.Context, fn func(tx Transaction) error) error
}

// Transaction represents a database transaction context.
type Transaction interface {
	// Commit commits the transaction.
	Commit() error

	// Rollback rolls back the transaction.
	Rollback() error

	// Context returns the transaction context.
	Context() context.Context

	// GetRepository returns a repository instance within this transaction.
	GetRepository(repoType string) (interface{}, error)
}

// Entity models for repository operations

// Contact represents a contact entity.
type Contact struct {
	ID            string                 `json:"id"`
	UserID        string                 `json:"user_id"`
	Name          string                 `json:"name"`
	PhoneNumber   string                 `json:"phone_number"`
	Email         string                 `json:"email,omitempty"`
	Relationship  string                 `json:"relationship,omitempty"`
	Notes         string                 `json:"notes,omitempty"`
	LastContacted *time.Time             `json:"last_contacted,omitempty"`
	Timezone      string                 `json:"timezone,omitempty"`
	Preferences   map[string]interface{} `json:"preferences,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// User represents a user entity.
type User struct {
	ID           string                 `json:"id"`
	Username     string                 `json:"username"`
	Email        string                 `json:"email"`
	PhoneNumber  string                 `json:"phone_number,omitempty"`
	PasswordHash string                 `json:"password_hash"`
	FirstName    string                 `json:"first_name,omitempty"`
	LastName     string                 `json:"last_name,omitempty"`
	IsActive     bool                   `json:"is_active"`
	LastLogin    *time.Time             `json:"last_login,omitempty"`
	Preferences  map[string]interface{} `json:"preferences,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// Schedule represents a scheduled task entity.
type Schedule struct {
	ID             string                 `json:"id"`
	UserID         string                 `json:"user_id"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description,omitempty"`
	TaskType       string                 `json:"task_type"`
	TaskConfig     map[string]interface{} `json:"task_config"`
	CronExpression string                 `json:"cron_expression,omitempty"`
	Interval       *time.Duration         `json:"interval,omitempty"`
	NextExecution  *time.Time             `json:"next_execution,omitempty"`
	LastExecution  *time.Time             `json:"last_execution,omitempty"`
	Status         string                 `json:"status"`
	ExecutionCount int                    `json:"execution_count"`
	MaxExecutions  *int                   `json:"max_executions,omitempty"`
	StartTime      *time.Time             `json:"start_time,omitempty"`
	EndTime        *time.Time             `json:"end_time,omitempty"`
	Priority       string                 `json:"priority"`
	Timezone       string                 `json:"timezone"`
	Tags           []string               `json:"tags,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// Execution represents a task execution record.
type Execution struct {
	ID          string                 `json:"id"`
	ScheduleID  string                 `json:"schedule_id"`
	Status      string                 `json:"status"`
	StartedAt   time.Time              `json:"started_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    *time.Duration         `json:"duration,omitempty"`
	Result      map[string]interface{} `json:"result,omitempty"`
	Error       *ExecutionError        `json:"error,omitempty"`
	RetryCount  int                    `json:"retry_count"`
	Logs        []string               `json:"logs,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// Message represents an SMS or voice message entity.
type Message struct {
	ID           string                 `json:"id"`
	UserID       string                 `json:"user_id"`
	ContactID    string                 `json:"contact_id,omitempty"`
	Type         string                 `json:"type"` // sms, voice, etc.
	Direction    string                 `json:"direction"` // inbound, outbound
	From         string                 `json:"from"`
	To           string                 `json:"to"`
	Content      string                 `json:"content"`
	Status       string                 `json:"status"`
	ProviderID   string                 `json:"provider_id,omitempty"`
	ProviderData map[string]interface{} `json:"provider_data,omitempty"`
	Cost         *MessageCost           `json:"cost,omitempty"`
	DeliveredAt  *time.Time             `json:"delivered_at,omitempty"`
	FailedAt     *time.Time             `json:"failed_at,omitempty"`
	ErrorCode    *string                `json:"error_code,omitempty"`
	ErrorMessage *string                `json:"error_message,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// VoiceAgent represents a voice agent entity.
type VoiceAgent struct {
	ID            string                 `json:"id"`
	UserID        string                 `json:"user_id"`
	ContactID     string                 `json:"contact_id,omitempty"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description,omitempty"`
	VoiceConfig   map[string]interface{} `json:"voice_config"`
	SystemPrompt  string                 `json:"system_prompt,omitempty"`
	PhoneNumber   string                 `json:"phone_number,omitempty"`
	Status        string                 `json:"status"`
	ProviderID    string                 `json:"provider_id,omitempty"`
	ProviderData  map[string]interface{} `json:"provider_data,omitempty"`
	KnowledgeBase *string                `json:"knowledge_base,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// Config represents a configuration entity.
type Config struct {
	Key       string      `json:"key"`
	Value     interface{} `json:"value"`
	UserID    *string     `json:"user_id,omitempty"`
	Type      string      `json:"type"` // string, int, bool, json, etc.
	IsSecret  bool        `json:"is_secret"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// Query and filter types

// ListFilter represents common filtering options for list operations.
type ListFilter struct {
	// Limit specifies maximum number of results
	Limit *int `json:"limit,omitempty"`

	// Offset for pagination
	Offset *int `json:"offset,omitempty"`

	// SortBy specifies the field to sort by
	SortBy *string `json:"sort_by,omitempty"`

	// SortOrder specifies ascending or descending order
	SortOrder *string `json:"sort_order,omitempty"`

	// StartDate filters entities created after this date
	StartDate *time.Time `json:"start_date,omitempty"`

	// EndDate filters entities created before this date
	EndDate *time.Time `json:"end_date,omitempty"`

	// Fields specifies which fields to include in results
	Fields []string `json:"fields,omitempty"`

	// Filters contains additional filtering criteria
	Filters map[string]interface{} `json:"filters,omitempty"`
}

// ListResult represents paginated results from list operations.
type ListResult[T any] struct {
	// Items is the list of entities
	Items []T `json:"items"`

	// Total is the total number of entities matching the filter
	Total int64 `json:"total"`

	// HasMore indicates if there are more results available
	HasMore bool `json:"has_more"`

	// NextOffset for pagination
	NextOffset *int `json:"next_offset,omitempty"`
}

// ContactSearchQuery represents search criteria for contacts.
type ContactSearchQuery struct {
	// Query is the search term
	Query string `json:"query"`

	// UserID limits search to a specific user's contacts
	UserID *string `json:"user_id,omitempty"`

	// Fields specifies which fields to search in
	Fields []string `json:"fields,omitempty"`

	// Limit specifies maximum number of results
	Limit *int `json:"limit,omitempty"`
}


// DeliveryInfo represents delivery information for messages.
type DeliveryInfo struct {
	// DeliveredAt when the message was delivered
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`

	// FailedAt when the message failed
	FailedAt *time.Time `json:"failed_at,omitempty"`

	// ErrorCode if delivery failed
	ErrorCode *string `json:"error_code,omitempty"`

	// ErrorMessage provides details about delivery failure
	ErrorMessage *string `json:"error_message,omitempty"`

	// Attempts number of delivery attempts
	Attempts int `json:"attempts"`

	// ProviderResponse raw response from provider
	ProviderResponse map[string]interface{} `json:"provider_response,omitempty"`
}


