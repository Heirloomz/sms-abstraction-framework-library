// Package interfaces defines the core contracts for the abstracted SMS CLI system.
// These interfaces enable provider-agnostic implementations and facilitate testing.
package interfaces

import (
	"context"
	"time"
)

// SMSProvider defines the contract for SMS service providers.
// Implementations should handle provider-specific authentication, rate limiting,
// and error handling while exposing a consistent interface.
type SMSProvider interface {
	// Send sends an SMS message to the specified phone number.
	// Returns a message ID for tracking purposes and any error encountered.
	Send(ctx context.Context, req SMSRequest) (*SMSResponse, error)

	// GetStatus retrieves the delivery status of a previously sent message.
	// The messageID should be obtained from a previous Send call.
	GetStatus(ctx context.Context, messageID string) (*SMSStatus, error)

	// ValidateNumber validates if a phone number is capable of receiving SMS.
	// Returns validation result with carrier information if available.
	ValidateNumber(ctx context.Context, phoneNumber string) (*NumberValidation, error)

	// GetProviderInfo returns information about the SMS provider.
	GetProviderInfo() ProviderInfo

	// Close releases any resources held by the provider.
	Close() error
}

// SMSRequest represents a request to send an SMS message.
type SMSRequest struct {
	// To is the destination phone number in E.164 format (e.g., +1234567890)
	To string `json:"to" validate:"required,e164"`

	// From is the sender phone number or short code
	From string `json:"from" validate:"required"`

	// Body is the message content
	Body string `json:"body" validate:"required,max=1600"`

	// MediaURLs contains URLs to media files (MMS only)
	MediaURLs []string `json:"media_urls,omitempty"`

	// MessageType specifies the type of message (SMS, MMS)
	MessageType MessageType `json:"message_type,omitempty"`

	// Priority indicates message priority level
	Priority MessagePriority `json:"priority,omitempty"`

	// ScheduledTime for future delivery (optional)
	ScheduledTime *time.Time `json:"scheduled_time,omitempty"`

	// Metadata for provider-specific options
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SMSResponse represents the response from sending an SMS message.
type SMSResponse struct {
	// MessageID is the unique identifier for tracking the message
	MessageID string `json:"message_id"`

	// Status is the initial status of the message
	Status MessageStatus `json:"status"`

	// Cost information if available
	Cost *MessageCost `json:"cost,omitempty"`

	// ProviderResponse contains raw provider response data
	ProviderResponse map[string]interface{} `json:"provider_response,omitempty"`

	// CreatedAt is when the message was created
	CreatedAt time.Time `json:"created_at"`
}

// SMSStatus represents the current status of an SMS message.
type SMSStatus struct {
	// MessageID is the unique identifier for the message
	MessageID string `json:"message_id"`

	// Status is the current delivery status
	Status MessageStatus `json:"status"`

	// UpdatedAt is when the status was last updated
	UpdatedAt time.Time `json:"updated_at"`

	// ErrorCode if the message failed
	ErrorCode *string `json:"error_code,omitempty"`

	// ErrorMessage provides details about any error
	ErrorMessage *string `json:"error_message,omitempty"`

	// DeliveredAt is when the message was delivered (if applicable)
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
}

// NumberValidation represents the result of phone number validation.
type NumberValidation struct {
	// PhoneNumber is the validated number in E.164 format
	PhoneNumber string `json:"phone_number"`

	// IsValid indicates if the number is valid
	IsValid bool `json:"is_valid"`

	// IsMobile indicates if the number is a mobile number
	IsMobile bool `json:"is_mobile"`

	// Carrier information if available
	Carrier *CarrierInfo `json:"carrier,omitempty"`

	// Country information
	Country *CountryInfo `json:"country,omitempty"`

	// ValidationErrors contains any validation issues
	ValidationErrors []string `json:"validation_errors,omitempty"`
}

// CarrierInfo provides information about the phone number's carrier.
type CarrierInfo struct {
	Name         string `json:"name"`
	Type         string `json:"type"` // mobile, landline, voip, etc.
	MobileCountryCode string `json:"mobile_country_code,omitempty"`
	MobileNetworkCode string `json:"mobile_network_code,omitempty"`
}

// CountryInfo provides information about the phone number's country.
type CountryInfo struct {
	Code        string `json:"code"`         // ISO 3166-1 alpha-2 country code
	Name        string `json:"name"`         // Country name
	CountryCode string `json:"country_code"` // International dialing code
}

// MessageCost represents the cost of sending a message.
type MessageCost struct {
	Amount   string `json:"amount"`   // Decimal string representation
	Currency string `json:"currency"` // ISO 4217 currency code
	Unit     string `json:"unit"`     // per message, per segment, etc.
}

// ProviderInfo contains information about the SMS provider.
type ProviderInfo struct {
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	SupportedRegions []string         `json:"supported_regions"`
	Capabilities    []string          `json:"capabilities"`
	RateLimits      map[string]int    `json:"rate_limits"`
	Configuration   map[string]string `json:"configuration"`
}

// MessageType represents the type of message being sent.
type MessageType string

const (
	MessageTypeSMS MessageType = "sms"
	MessageTypeMMS MessageType = "mms"
)

// MessagePriority represents the priority level of a message.
type MessagePriority string

const (
	MessagePriorityLow    MessagePriority = "low"
	MessagePriorityNormal MessagePriority = "normal"
	MessagePriorityHigh   MessagePriority = "high"
	MessagePriorityUrgent MessagePriority = "urgent"
)

// MessageStatus represents the current status of a message.
type MessageStatus string

const (
	StatusQueued     MessageStatus = "queued"     // Message is queued for sending
	StatusSending    MessageStatus = "sending"    // Message is being sent
	StatusSent       MessageStatus = "sent"       // Message has been sent to carrier
	StatusDelivered  MessageStatus = "delivered"  // Message was delivered to recipient
	StatusFailed     MessageStatus = "failed"     // Message failed to send
	StatusUndelivered MessageStatus = "undelivered" // Message failed to deliver
	StatusRejected   MessageStatus = "rejected"   // Message was rejected by carrier
	StatusCanceled   MessageStatus = "canceled"   // Message was canceled
)

// IsTerminal returns true if the status represents a final state.
func (s MessageStatus) IsTerminal() bool {
	switch s {
	case StatusDelivered, StatusFailed, StatusUndelivered, StatusRejected, StatusCanceled:
		return true
	default:
		return false
	}
}

// IsSuccess returns true if the status represents a successful delivery.
func (s MessageStatus) IsSuccess() bool {
	return s == StatusDelivered
}

// IsError returns true if the status represents an error state.
func (s MessageStatus) IsError() bool {
	switch s {
	case StatusFailed, StatusUndelivered, StatusRejected:
		return true
	default:
		return false
	}
}