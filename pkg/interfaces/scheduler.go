// Package interfaces defines the core contracts for scheduling services.
// This interface abstracts different scheduling implementations, enabling
// consistent task scheduling across different backends and providers.
package interfaces

import (
	"context"
	"time"
)

// Scheduler defines the contract for task scheduling services.
// Implementations should handle job persistence, execution, and lifecycle management
// while providing a consistent interface for scheduling operations.
type Scheduler interface {
	// Schedule creates a new scheduled task with the specified configuration.
	Schedule(ctx context.Context, req ScheduleRequest) (*ScheduleResponse, error)

	// Cancel removes a scheduled task, preventing future executions.
	Cancel(ctx context.Context, scheduleID string) error

	// List retrieves scheduled tasks based on filter criteria.
	List(ctx context.Context, filter ScheduleFilter) (*ScheduleList, error)

	// Update modifies an existing scheduled task.
	Update(ctx context.Context, scheduleID string, update ScheduleUpdate) error

	// Get retrieves information about a specific scheduled task.
	Get(ctx context.Context, scheduleID string) (*ScheduleInfo, error)

	// Pause temporarily stops a scheduled task without removing it.
	Pause(ctx context.Context, scheduleID string) error

	// Resume restarts a paused scheduled task.
	Resume(ctx context.Context, scheduleID string) error

	// GetExecutions retrieves execution history for a scheduled task.
	GetExecutions(ctx context.Context, scheduleID string, filter ExecutionFilter) (*ExecutionList, error)

	// GetSchedulerInfo returns information about the scheduler implementation.
	GetSchedulerInfo() SchedulerInfo

	// Start initializes the scheduler (if not auto-starting).
	Start(ctx context.Context) error

	// Stop gracefully shuts down the scheduler.
	Stop(ctx context.Context) error

	// Close releases any resources held by the scheduler.
	Close() error
}

// ScheduleRequest represents a request to create a scheduled task.
type ScheduleRequest struct {
	// Name is a human-readable identifier for the schedule
	Name string `json:"name" validate:"required"`

	// Description provides details about what the schedule does
	Description string `json:"description,omitempty"`

	// CronExpression defines when the task should run (Unix cron format)
	CronExpression string `json:"cron_expression,omitempty"`

	// Interval specifies recurring execution interval
	Interval *time.Duration `json:"interval,omitempty"`

	// StartTime specifies when the schedule should start
	StartTime *time.Time `json:"start_time,omitempty"`

	// EndTime specifies when the schedule should stop
	EndTime *time.Time `json:"end_time,omitempty"`

	// MaxExecutions limits the number of times the task can run
	MaxExecutions *int `json:"max_executions,omitempty"`

	// TaskType identifies the type of task to execute
	TaskType TaskType `json:"task_type" validate:"required"`

	// TaskConfig contains task-specific configuration
	TaskConfig map[string]interface{} `json:"task_config" validate:"required"`

	// Priority affects execution order when multiple tasks are ready
	Priority SchedulePriority `json:"priority,omitempty"`

	// Timezone for cron expressions and time calculations
	Timezone string `json:"timezone,omitempty"`

	// RetryPolicy defines how to handle task failures
	RetryPolicy *RetryPolicy `json:"retry_policy,omitempty"`

	// Tags for organizing and filtering schedules
	Tags []string `json:"tags,omitempty"`

	// Metadata for additional information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ScheduleResponse represents the response from creating a scheduled task.
type ScheduleResponse struct {
	// ScheduleID is the unique identifier for the schedule
	ScheduleID string `json:"schedule_id"`

	// Status is the initial status of the schedule
	Status ScheduleStatus `json:"status"`

	// NextExecution is when the task will next run
	NextExecution *time.Time `json:"next_execution,omitempty"`

	// CreatedAt is when the schedule was created
	CreatedAt time.Time `json:"created_at"`
}

// ScheduleInfo represents detailed information about a scheduled task.
type ScheduleInfo struct {
	// ScheduleID is the unique identifier
	ScheduleID string `json:"schedule_id"`

	// Name is the schedule name
	Name string `json:"name"`

	// Description provides details about the schedule
	Description string `json:"description,omitempty"`

	// Status is the current status
	Status ScheduleStatus `json:"status"`

	// CronExpression for recurring schedules
	CronExpression string `json:"cron_expression,omitempty"`

	// Interval for recurring schedules
	Interval *time.Duration `json:"interval,omitempty"`

	// StartTime when the schedule starts
	StartTime *time.Time `json:"start_time,omitempty"`

	// EndTime when the schedule ends
	EndTime *time.Time `json:"end_time,omitempty"`

	// NextExecution when the task will next run
	NextExecution *time.Time `json:"next_execution,omitempty"`

	// LastExecution when the task last ran
	LastExecution *time.Time `json:"last_execution,omitempty"`

	// ExecutionCount total number of executions
	ExecutionCount int `json:"execution_count"`

	// MaxExecutions execution limit
	MaxExecutions *int `json:"max_executions,omitempty"`

	// TaskType identifies the task type
	TaskType TaskType `json:"task_type"`

	// TaskConfig contains task configuration
	TaskConfig map[string]interface{} `json:"task_config"`

	// Priority affects execution order
	Priority SchedulePriority `json:"priority"`

	// Timezone for time calculations
	Timezone string `json:"timezone"`

	// RetryPolicy for handling failures
	RetryPolicy *RetryPolicy `json:"retry_policy,omitempty"`

	// Tags for organization
	Tags []string `json:"tags,omitempty"`

	// CreatedAt when the schedule was created
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt when the schedule was last modified
	UpdatedAt time.Time `json:"updated_at"`

	// Metadata additional information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ScheduleFilter represents criteria for filtering schedules.
type ScheduleFilter struct {
	// Status filters by schedule status
	Status []ScheduleStatus `json:"status,omitempty"`

	// TaskType filters by task type
	TaskType []TaskType `json:"task_type,omitempty"`

	// Tags filters by tags (schedule must have all specified tags)
	Tags []string `json:"tags,omitempty"`

	// StartDate filters schedules created after this date
	StartDate *time.Time `json:"start_date,omitempty"`

	// EndDate filters schedules created before this date
	EndDate *time.Time `json:"end_date,omitempty"`

	// NamePattern filters by name pattern (supports wildcards)
	NamePattern *string `json:"name_pattern,omitempty"`

	// Limit specifies maximum number of results
	Limit *int `json:"limit,omitempty"`

	// Offset for pagination
	Offset *int `json:"offset,omitempty"`

	// SortBy specifies the field to sort by
	SortBy *string `json:"sort_by,omitempty"`

	// SortOrder specifies ascending or descending order
	SortOrder *string `json:"sort_order,omitempty"`
}

// ScheduleList represents a paginated list of schedules.
type ScheduleList struct {
	// Schedules is the list of schedule information
	Schedules []ScheduleInfo `json:"schedules"`

	// Total is the total number of schedules matching the filter
	Total int `json:"total"`

	// HasMore indicates if there are more results available
	HasMore bool `json:"has_more"`

	// NextOffset for pagination
	NextOffset *int `json:"next_offset,omitempty"`
}

// ScheduleUpdate represents updates that can be applied to a schedule.
type ScheduleUpdate struct {
	// Name updates the schedule name
	Name *string `json:"name,omitempty"`

	// Description updates the schedule description
	Description *string `json:"description,omitempty"`

	// CronExpression updates the cron expression
	CronExpression *string `json:"cron_expression,omitempty"`

	// Interval updates the execution interval
	Interval *time.Duration `json:"interval,omitempty"`

	// StartTime updates when the schedule starts
	StartTime *time.Time `json:"start_time,omitempty"`

	// EndTime updates when the schedule ends
	EndTime *time.Time `json:"end_time,omitempty"`

	// MaxExecutions updates the execution limit
	MaxExecutions *int `json:"max_executions,omitempty"`

	// TaskConfig updates task-specific configuration
	TaskConfig map[string]interface{} `json:"task_config,omitempty"`

	// Priority updates execution priority
	Priority *SchedulePriority `json:"priority,omitempty"`

	// Timezone updates the timezone
	Timezone *string `json:"timezone,omitempty"`

	// RetryPolicy updates the retry policy
	RetryPolicy *RetryPolicy `json:"retry_policy,omitempty"`

	// Tags updates the tags (replaces existing tags)
	Tags []string `json:"tags,omitempty"`

	// Metadata updates additional information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ExecutionFilter represents criteria for filtering task executions.
type ExecutionFilter struct {
	// Status filters by execution status
	Status []ExecutionStatus `json:"status,omitempty"`

	// StartDate filters executions after this date
	StartDate *time.Time `json:"start_date,omitempty"`

	// EndDate filters executions before this date
	EndDate *time.Time `json:"end_date,omitempty"`

	// Limit specifies maximum number of results
	Limit *int `json:"limit,omitempty"`

	// Offset for pagination
	Offset *int `json:"offset,omitempty"`

	// SortOrder specifies order (default: newest first)
	SortOrder *string `json:"sort_order,omitempty"`
}

// ExecutionList represents a paginated list of task executions.
type ExecutionList struct {
	// Executions is the list of execution information
	Executions []ExecutionInfo `json:"executions"`

	// Total is the total number of executions matching the filter
	Total int `json:"total"`

	// HasMore indicates if there are more results available
	HasMore bool `json:"has_more"`

	// NextOffset for pagination
	NextOffset *int `json:"next_offset,omitempty"`
}

// ExecutionInfo represents information about a task execution.
type ExecutionInfo struct {
	// ExecutionID is the unique identifier for this execution
	ExecutionID string `json:"execution_id"`

	// ScheduleID is the associated schedule identifier
	ScheduleID string `json:"schedule_id"`

	// Status is the execution status
	Status ExecutionStatus `json:"status"`

	// StartedAt when the execution started
	StartedAt time.Time `json:"started_at"`

	// CompletedAt when the execution completed (if finished)
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// Duration how long the execution took
	Duration *time.Duration `json:"duration,omitempty"`

	// Result contains execution result data
	Result map[string]interface{} `json:"result,omitempty"`

	// Error contains error information if execution failed
	Error *ExecutionError `json:"error,omitempty"`

	// RetryCount how many times this execution was retried
	RetryCount int `json:"retry_count"`

	// Logs contains execution logs
	Logs []string `json:"logs,omitempty"`
}

// ExecutionError represents an error that occurred during task execution.
type ExecutionError struct {
	// Code is the error code
	Code string `json:"code"`

	// Message is the error message
	Message string `json:"message"`

	// Details provides additional error information
	Details map[string]interface{} `json:"details,omitempty"`

	// Recoverable indicates if the error can be retried
	Recoverable bool `json:"recoverable"`
}

// RetryPolicy defines how to handle task execution failures.
type RetryPolicy struct {
	// MaxRetries is the maximum number of retry attempts
	MaxRetries int `json:"max_retries"`

	// InitialDelay is the delay before the first retry
	InitialDelay time.Duration `json:"initial_delay"`

	// MaxDelay is the maximum delay between retries
	MaxDelay time.Duration `json:"max_delay"`

	// BackoffMultiplier increases delay between retries (exponential backoff)
	BackoffMultiplier float64 `json:"backoff_multiplier"`

	// RetriableErrors specifies which errors should trigger retries
	RetriableErrors []string `json:"retriable_errors,omitempty"`
}

// SchedulerInfo provides information about the scheduler implementation.
type SchedulerInfo struct {
	// Name of the scheduler implementation
	Name string `json:"name"`

	// Version of the scheduler
	Version string `json:"version"`

	// Status of the scheduler
	Status SchedulerStatus `json:"status"`

	// SupportedTaskTypes lists supported task types
	SupportedTaskTypes []TaskType `json:"supported_task_types"`

	// Capabilities describes scheduler features
	Capabilities []string `json:"capabilities"`

	// Configuration shows current scheduler settings
	Configuration map[string]interface{} `json:"configuration"`

	// Statistics provides runtime metrics
	Statistics *SchedulerStatistics `json:"statistics,omitempty"`
}

// SchedulerStatistics provides runtime metrics about the scheduler.
type SchedulerStatistics struct {
	// ActiveSchedules is the number of active schedules
	ActiveSchedules int `json:"active_schedules"`

	// TotalSchedules is the total number of schedules
	TotalSchedules int `json:"total_schedules"`

	// RunningTasks is the number of currently executing tasks
	RunningTasks int `json:"running_tasks"`

	// CompletedExecutions in the last 24 hours
	CompletedExecutions int `json:"completed_executions"`

	// FailedExecutions in the last 24 hours
	FailedExecutions int `json:"failed_executions"`

	// AverageExecutionTime in milliseconds
	AverageExecutionTime float64 `json:"average_execution_time"`

	// Uptime of the scheduler
	Uptime time.Duration `json:"uptime"`
}

// TaskType represents different types of scheduled tasks.
type TaskType string

const (
	TaskTypeSMS        TaskType = "sms"
	TaskTypeVoiceCall  TaskType = "voice_call"
	TaskTypeHTTPRequest TaskType = "http_request"
	TaskTypeScript     TaskType = "script"
	TaskTypeFunction   TaskType = "function"
	TaskTypeWebhook    TaskType = "webhook"
	TaskTypeEmail      TaskType = "email"
	TaskTypeCustom     TaskType = "custom"
)

// SchedulePriority represents the priority level of a scheduled task.
type SchedulePriority string

const (
	SchedulePriorityLow      SchedulePriority = "low"
	SchedulePriorityNormal   SchedulePriority = "normal"
	SchedulePriorityHigh     SchedulePriority = "high"
	SchedulePriorityCritical SchedulePriority = "critical"
)

// ScheduleStatus represents the current status of a schedule.
type ScheduleStatus string

const (
	ScheduleStatusActive   ScheduleStatus = "active"   // Schedule is running
	ScheduleStatusPaused   ScheduleStatus = "paused"   // Schedule is temporarily stopped
	ScheduleStatusCompleted ScheduleStatus = "completed" // Schedule has finished (max executions reached or end time passed)
	ScheduleStatusFailed   ScheduleStatus = "failed"   // Schedule failed to execute
	ScheduleStatusCanceled ScheduleStatus = "canceled" // Schedule was canceled
)

// IsActive returns true if the schedule can execute tasks.
func (s ScheduleStatus) IsActive() bool {
	return s == ScheduleStatusActive
}

// IsTerminal returns true if the schedule is in a final state.
func (s ScheduleStatus) IsTerminal() bool {
	switch s {
	case ScheduleStatusCompleted, ScheduleStatusCanceled:
		return true
	default:
		return false
	}
}

// ExecutionStatus represents the status of a task execution.
type ExecutionStatus string

const (
	ExecutionStatusQueued    ExecutionStatus = "queued"    // Execution is queued
	ExecutionStatusRunning   ExecutionStatus = "running"   // Execution is in progress
	ExecutionStatusCompleted ExecutionStatus = "completed" // Execution completed successfully
	ExecutionStatusFailed    ExecutionStatus = "failed"    // Execution failed
	ExecutionStatusCanceled  ExecutionStatus = "canceled"  // Execution was canceled
	ExecutionStatusTimeout   ExecutionStatus = "timeout"   // Execution timed out
)

// IsTerminal returns true if the execution is in a final state.
func (s ExecutionStatus) IsTerminal() bool {
	switch s {
	case ExecutionStatusCompleted, ExecutionStatusFailed, ExecutionStatusCanceled, ExecutionStatusTimeout:
		return true
	default:
		return false
	}
}

// IsSuccess returns true if the execution completed successfully.
func (s ExecutionStatus) IsSuccess() bool {
	return s == ExecutionStatusCompleted
}

// SchedulerStatus represents the operational status of the scheduler.
type SchedulerStatus string

const (
	SchedulerStatusStarting SchedulerStatus = "starting" // Scheduler is starting up
	SchedulerStatusRunning  SchedulerStatus = "running"  // Scheduler is operational
	SchedulerStatusStopping SchedulerStatus = "stopping" // Scheduler is shutting down
	SchedulerStatusStopped  SchedulerStatus = "stopped"  // Scheduler is not running
	SchedulerStatusError    SchedulerStatus = "error"    // Scheduler encountered an error
)

// IsOperational returns true if the scheduler can process tasks.
func (s SchedulerStatus) IsOperational() bool {
	return s == SchedulerStatusRunning
}