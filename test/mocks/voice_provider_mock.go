// Package mocks provides mock implementations for voice provider testing.
// This mock enables comprehensive testing of voice call scenarios without external dependencies.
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

// MockVoiceProvider provides a mock implementation of the VoiceProvider interface for testing.
// It simulates various voice call behaviors including failures, call states, and recordings.
type MockVoiceProvider struct {
	mu sync.RWMutex

	// Configuration options
	config MockVoiceConfig

	// Internal state
	calls         map[string]*MockCall
	callsByPhone  map[string][]string
	webhookURL    string
	webhookEvents []interfaces.CallEventType
	closed        bool

	// Statistics
	stats MockVoiceStats

	// Event simulation
	eventQueue []MockCallEvent
}

// MockVoiceConfig contains configuration options for the mock voice provider.
type MockVoiceConfig struct {
	// ProviderName for identification
	ProviderName string

	// FailureRate determines the probability of call failures (0.0 to 1.0)
	FailureRate float64

	// CallDurationRange specifies min and max call duration in seconds
	CallDurationRange [2]int

	// SupportedRegions list of supported country codes
	SupportedRegions []string

	// VoiceModels available for testing
	VoiceModels []interfaces.VoiceModelInfo

	// RateLimits for different operations
	RateLimits map[string]int

	// TestPhoneNumbers that should trigger specific behaviors
	TestPhoneNumbers map[string]MockCallBehavior

	// AutoProgress enables automatic call state progression
	AutoProgress bool

	// ProgressInterval for automatic state updates
	ProgressInterval time.Duration

	// RecordingEnabled enables recording simulation
	RecordingEnabled bool

	// TranscriptionEnabled enables transcription simulation
	TranscriptionEnabled bool
}

// MockCallBehavior defines specific behaviors for test phone numbers.
type MockCallBehavior struct {
	// AlwaysFail forces failures for this number
	AlwaysFail bool

	// AlwaysBusy simulates busy numbers
	AlwaysBusy bool

	// NoAnswer simulates no-answer scenarios
	NoAnswer bool

	// CustomDuration overrides default call duration
	CustomDuration *time.Duration

	// CustomStates overrides default state progression
	CustomStates []interfaces.CallStatus

	// CustomError provides specific error details
	CustomError *MockCallError

	// RequireAuth simulates authentication requirements
	RequireAuth bool
}

// MockCall represents a call in the mock provider.
type MockCall struct {
	ID               string
	Request          interfaces.VoiceCallRequest
	Response         *interfaces.VoiceCallResponse
	Info             *interfaces.VoiceCallInfo
	Status           interfaces.CallStatus
	CreatedAt        time.Time
	StartedAt        *time.Time
	EndedAt          *time.Time
	Duration         *int
	Recording        *interfaces.CallRecording
	Transcript       *interfaces.CallTranscript
	Events           []interfaces.CallEvent
	Cost             *interfaces.CallCost
	ProviderData     map[string]interface{}
	BehaviorOverride *MockCallBehavior
}

// MockCallError represents error details for mock call failures.
type MockCallError struct {
	Code    string
	Message string
	Details map[string]interface{}
}

// MockVoiceStats tracks statistics for the mock voice provider.
type MockVoiceStats struct {
	CallsCreated   int
	CallsCompleted int
	CallsFailed    int
	TotalRequests  int
	FailedRequests int
	AverageDuration time.Duration
	TotalMinutes   float64
}

// MockCallEvent represents an event for simulation.
type MockCallEvent struct {
	CallID    string
	Event     interfaces.CallEvent
	Timestamp time.Time
}

// NewMockVoiceProvider creates a new mock voice provider with default configuration.
func NewMockVoiceProvider() *MockVoiceProvider {
	return NewMockVoiceProviderWithConfig(DefaultMockVoiceConfig())
}

// NewMockVoiceProviderWithConfig creates a mock voice provider with custom configuration.
func NewMockVoiceProviderWithConfig(config MockVoiceConfig) *MockVoiceProvider {
	provider := &MockVoiceProvider{
		config:        config,
		calls:         make(map[string]*MockCall),
		callsByPhone:  make(map[string][]string),
		stats:         MockVoiceStats{},
		eventQueue:    make([]MockCallEvent, 0),
	}

	// Start automatic call progression if enabled
	if config.AutoProgress {
		go provider.callProgressProcessor()
	}

	return provider
}

// DefaultMockVoiceConfig returns a default configuration for testing.
func DefaultMockVoiceConfig() MockVoiceConfig {
	return MockVoiceConfig{
		ProviderName:      "MockVoice",
		FailureRate:       0.03, // 3% failure rate
		CallDurationRange: [2]int{30, 300}, // 30 seconds to 5 minutes
		SupportedRegions:  []string{"US", "CA", "GB", "AU"},
		VoiceModels: []interfaces.VoiceModelInfo{
			{
				ID:          "mock-voice-1",
				Name:        "Mock Sarah",
				Language:    "en-US",
				Gender:      "female",
				Age:         "adult",
				Description: "Professional female voice for testing",
			},
			{
				ID:          "mock-voice-2",
				Name:        "Mock John",
				Language:    "en-US",
				Gender:      "male",
				Age:         "adult",
				Description: "Professional male voice for testing",
			},
		},
		RateLimits: map[string]int{
			"create_call": 50,
			"get_call":    200,
			"list_calls":  100,
		},
		TestPhoneNumbers: map[string]MockCallBehavior{
			"+15551234567": {AlwaysFail: false},
			"+15551234568": {AlwaysFail: true, CustomError: &MockCallError{
				Code:    "INVALID_DESTINATION",
				Message: "Invalid destination number",
			}},
			"+15551234569": {AlwaysBusy: true},
			"+15551234570": {NoAnswer: true},
			"+15551234571": {CustomDuration: &[]time.Duration{120 * time.Second}[0]},
		},
		AutoProgress:         true,
		ProgressInterval:     5 * time.Second,
		RecordingEnabled:     true,
		TranscriptionEnabled: true,
	}
}

// CreateCall implements the VoiceProvider interface for creating calls.
func (m *MockVoiceProvider) CreateCall(ctx context.Context, req interfaces.VoiceCallRequest) (*interfaces.VoiceCallResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	m.stats.TotalRequests++

	// Validate request
	if err := m.validateCallRequest(req); err != nil {
		m.stats.FailedRequests++
		return nil, err
	}

	// Generate call ID
	callID := fmt.Sprintf("mock_call_%d_%d", time.Now().UnixNano(), rand.Intn(10000))

	// Check for test phone number behavior
	behavior := m.getPhoneBehavior(req.To)

	// Simulate immediate failure if configured
	if behavior != nil && behavior.AlwaysFail {
		m.stats.FailedRequests++
		if behavior.CustomError != nil {
			return nil, fmt.Errorf("%s: %s", behavior.CustomError.Code, behavior.CustomError.Message)
		}
		return nil, errors.New("simulated call creation failure")
	}

	// Simulate random failures
	if rand.Float64() < m.config.FailureRate {
		m.stats.FailedRequests++
		return nil, errors.New("simulated random failure")
	}

	// Create mock call
	now := time.Now()
	call := &MockCall{
		ID:      callID,
		Request: req,
		Status:  interfaces.CallStatusQueued,
		CreatedAt: now,
		Events:  []interfaces.CallEvent{},
		ProviderData: map[string]interface{}{
			"provider":    m.config.ProviderName,
			"mock":        true,
			"test_number": behavior != nil,
		},
		BehaviorOverride: behavior,
	}

	// Estimate cost
	estimatedCost := &interfaces.CallCost{
		Amount:   "0.015",
		Currency: "USD",
		Breakdown: []interfaces.CostComponent{
			{
				Type:     "setup",
				Amount:   "0.005",
				Units:    "per call",
				Quantity: &[]float64{1.0}[0],
			},
			{
				Type:     "duration",
				Amount:   "0.010",
				Units:    "per minute",
				Quantity: &[]float64{1.0}[0], // Estimated 1 minute
			},
		},
	}

	// Create response
	response := &interfaces.VoiceCallResponse{
		CallID:           callID,
		Status:           interfaces.CallStatusQueued,
		CreatedAt:        now,
		EstimatedCost:    estimatedCost,
		ProviderResponse: call.ProviderData,
	}

	call.Response = response

	// Create initial call info
	call.Info = &interfaces.VoiceCallInfo{
		CallID:    callID,
		Status:    interfaces.CallStatusQueued,
		To:        req.To,
		From:      req.From,
		Assistant: req.Assistant,
		Events:    call.Events,
		Metadata:  call.ProviderData,
	}

	// Store call
	m.calls[callID] = call
	m.callsByPhone[req.To] = append(m.callsByPhone[req.To], callID)

	// Queue initial event
	if m.config.AutoProgress {
		m.queueEvent(callID, interfaces.CallEvent{
			Type:        interfaces.CallEventStarted,
			Timestamp:   now.Add(time.Second),
			Description: "Call queued for processing",
		})
	}

	m.stats.CallsCreated++

	return response, nil
}

// GetCall implements the VoiceProvider interface for retrieving call information.
func (m *MockVoiceProvider) GetCall(ctx context.Context, callID string) (*interfaces.VoiceCallInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	call, exists := m.calls[callID]
	if !exists {
		return nil, fmt.Errorf("call not found: %s", callID)
	}

	// Return a copy of the call info
	info := *call.Info
	info.Events = make([]interfaces.CallEvent, len(call.Events))
	copy(info.Events, call.Events)

	return &info, nil
}

// ListCalls implements the VoiceProvider interface for listing calls.
func (m *MockVoiceProvider) ListCalls(ctx context.Context, filter interfaces.CallFilter) (*interfaces.CallList, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	// Collect all calls
	allCalls := make([]*interfaces.VoiceCallInfo, 0, len(m.calls))
	for _, call := range m.calls {
		// Apply filters
		if m.matchesFilter(call, filter) {
			info := *call.Info
			allCalls = append(allCalls, &info)
		}
	}

	// Apply pagination
	total := len(allCalls)
	offset := 0
	if filter.Offset != nil {
		offset = *filter.Offset
	}

	limit := 50 // Default limit
	if filter.Limit != nil {
		limit = *filter.Limit
	}

	end := offset + limit
	if end > total {
		end = total
	}

	var paginatedCalls []interfaces.VoiceCallInfo
	if offset < total {
		paginatedCalls = make([]interfaces.VoiceCallInfo, end-offset)
		for i, call := range allCalls[offset:end] {
			paginatedCalls[i] = *call
		}
	} else {
		paginatedCalls = []interfaces.VoiceCallInfo{}
	}

	hasMore := end < total
	var nextOffset *int
	if hasMore {
		nextOffset = &end
	}

	return &interfaces.CallList{
		Calls:      paginatedCalls,
		Total:      total,
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}, nil
}

// UpdateCall implements the VoiceProvider interface for updating calls.
func (m *MockVoiceProvider) UpdateCall(ctx context.Context, callID string, update interfaces.CallUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return errors.New("provider is closed")
	}

	call, exists := m.calls[callID]
	if !exists {
		return fmt.Errorf("call not found: %s", callID)
	}

	// Only allow updates on active calls
	if !call.Status.IsActive() {
		return errors.New("cannot update inactive call")
	}

	now := time.Now()

	// Process update action
	switch update.Action {
	case interfaces.CallActionHold:
		m.addCallEvent(call, interfaces.CallEvent{
			Type:        "call.hold",
			Timestamp:   now,
			Description: "Call placed on hold",
			Data:        update.Parameters,
		})
	case interfaces.CallActionUnhold:
		m.addCallEvent(call, interfaces.CallEvent{
			Type:        "call.unhold",
			Timestamp:   now,
			Description: "Call removed from hold",
			Data:        update.Parameters,
		})
	case interfaces.CallActionMute:
		m.addCallEvent(call, interfaces.CallEvent{
			Type:        "call.mute",
			Timestamp:   now,
			Description: "Call muted",
			Data:        update.Parameters,
		})
	case interfaces.CallActionUnmute:
		m.addCallEvent(call, interfaces.CallEvent{
			Type:        "call.unmute",
			Timestamp:   now,
			Description: "Call unmuted",
			Data:        update.Parameters,
		})
	case interfaces.CallActionRecord:
		if m.config.RecordingEnabled {
			m.addCallEvent(call, interfaces.CallEvent{
				Type:        interfaces.CallEventRecordingStart,
				Timestamp:   now,
				Description: "Recording started",
				Data:        update.Parameters,
			})
		}
	case interfaces.CallActionStopRecord:
		if m.config.RecordingEnabled {
			m.addCallEvent(call, interfaces.CallEvent{
				Type:        interfaces.CallEventRecordingEnd,
				Timestamp:   now,
				Description: "Recording stopped",
				Data:        update.Parameters,
			})
		}
	case interfaces.CallActionTransfer:
		m.addCallEvent(call, interfaces.CallEvent{
			Type:        interfaces.CallEventTransferStart,
			Timestamp:   now,
			Description: "Call transfer initiated",
			Data:        update.Parameters,
		})
	default:
		return fmt.Errorf("unsupported update action: %s", update.Action)
	}

	return nil
}

// EndCall implements the VoiceProvider interface for ending calls.
func (m *MockVoiceProvider) EndCall(ctx context.Context, callID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return errors.New("provider is closed")
	}

	call, exists := m.calls[callID]
	if !exists {
		return fmt.Errorf("call not found: %s", callID)
	}

	// Only allow ending active calls
	if call.Status.IsTerminal() {
		return errors.New("call is already ended")
	}

	return m.endCall(call, interfaces.CallStatusCompleted)
}

// GetCallRecording implements the VoiceProvider interface.
func (m *MockVoiceProvider) GetCallRecording(ctx context.Context, callID string) (*interfaces.CallRecording, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	call, exists := m.calls[callID]
	if !exists {
		return nil, fmt.Errorf("call not found: %s", callID)
	}

	if call.Recording == nil {
		return nil, fmt.Errorf("no recording available for call: %s", callID)
	}

	return call.Recording, nil
}

// GetCallTranscript implements the VoiceProvider interface.
func (m *MockVoiceProvider) GetCallTranscript(ctx context.Context, callID string) (*interfaces.CallTranscript, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.closed {
		return nil, errors.New("provider is closed")
	}

	call, exists := m.calls[callID]
	if !exists {
		return nil, fmt.Errorf("call not found: %s", callID)
	}

	if call.Transcript == nil {
		return nil, fmt.Errorf("no transcript available for call: %s", callID)
	}

	return call.Transcript, nil
}

// GetProviderInfo implements the VoiceProvider interface.
func (m *MockVoiceProvider) GetProviderInfo() interfaces.VoiceProviderInfo {
	return interfaces.VoiceProviderInfo{
		Name:             m.config.ProviderName,
		Version:          "1.0.0-mock",
		SupportedRegions: m.config.SupportedRegions,
		Capabilities:     []string{"outbound_calls", "recordings", "transcriptions", "webhooks", "call_control"},
		VoiceModels:      m.config.VoiceModels,
		RateLimits:       m.config.RateLimits,
	}
}

// RegisterWebhook implements the VoiceProvider interface.
func (m *MockVoiceProvider) RegisterWebhook(ctx context.Context, webhookURL string, events []interfaces.CallEventType) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return errors.New("provider is closed")
	}

	m.webhookURL = webhookURL
	m.webhookEvents = events

	return nil
}

// Close implements the VoiceProvider interface.
func (m *MockVoiceProvider) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.closed = true
	return nil
}

// Mock-specific methods for testing

// GetStats returns current statistics for the mock provider.
func (m *MockVoiceProvider) GetStats() MockVoiceStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

// GetCall returns a specific call for testing.
func (m *MockVoiceProvider) GetMockCall(callID string) (*MockCall, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	call, exists := m.calls[callID]
	return call, exists
}

// SimulateCallProgress manually triggers call state progression.
func (m *MockVoiceProvider) SimulateCallProgress(callID string, status interfaces.CallStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	call, exists := m.calls[callID]
	if !exists {
		return fmt.Errorf("call not found: %s", callID)
	}

	return m.updateCallStatus(call, status)
}

// SimulateCallFailure manually triggers call failure.
func (m *MockVoiceProvider) SimulateCallFailure(callID string, errorCode, errorMessage string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	call, exists := m.calls[callID]
	if !exists {
		return fmt.Errorf("call not found: %s", callID)
	}

	now := time.Now()
	m.addCallEvent(call, interfaces.CallEvent{
		Type:      interfaces.CallEventError,
		Timestamp: now,
		Description: fmt.Sprintf("Call failed: %s", errorMessage),
		Data: map[string]interface{}{
			"error_code":    errorCode,
			"error_message": errorMessage,
		},
	})

	return m.endCall(call, interfaces.CallStatusFailed)
}

// Reset clears all calls and resets statistics.
func (m *MockVoiceProvider) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calls = make(map[string]*MockCall)
	m.callsByPhone = make(map[string][]string)
	m.stats = MockVoiceStats{}
	m.eventQueue = make([]MockCallEvent, 0)
}

// Internal helper methods

func (m *MockVoiceProvider) validateCallRequest(req interfaces.VoiceCallRequest) error {
	if req.To == "" {
		return errors.New("destination phone number is required")
	}
	if req.From == "" {
		return errors.New("source phone number or assistant is required")
	}
	return nil
}

func (m *MockVoiceProvider) getPhoneBehavior(phoneNumber string) *MockCallBehavior {
	if behavior, exists := m.config.TestPhoneNumbers[phoneNumber]; exists {
		return &behavior
	}
	return nil
}

func (m *MockVoiceProvider) matchesFilter(call *MockCall, filter interfaces.CallFilter) bool {
	// Status filter
	if len(filter.Status) > 0 {
		found := false
		for _, status := range filter.Status {
			if call.Status == status {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Phone number filters
	if filter.From != nil && call.Request.From != *filter.From {
		return false
	}
	if filter.To != nil && call.Request.To != *filter.To {
		return false
	}

	// Date filters
	if filter.StartDate != nil && call.CreatedAt.Before(*filter.StartDate) {
		return false
	}
	if filter.EndDate != nil && call.CreatedAt.After(*filter.EndDate) {
		return false
	}

	return true
}

func (m *MockVoiceProvider) addCallEvent(call *MockCall, event interfaces.CallEvent) {
	call.Events = append(call.Events, event)
	call.Info.Events = call.Events
}

func (m *MockVoiceProvider) queueEvent(callID string, event interfaces.CallEvent) {
	m.eventQueue = append(m.eventQueue, MockCallEvent{
		CallID:    callID,
		Event:     event,
		Timestamp: event.Timestamp,
	})
}

func (m *MockVoiceProvider) updateCallStatus(call *MockCall, status interfaces.CallStatus) error {
	now := time.Now()
	call.Status = status
	call.Info.Status = status

	switch status {
	case interfaces.CallStatusRinging:
		m.addCallEvent(call, interfaces.CallEvent{
			Type:        interfaces.CallEventStarted,
			Timestamp:   now,
			Description: "Call initiated and ringing",
		})
	case interfaces.CallStatusInProgress:
		call.StartedAt = &now
		call.Info.StartedAt = &now
		m.addCallEvent(call, interfaces.CallEvent{
			Type:        interfaces.CallEventAnswered,
			Timestamp:   now,
			Description: "Call answered and in progress",
		})
	case interfaces.CallStatusCompleted, interfaces.CallStatusFailed, interfaces.CallStatusBusy, interfaces.CallStatusNoAnswer:
		return m.endCall(call, status)
	}

	return nil
}

func (m *MockVoiceProvider) endCall(call *MockCall, status interfaces.CallStatus) error {
	now := time.Now()
	call.Status = status
	call.EndedAt = &now
	call.Info.Status = status
	call.Info.EndedAt = &now

	// Calculate duration if call was in progress
	if call.StartedAt != nil {
		duration := int(now.Sub(*call.StartedAt).Seconds())
		call.Duration = &duration
		call.Info.Duration = &duration
		m.stats.TotalMinutes += float64(duration) / 60.0
	}

	// Add end event
	eventType := interfaces.CallEventEnded
	description := "Call completed successfully"
	
	switch status {
	case interfaces.CallStatusFailed:
		eventType = interfaces.CallEventError
		description = "Call failed"
	case interfaces.CallStatusBusy:
		description = "Call ended - busy"
	case interfaces.CallStatusNoAnswer:
		description = "Call ended - no answer"
	}

	m.addCallEvent(call, interfaces.CallEvent{
		Type:        eventType,
		Timestamp:   now,
		Description: description,
	})

	// Generate recording if enabled and call completed successfully
	if m.config.RecordingEnabled && status == interfaces.CallStatusCompleted && call.StartedAt != nil {
		call.Recording = &interfaces.CallRecording{
			CallID:      call.ID,
			RecordingID: fmt.Sprintf("rec_%s", call.ID),
			URL:         fmt.Sprintf("https://mock-recordings.example.com/%s.mp3", call.ID),
			Duration:    *call.Duration,
			Format:      "mp3",
			Size:        int64(*call.Duration * 1024), // Mock 1KB per second
			CreatedAt:   now,
		}
	}

	// Generate transcript if enabled
	if m.config.TranscriptionEnabled && status == interfaces.CallStatusCompleted && call.StartedAt != nil {
		call.Transcript = &interfaces.CallTranscript{
			CallID:       call.ID,
			TranscriptID: fmt.Sprintf("trans_%s", call.ID),
			Content:      m.generateMockTranscript(call),
			Language:     "en-US",
			Confidence:   &[]float64{0.95}[0],
			CreatedAt:    now,
			Messages:     m.generateMockTranscriptMessages(call),
		}
	}

	// Calculate cost
	if call.StartedAt != nil {
		minutes := float64(*call.Duration) / 60.0
		setupCost := 0.005
		durationCost := minutes * 0.010
		totalCost := setupCost + durationCost

		call.Cost = &interfaces.CallCost{
			Amount:   fmt.Sprintf("%.4f", totalCost),
			Currency: "USD",
			Breakdown: []interfaces.CostComponent{
				{
					Type:     "setup",
					Amount:   fmt.Sprintf("%.4f", setupCost),
					Units:    "per call",
					Quantity: &[]float64{1.0}[0],
				},
				{
					Type:     "duration",
					Amount:   fmt.Sprintf("%.4f", durationCost),
					Units:    "per minute",
					Quantity: &minutes,
				},
			},
		}
		call.Info.Cost = call.Cost
	}

	// Update statistics
	if status == interfaces.CallStatusCompleted {
		m.stats.CallsCompleted++
		if call.Duration != nil {
			if m.stats.CallsCompleted == 1 {
				m.stats.AverageDuration = time.Duration(*call.Duration) * time.Second
			} else {
				totalDuration := m.stats.AverageDuration * time.Duration(m.stats.CallsCompleted-1)
				totalDuration += time.Duration(*call.Duration) * time.Second
				m.stats.AverageDuration = totalDuration / time.Duration(m.stats.CallsCompleted)
			}
		}
	} else {
		m.stats.CallsFailed++
	}

	return nil
}

func (m *MockVoiceProvider) generateMockTranscript(call *MockCall) string {
	return fmt.Sprintf("User: Hello, this is a test call to %s.\nAssistant: Hello! I'm an AI assistant. How can I help you today?\nUser: Just testing the voice functionality.\nAssistant: Great! The test is working well. Is there anything specific you'd like to try?\nUser: No, that's all. Thank you!\nAssistant: You're welcome! Have a great day!", call.Request.To)
}

func (m *MockVoiceProvider) generateMockTranscriptMessages(call *MockCall) []interfaces.TranscriptMessage {
	duration := 0
	if call.Duration != nil {
		duration = *call.Duration
	}

	return []interfaces.TranscriptMessage{
		{
			Speaker:    "user",
			Content:    fmt.Sprintf("Hello, this is a test call to %s.", call.Request.To),
			StartTime:  2.0,
			EndTime:    5.0,
			Confidence: &[]float64{0.98}[0],
		},
		{
			Speaker:    "assistant",
			Content:    "Hello! I'm an AI assistant. How can I help you today?",
			StartTime:  6.0,
			EndTime:    10.0,
			Confidence: &[]float64{0.97}[0],
		},
		{
			Speaker:    "user",
			Content:    "Just testing the voice functionality.",
			StartTime:  11.0,
			EndTime:    14.0,
			Confidence: &[]float64{0.95}[0],
		},
		{
			Speaker:    "assistant",
			Content:    "Great! The test is working well. Is there anything specific you'd like to try?",
			StartTime:  15.0,
			EndTime:    20.0,
			Confidence: &[]float64{0.96}[0],
		},
		{
			Speaker:    "user",
			Content:    "No, that's all. Thank you!",
			StartTime:  21.0,
			EndTime:    23.0,
			Confidence: &[]float64{0.99}[0],
		},
		{
			Speaker:    "assistant",
			Content:    "You're welcome! Have a great day!",
			StartTime:  24.0,
			EndTime:    float64(duration),
			Confidence: &[]float64{0.97}[0],
		},
	}
}

func (m *MockVoiceProvider) callProgressProcessor() {
	ticker := time.NewTicker(m.config.ProgressInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		if m.closed {
			m.mu.Unlock()
			return
		}

		// Process queued events
		now := time.Now()
		for i := len(m.eventQueue) - 1; i >= 0; i-- {
			event := m.eventQueue[i]
			if now.After(event.Timestamp) {
				// Process event
				if call, exists := m.calls[event.CallID]; exists {
					m.processCallEvent(call, event.Event)
				}
				// Remove processed event
				m.eventQueue = append(m.eventQueue[:i], m.eventQueue[i+1:]...)
			}
		}

		// Progress calls through states
		for _, call := range m.calls {
			if !call.Status.IsTerminal() {
				m.progressCall(call)
			}
		}

		m.mu.Unlock()
	}
}

func (m *MockVoiceProvider) processCallEvent(call *MockCall, event interfaces.CallEvent) {
	m.addCallEvent(call, event)
}

func (m *MockVoiceProvider) progressCall(call *MockCall) {
	// Check behavior overrides
	if call.BehaviorOverride != nil {
		if call.BehaviorOverride.AlwaysBusy && call.Status == interfaces.CallStatusQueued {
			m.endCall(call, interfaces.CallStatusBusy)
			return
		}
		if call.BehaviorOverride.NoAnswer && call.Status == interfaces.CallStatusRinging {
			m.endCall(call, interfaces.CallStatusNoAnswer)
			return
		}
	}

	// Normal progression
	switch call.Status {
	case interfaces.CallStatusQueued:
		// Queue -> Ringing after 2 seconds
		if time.Since(call.CreatedAt) > 2*time.Second {
			m.updateCallStatus(call, interfaces.CallStatusRinging)
		}
	case interfaces.CallStatusRinging:
		// Ringing -> InProgress after 5 seconds
		if time.Since(call.CreatedAt) > 7*time.Second {
			m.updateCallStatus(call, interfaces.CallStatusInProgress)
		}
	case interfaces.CallStatusInProgress:
		// InProgress -> Completed after configured duration
		if call.StartedAt != nil {
			duration := time.Duration(m.config.CallDurationRange[0]) * time.Second
			if call.BehaviorOverride != nil && call.BehaviorOverride.CustomDuration != nil {
				duration = *call.BehaviorOverride.CustomDuration
			} else {
				// Random duration within range
				minDur := m.config.CallDurationRange[0]
				maxDur := m.config.CallDurationRange[1]
				duration = time.Duration(minDur+rand.Intn(maxDur-minDur)) * time.Second
			}

			if time.Since(*call.StartedAt) > duration {
				m.endCall(call, interfaces.CallStatusCompleted)
			}
		}
	}
}