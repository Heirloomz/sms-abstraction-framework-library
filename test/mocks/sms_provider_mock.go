// Package mocks provides mock implementations for testing SMS reminder system components.
// These mocks enable comprehensive testing without external dependencies.
package mocks

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

// MockSMSProvider provides a mock implementation of the SMSProvider interface for testing.
// It simulates various SMS provider behaviors including failures, delays, and status changes.
type MockSMSProvider struct {
	mu sync.RWMutex

	// Configuration options
	config MockSMSConfig

	// Internal state
	messages      map[string]*MockMessage
	messagesByTo  map[string][]string
	deliveryQueue []string
	closed        bool

	// Statistics
	stats MockSMSStats
}

// MockSMSConfig contains configuration options for the mock SMS provider.
type MockSMSConfig struct {
	// ProviderName for identification
	ProviderName string

	// FailureRate determines the probability of send failures (0.0 to 1.0)
	FailureRate float64

	// DelayRange specifies min and max delivery delay in seconds
	DelayRange [2]int

	// SupportedRegions list of supported country codes
	SupportedRegions []string

	// RateLimits for different operations (per minute)
	RateLimits map[string]int

	// TestPhoneNumbers that should trigger specific behaviors
	TestPhoneNumbers map[string]MockBehavior

	// AutoDelivery enables automatic message delivery simulation
	AutoDelivery bool

	// DeliveryInterval for automatic delivery updates
	DeliveryInterval time.Duration
}

// MockBehavior defines specific behaviors for test phone numbers.
type MockBehavior struct {
	// AlwaysFail forces failures for this number
	AlwaysFail bool

	// CustomDelay overrides default delay
	CustomDelay *time.Duration

	// CustomStatus overrides default status progression
	CustomStatus []interfaces.MessageStatus

	// CustomError provides specific error details
	CustomError *MockError
}

// MockMessage represents a message in the mock provider.
type MockMessage struct {
	ID               string
	Request          interfaces.SMSRequest
	Response         *interfaces.SMSResponse
	Status           interfaces.MessageStatus
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeliveredAt      *time.Time
	FailedAt         *time.Time
	ErrorCode        *string
	ErrorMessage     *string
	DeliveryAttempts int
	ProviderData     map[string]interface{}
	BehaviorOverride *MockBehavior
}

// MockError represents error details for mock failures.
type MockError struct {
	Code    string
	Message string
	Details map[string]interface{}
}

// MockSMSStats tracks statistics for the mock provider.
type MockSMSStats struct {
	MessagesSent      int
	MessagesDelivered int
	MessagesFailed    int
	TotalRequests     int
	FailedRequests    int
	AverageDelay      time.Duration
}

// NewMockSMSProvider creates a new mock SMS provider with default configuration.
func NewMockSMSProvider() *MockSMSProvider {
	return NewMockSMSProviderWithConfig(DefaultMockSMSConfig())
}

// NewMockSMSProviderWithConfig creates a mock SMS provider with custom configuration.
func NewMockSMSProviderWithConfig(config MockSMSConfig) *MockSMSProvider {
	provider := &MockSMSProvider{
		config:        config,
		messages:      make(map[string]*MockMessage),
		messagesByTo:  make(map[string][]string),
		deliveryQueue: make([]string, 0),
		stats:         MockSMSStats{},
	}

	// Start automatic delivery processor if enabled
	if config.AutoDelivery {
		go provider.deliveryProcessor()
	}

	return provider
}

// DefaultMockSMSConfig returns a default configuration for testing.
func DefaultMockSMSConfig() MockSMSConfig {
	return MockSMSConfig{
		ProviderName:     "MockSMS",
		FailureRate:      0.05, // 5% failure rate
		DelayRange:       [2]int{1, 10},
		SupportedRegions: []string{"US", "CA", "GB", "AU"},
		RateLimits: map[string]int{
			"send":     100,
			"status":   300,
			"validate": 200,
		},
		TestPhoneNumbers: map[string]MockBehavior{
			"+15551234567": {AlwaysFail: false},
			"+15551234568": {AlwaysFail: true, CustomError: &MockError{
				Code:    "INVALID_DESTINATION",
				Message: "Invalid destination number",
			}},
			"+15551234569": {CustomDelay: &[]time.Duration{30 * time.Second}[0]},
		},
		AutoDelivery:     true,
		DeliveryInterval: 2 * time.Second,
	}
}

// Send implements the SMSProvider interface for sending messages.
func (m *MockSMSProvider) Send(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	m.stats.TotalRequests++

	// Validate request
	if err := m.validateRequest(req); err != nil {
		m.stats.FailedRequests++
		return nil, err
	}

	// Generate message ID
	messageID := fmt.Sprintf("mock_%d_%d", time.Now().UnixNano(), rand.Intn(10000))

	// Check for test phone number behavior
	behavior := m.getPhoneBehavior(req.To)

	// Simulate immediate failure if configured
	if behavior != nil && behavior.AlwaysFail {
		m.stats.FailedRequests++
		if behavior.CustomError != nil {
			return nil, fmt.Errorf("%s: %s", behavior.CustomError.Code, behavior.CustomError.Message)
		}
		return nil, errors.New("simulated send failure")
	}

	// Simulate random failures
	if rand.Float64() < m.config.FailureRate {
		m.stats.FailedRequests++
		return nil, errors.New("simulated random failure")
	}

	// Create mock message
	now := time.Now()
	message := &MockMessage{
		ID:               messageID,
		Request:          req,
		Status:           interfaces.StatusQueued,
		CreatedAt:        now,
		UpdatedAt:        now,
		DeliveryAttempts: 0,
		ProviderData: map[string]interface{}{
			"provider":     m.config.ProviderName,
			"mock":         true,
			"test_number":  behavior != nil,
			"segment_count": len(req.Body)/160 + 1,
		},
		BehaviorOverride: behavior,
	}

	// Create response
	cost := &interfaces.MessageCost{
		Amount:   "0.0075",
		Currency: "USD",
		Unit:     "per message",
	}

	response := &interfaces.SMSResponse{
		MessageID:        messageID,
		Status:           interfaces.StatusQueued,
		Cost:             cost,
		ProviderResponse: message.ProviderData,
		CreatedAt:        now,
	}

	message.Response = response

	// Store message
	m.messages[messageID] = message
	m.messagesByTo[req.To] = append(m.messagesByTo[req.To], messageID)

	// Queue for delivery if auto-delivery is enabled
	if m.config.AutoDelivery {
		m.deliveryQueue = append(m.deliveryQueue, messageID)
	}

	m.stats.MessagesSent++

	return response, nil
}

// GetStatus implements the SMSProvider interface for checking message status.
func (m *MockSMSProvider) GetStatus(ctx context.Context, messageID string) (*interfaces.SMSStatus, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	message, exists := m.messages[messageID]
	if !exists {
		return nil, fmt.Errorf("message not found: %s", messageID)
	}

	status := &interfaces.SMSStatus{
		MessageID:    messageID,
		Status:       message.Status,
		UpdatedAt:    message.UpdatedAt,
		ErrorCode:    message.ErrorCode,
		ErrorMessage: message.ErrorMessage,
		DeliveredAt:  message.DeliveredAt,
	}

	return status, nil
}

// ValidateNumber implements the SMSProvider interface for number validation.
func (m *MockSMSProvider) ValidateNumber(ctx context.Context, phoneNumber string) (*interfaces.NumberValidation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	// Simple E.164 format validation
	if len(phoneNumber) < 10 || phoneNumber[0] != '+' {
		return &interfaces.NumberValidation{
			PhoneNumber:      phoneNumber,
			IsValid:          false,
			IsMobile:         false,
			ValidationErrors: []string{"Invalid E.164 format"},
		}, nil
	}

	// Mock carrier and country information
	validation := &interfaces.NumberValidation{
		PhoneNumber: phoneNumber,
		IsValid:     true,
		IsMobile:    true,
		Carrier: &interfaces.CarrierInfo{
			Name: "MockCarrier",
			Type: "mobile",
		},
		Country: &interfaces.CountryInfo{
			Code:        "US",
			Name:        "United States",
			CountryCode: "+1",
		},
	}

	// Special test numbers
	if behavior := m.getPhoneBehavior(phoneNumber); behavior != nil {
		if behavior.AlwaysFail {
			validation.IsValid = false
			validation.ValidationErrors = []string{"Test number configured to fail"}
		}
	}

	return validation, nil
}

// GetProviderInfo implements the SMSProvider interface.
func (m *MockSMSProvider) GetProviderInfo() interfaces.ProviderInfo {
	return interfaces.ProviderInfo{
		Name:             m.config.ProviderName,
		Version:          "1.0.0-mock",
		SupportedRegions: m.config.SupportedRegions,
		Capabilities:     []string{"sms", "mms", "delivery_status", "number_validation"},
		RateLimits:       m.config.RateLimits,
		Configuration: map[string]string{
			"mode":           "mock",
			"failure_rate":   fmt.Sprintf("%.2f", m.config.FailureRate),
			"auto_delivery":  fmt.Sprintf("%t", m.config.AutoDelivery),
		},
	}
}

// Close implements the SMSProvider interface.
func (m *MockSMSProvider) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.closed = true
	return nil
}

// Mock-specific methods for testing

// GetStats returns current statistics for the mock provider.
func (m *MockSMSProvider) GetStats() MockSMSStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

// GetMessage returns a specific message for testing.
func (m *MockSMSProvider) GetMessage(messageID string) (*MockMessage, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	message, exists := m.messages[messageID]
	return message, exists
}

// GetMessagesByPhoneNumber returns all messages sent to a phone number.
func (m *MockSMSProvider) GetMessagesByPhoneNumber(phoneNumber string) []*MockMessage {
	m.mu.RLock()
	defer m.mu.RUnlock()

	messageIDs := m.messagesByTo[phoneNumber]
	messages := make([]*MockMessage, 0, len(messageIDs))

	for _, id := range messageIDs {
		if message, exists := m.messages[id]; exists {
			messages = append(messages, message)
		}
	}

	return messages
}

// SimulateDelivery manually triggers delivery for a message.
func (m *MockSMSProvider) SimulateDelivery(messageID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	message, exists := m.messages[messageID]
	if !exists {
		return fmt.Errorf("message not found: %s", messageID)
	}

	return m.processDelivery(message)
}

// SimulateFailure manually triggers failure for a message.
func (m *MockSMSProvider) SimulateFailure(messageID string, errorCode, errorMessage string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	message, exists := m.messages[messageID]
	if !exists {
		return fmt.Errorf("message not found: %s", messageID)
	}

	now := time.Now()
	message.Status = interfaces.StatusFailed
	message.UpdatedAt = now
	message.FailedAt = &now
	message.ErrorCode = &errorCode
	message.ErrorMessage = &errorMessage
	message.DeliveryAttempts++

	m.stats.MessagesFailed++

	return nil
}

// Reset clears all messages and resets statistics.
func (m *MockSMSProvider) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = make(map[string]*MockMessage)
	m.messagesByTo = make(map[string][]string)
	m.deliveryQueue = make([]string, 0)
	m.stats = MockSMSStats{}
}

// SetBehavior configures behavior for a specific phone number.
func (m *MockSMSProvider) SetBehavior(phoneNumber string, behavior MockBehavior) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.config.TestPhoneNumbers == nil {
		m.config.TestPhoneNumbers = make(map[string]MockBehavior)
	}
	m.config.TestPhoneNumbers[phoneNumber] = behavior
}

// Internal helper methods

func (m *MockSMSProvider) validateRequest(req interfaces.SMSRequest) error {
	if req.To == "" {
		return errors.New("destination phone number is required")
	}
	if req.From == "" {
		return errors.New("source phone number is required")
	}
	if req.Body == "" {
		return errors.New("message body is required")
	}
	if len(req.Body) > 1600 {
		return errors.New("message body exceeds maximum length")
	}
	return nil
}

func (m *MockSMSProvider) getPhoneBehavior(phoneNumber string) *MockBehavior {
	if behavior, exists := m.config.TestPhoneNumbers[phoneNumber]; exists {
		return &behavior
	}
	return nil
}

func (m *MockSMSProvider) deliveryProcessor() {
	ticker := time.NewTicker(m.config.DeliveryInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		if m.closed {
			m.mu.Unlock()
			return
		}

		// Process pending deliveries
		if len(m.deliveryQueue) > 0 {
			messageID := m.deliveryQueue[0]
			m.deliveryQueue = m.deliveryQueue[1:]

			if message, exists := m.messages[messageID]; exists {
				m.processDelivery(message)
			}
		}
		m.mu.Unlock()
	}
}

func (m *MockSMSProvider) processDelivery(message *MockMessage) error {
	// Skip if already in terminal state
	if message.Status.IsTerminal() {
		return nil
	}

	// Calculate delivery delay
	var delay time.Duration
	if message.BehaviorOverride != nil && message.BehaviorOverride.CustomDelay != nil {
		delay = *message.BehaviorOverride.CustomDelay
	} else {
		minDelay := time.Duration(m.config.DelayRange[0]) * time.Second
		maxDelay := time.Duration(m.config.DelayRange[1]) * time.Second
		delay = minDelay + time.Duration(rand.Int63n(int64(maxDelay-minDelay)))
	}

	// Check if enough time has passed
	if time.Since(message.CreatedAt) < delay {
		// Re-queue for later
		m.deliveryQueue = append(m.deliveryQueue, message.ID)
		return nil
	}

	now := time.Now()
	message.UpdatedAt = now
	message.DeliveryAttempts++

	// Simulate delivery success/failure
	if message.BehaviorOverride != nil && message.BehaviorOverride.AlwaysFail {
		message.Status = interfaces.StatusFailed
		message.FailedAt = &now
		errorCode := "DELIVERY_FAILED"
		errorMessage := "Test failure"
		if message.BehaviorOverride.CustomError != nil {
			errorCode = message.BehaviorOverride.CustomError.Code
			errorMessage = message.BehaviorOverride.CustomError.Message
		}
		message.ErrorCode = &errorCode
		message.ErrorMessage = &errorMessage
		m.stats.MessagesFailed++
	} else {
		// Progress through status states
		switch message.Status {
		case interfaces.StatusQueued:
			message.Status = interfaces.StatusSending
			// Re-queue for next status
			m.deliveryQueue = append(m.deliveryQueue, message.ID)
		case interfaces.StatusSending:
			message.Status = interfaces.StatusSent
			// Re-queue for delivery
			m.deliveryQueue = append(m.deliveryQueue, message.ID)
		case interfaces.StatusSent:
			message.Status = interfaces.StatusDelivered
			message.DeliveredAt = &now
			m.stats.MessagesDelivered++
		}
	}

	return nil
}