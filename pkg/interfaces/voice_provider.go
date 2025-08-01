// Package interfaces defines the core contracts for voice communication providers.
// This interface abstracts voice service providers like VAPI, enabling consistent
// voice call management across different implementations.
package interfaces

import (
	"context"
	"time"
)

// VoiceProvider defines the contract for voice service providers.
// Implementations should handle provider-specific authentication, call routing,
// and real-time communication while maintaining a consistent interface.
type VoiceProvider interface {
	// CreateCall initiates a new voice call with the specified parameters.
	// Returns call information and any error encountered.
	CreateCall(ctx context.Context, req VoiceCallRequest) (*VoiceCallResponse, error)

	// GetCall retrieves information about an existing call.
	GetCall(ctx context.Context, callID string) (*VoiceCallInfo, error)

	// ListCalls retrieves a list of calls based on filter criteria.
	ListCalls(ctx context.Context, filter CallFilter) (*CallList, error)

	// UpdateCall modifies an existing call (e.g., transfer, hold, mute).
	UpdateCall(ctx context.Context, callID string, update CallUpdate) error

	// EndCall terminates an active call.
	EndCall(ctx context.Context, callID string) error

	// GetCallRecording retrieves recording information for a completed call.
	GetCallRecording(ctx context.Context, callID string) (*CallRecording, error)

	// GetCallTranscript retrieves the transcript for a completed call.
	GetCallTranscript(ctx context.Context, callID string) (*CallTranscript, error)

	// GetProviderInfo returns information about the voice provider.
	GetProviderInfo() VoiceProviderInfo

	// RegisterWebhook registers a webhook URL for call events.
	RegisterWebhook(ctx context.Context, webhookURL string, events []CallEventType) error

	// Close releases any resources held by the provider.
	Close() error
}

// VoiceCallRequest represents a request to create a voice call.
type VoiceCallRequest struct {
	// To is the destination phone number in E.164 format
	To string `json:"to" validate:"required,e164"`

	// From is the caller phone number or voice agent ID
	From string `json:"from" validate:"required"`

	// Assistant contains the AI assistant configuration
	Assistant *VoiceAssistant `json:"assistant,omitempty"`

	// CallType specifies the type of call (inbound, outbound, conference)
	CallType CallType `json:"call_type"`

	// MaxDuration sets the maximum call duration in seconds
	MaxDuration *int `json:"max_duration,omitempty"`

	// Record indicates whether to record the call
	Record bool `json:"record,omitempty"`

	// Transcribe indicates whether to transcribe the call
	Transcribe bool `json:"transcribe,omitempty"`

	// ScheduledTime for future calls (optional)
	ScheduledTime *time.Time `json:"scheduled_time,omitempty"`

	// Metadata for provider-specific options
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// VoiceCallResponse represents the response from creating a voice call.
type VoiceCallResponse struct {
	// CallID is the unique identifier for the call
	CallID string `json:"call_id"`

	// Status is the initial status of the call
	Status CallStatus `json:"status"`

	// CreatedAt is when the call was created
	CreatedAt time.Time `json:"created_at"`

	// EstimatedCost if available
	EstimatedCost *CallCost `json:"estimated_cost,omitempty"`

	// ProviderResponse contains raw provider response data
	ProviderResponse map[string]interface{} `json:"provider_response,omitempty"`
}

// VoiceCallInfo represents detailed information about a voice call.
type VoiceCallInfo struct {
	// CallID is the unique identifier for the call
	CallID string `json:"call_id"`

	// Status is the current status of the call
	Status CallStatus `json:"status"`

	// To is the destination phone number
	To string `json:"to"`

	// From is the source phone number or assistant ID
	From string `json:"from"`

	// StartedAt is when the call started
	StartedAt *time.Time `json:"started_at,omitempty"`

	// EndedAt is when the call ended
	EndedAt *time.Time `json:"ended_at,omitempty"`

	// Duration in seconds (only available after call ends)
	Duration *int `json:"duration,omitempty"`

	// Cost information if available
	Cost *CallCost `json:"cost,omitempty"`

	// RecordingURL if call was recorded
	RecordingURL *string `json:"recording_url,omitempty"`

	// TranscriptID if call was transcribed
	TranscriptID *string `json:"transcript_id,omitempty"`

	// Assistant configuration used
	Assistant *VoiceAssistant `json:"assistant,omitempty"`

	// Events timeline of call events
	Events []CallEvent `json:"events,omitempty"`

	// Metadata additional call information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// VoiceAssistant represents an AI assistant configuration for voice calls.
type VoiceAssistant struct {
	// ID is the assistant identifier
	ID string `json:"id,omitempty"`

	// Name is the assistant name
	Name string `json:"name"`

	// Voice configuration
	Voice *VoiceConfig `json:"voice,omitempty"`

	// Model specifies the AI model to use
	Model string `json:"model,omitempty"`

	// SystemPrompt provides instructions to the AI
	SystemPrompt string `json:"system_prompt,omitempty"`

	// Temperature controls AI response randomness (0.0-1.0)
	Temperature *float64 `json:"temperature,omitempty"`

	// MaxTokens limits response length
	MaxTokens *int `json:"max_tokens,omitempty"`

	// Tools available to the assistant
	Tools []AssistantTool `json:"tools,omitempty"`

	// KnowledgeBase for context
	KnowledgeBase *string `json:"knowledge_base,omitempty"`
}

// VoiceConfig represents voice synthesis configuration.
type VoiceConfig struct {
	// Provider specifies the voice synthesis provider
	Provider string `json:"provider"`

	// VoiceID identifies the specific voice
	VoiceID string `json:"voice_id"`

	// Speed controls speech rate (0.25-4.0, default 1.0)
	Speed *float64 `json:"speed,omitempty"`

	// Pitch controls voice pitch (-20.0 to 20.0, default 0.0)
	Pitch *float64 `json:"pitch,omitempty"`

	// Volume controls voice volume (0.0-1.0, default 1.0)
	Volume *float64 `json:"volume,omitempty"`

	// Language for voice synthesis
	Language string `json:"language,omitempty"`
}

// AssistantTool represents a tool available to the voice assistant.
type AssistantTool struct {
	// Type specifies the tool type (function, webhook, etc.)
	Type string `json:"type"`

	// Name is the tool identifier
	Name string `json:"name"`

	// Description explains what the tool does
	Description string `json:"description"`

	// Parameters define the tool's input schema
	Parameters map[string]interface{} `json:"parameters,omitempty"`

	// URL for webhook-based tools
	URL *string `json:"url,omitempty"`
}

// CallFilter represents criteria for filtering calls in list operations.
type CallFilter struct {
	// Status filters by call status
	Status []CallStatus `json:"status,omitempty"`

	// From filters by source phone number or assistant
	From *string `json:"from,omitempty"`

	// To filters by destination phone number
	To *string `json:"to,omitempty"`

	// StartDate filters calls after this date
	StartDate *time.Time `json:"start_date,omitempty"`

	// EndDate filters calls before this date
	EndDate *time.Time `json:"end_date,omitempty"`

	// Limit specifies maximum number of results
	Limit *int `json:"limit,omitempty"`

	// Offset for pagination
	Offset *int `json:"offset,omitempty"`

	// SortBy specifies the field to sort by
	SortBy *string `json:"sort_by,omitempty"`

	// SortOrder specifies ascending or descending order
	SortOrder *string `json:"sort_order,omitempty"`
}

// CallList represents a paginated list of calls.
type CallList struct {
	// Calls is the list of call information
	Calls []VoiceCallInfo `json:"calls"`

	// Total is the total number of calls matching the filter
	Total int `json:"total"`

	// HasMore indicates if there are more results available
	HasMore bool `json:"has_more"`

	// NextOffset for pagination
	NextOffset *int `json:"next_offset,omitempty"`
}

// CallUpdate represents updates that can be applied to an active call.
type CallUpdate struct {
	// Action specifies the update action
	Action CallUpdateAction `json:"action"`

	// Parameters for the update action
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// CallRecording represents recording information for a call.
type CallRecording struct {
	// CallID is the associated call identifier
	CallID string `json:"call_id"`

	// RecordingID is the unique recording identifier
	RecordingID string `json:"recording_id"`

	// URL where the recording can be accessed
	URL string `json:"url"`

	// Duration of the recording in seconds
	Duration int `json:"duration"`

	// Format of the recording (mp3, wav, etc.)
	Format string `json:"format"`

	// Size of the recording file in bytes
	Size int64 `json:"size"`

	// CreatedAt is when the recording was created
	CreatedAt time.Time `json:"created_at"`

	// ExpiresAt is when the recording will expire (if applicable)
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// CallTranscript represents transcript information for a call.
type CallTranscript struct {
	// CallID is the associated call identifier
	CallID string `json:"call_id"`

	// TranscriptID is the unique transcript identifier
	TranscriptID string `json:"transcript_id"`

	// Content is the full transcript text
	Content string `json:"content"`

	// Messages contains structured conversation data
	Messages []TranscriptMessage `json:"messages,omitempty"`

	// Language of the transcript
	Language string `json:"language"`

	// Confidence score if available (0.0-1.0)
	Confidence *float64 `json:"confidence,omitempty"`

	// CreatedAt is when the transcript was created
	CreatedAt time.Time `json:"created_at"`
}

// TranscriptMessage represents a single message in a transcript.
type TranscriptMessage struct {
	// Speaker identifies who spoke (user, assistant, system)
	Speaker string `json:"speaker"`

	// Content is the message text
	Content string `json:"content"`

	// StartTime in seconds from call start
	StartTime float64 `json:"start_time"`

	// EndTime in seconds from call start
	EndTime float64 `json:"end_time"`

	// Confidence score for this message (0.0-1.0)
	Confidence *float64 `json:"confidence,omitempty"`
}

// CallEvent represents an event that occurred during a call.
type CallEvent struct {
	// Type is the event type
	Type CallEventType `json:"type"`

	// Timestamp when the event occurred
	Timestamp time.Time `json:"timestamp"`

	// Data contains event-specific information
	Data map[string]interface{} `json:"data,omitempty"`

	// Description provides human-readable event description
	Description string `json:"description,omitempty"`
}

// CallCost represents the cost of a voice call.
type CallCost struct {
	// Amount is the total cost
	Amount string `json:"amount"`

	// Currency is the currency code (ISO 4217)
	Currency string `json:"currency"`

	// Breakdown of cost components
	Breakdown []CostComponent `json:"breakdown,omitempty"`
}

// CostComponent represents a component of the total call cost.
type CostComponent struct {
	// Type describes the cost component (minutes, setup, etc.)
	Type string `json:"type"`

	// Amount for this component
	Amount string `json:"amount"`

	// Units (per minute, per call, etc.)
	Units string `json:"units,omitempty"`

	// Quantity of units
	Quantity *float64 `json:"quantity,omitempty"`
}

// VoiceProviderInfo contains information about the voice provider.
type VoiceProviderInfo struct {
	// Name of the provider
	Name string `json:"name"`

	// Version of the provider implementation
	Version string `json:"version"`

	// SupportedRegions where the provider operates
	SupportedRegions []string `json:"supported_regions"`

	// Capabilities supported by the provider
	Capabilities []string `json:"capabilities"`

	// VoiceModels available from the provider
	VoiceModels []VoiceModelInfo `json:"voice_models,omitempty"`

	// RateLimits imposed by the provider
	RateLimits map[string]int `json:"rate_limits,omitempty"`
}

// VoiceModelInfo provides information about available voice models.
type VoiceModelInfo struct {
	// ID is the model identifier
	ID string `json:"id"`

	// Name is the human-readable model name
	Name string `json:"name"`

	// Language supported by the model
	Language string `json:"language"`

	// Gender of the voice (male, female, neutral)
	Gender string `json:"gender,omitempty"`

	// Age range of the voice
	Age string `json:"age,omitempty"`

	// Description provides details about the voice
	Description string `json:"description,omitempty"`
}

// CallType represents the type of voice call.
type CallType string

const (
	CallTypeInbound    CallType = "inbound"
	CallTypeOutbound   CallType = "outbound"
	CallTypeConference CallType = "conference"
)

// CallStatus represents the current status of a voice call.
type CallStatus string

const (
	CallStatusQueued     CallStatus = "queued"
	CallStatusRinging    CallStatus = "ringing"
	CallStatusInProgress CallStatus = "in-progress"
	CallStatusCompleted  CallStatus = "completed"
	CallStatusFailed     CallStatus = "failed"
	CallStatusBusy       CallStatus = "busy"
	CallStatusNoAnswer   CallStatus = "no-answer"
	CallStatusCanceled   CallStatus = "canceled"
)

// IsTerminal returns true if the call status represents a final state.
func (s CallStatus) IsTerminal() bool {
	switch s {
	case CallStatusCompleted, CallStatusFailed, CallStatusBusy, CallStatusNoAnswer, CallStatusCanceled:
		return true
	default:
		return false
	}
}

// IsActive returns true if the call is currently active.
func (s CallStatus) IsActive() bool {
	switch s {
	case CallStatusRinging, CallStatusInProgress:
		return true
	default:
		return false
	}
}

// CallEventType represents types of events that can occur during a call.
type CallEventType string

const (
	CallEventStarted        CallEventType = "call.started"
	CallEventEnded          CallEventType = "call.ended"
	CallEventAnswered       CallEventType = "call.answered"
	CallEventHangup         CallEventType = "call.hangup"
	CallEventRecordingStart CallEventType = "recording.started"
	CallEventRecordingEnd   CallEventType = "recording.ended"
	CallEventTransferStart  CallEventType = "transfer.started"
	CallEventTransferEnd    CallEventType = "transfer.ended"
	CallEventError          CallEventType = "call.error"
	CallEventSpeechStart    CallEventType = "speech.started"
	CallEventSpeechEnd      CallEventType = "speech.ended"
	CallEventMessage        CallEventType = "message"
)

// CallUpdateAction represents actions that can be performed on an active call.
type CallUpdateAction string

const (
	CallActionHold     CallUpdateAction = "hold"
	CallActionUnhold   CallUpdateAction = "unhold"
	CallActionMute     CallUpdateAction = "mute"
	CallActionUnmute   CallUpdateAction = "unmute"
	CallActionTransfer CallUpdateAction = "transfer"
	CallActionRecord   CallUpdateAction = "record"
	CallActionStopRecord CallUpdateAction = "stop_record"
)