# API Reference

Complete API documentation for the SMS Abstraction Framework. This guide covers all interfaces, types, methods, and usage patterns for integrating the framework into your applications.

## Table of Contents

- [Overview](#overview)
- [Core Interfaces](#core-interfaces)
  - [SMS Provider Interface](#sms-provider-interface)
  - [Voice Provider Interface](#voice-provider-interface)
  - [Repository Interface](#repository-interface)
- [Data Types](#data-types)
- [Provider Factory](#provider-factory)
- [Templates](#templates)
- [Phone Validation](#phone-validation)
- [Delivery Tracking](#delivery-tracking)
- [Error Handling](#error-handling)
- [Configuration](#configuration)
- [Examples](#examples)

## Overview

The SMS Abstraction Framework is built around clean interfaces that allow you to:

- Send SMS/MMS messages through multiple providers
- Make voice calls with AI assistants
- Store and retrieve message history
- Validate phone numbers
- Track delivery status
- Manage message templates

All operations are context-aware and support timeout/cancellation patterns.

## Core Interfaces

### SMS Provider Interface

The `SMSProvider` interface defines the contract for SMS service providers.

```go
package interfaces

type SMSProvider interface {
    // Send sends an SMS message to the specified phone number
    Send(ctx context.Context, req SMSRequest) (*SMSResponse, error)
    
    // GetStatus retrieves the delivery status of a previously sent message
    GetStatus(ctx context.Context, messageID string) (*SMSStatus, error)
    
    // ValidateNumber validates if a phone number can receive SMS
    ValidateNumber(ctx context.Context, phoneNumber string) (*NumberValidation, error)
    
    // GetProviderInfo returns information about the SMS provider
    GetProviderInfo() ProviderInfo
    
    // Close releases any resources held by the provider
    Close() error
}
```

#### SMSRequest

Represents a request to send an SMS message.

```go
type SMSRequest struct {
    // To is the destination phone number in E.164 format (required)
    To string `json:"to" validate:"required,e164"`
    
    // From is the sender phone number or short code (required)
    From string `json:"from" validate:"required"`
    
    // Body is the message content (required, max 1600 chars)
    Body string `json:"body" validate:"required,max=1600"`
    
    // MediaURLs contains URLs to media files (MMS only)
    MediaURLs []string `json:"media_urls,omitempty"`
    
    // MessageType specifies SMS or MMS
    MessageType MessageType `json:"message_type,omitempty"`
    
    // Priority indicates message priority level
    Priority MessagePriority `json:"priority,omitempty"`
    
    // ScheduledTime for future delivery (optional)
    ScheduledTime *time.Time `json:"scheduled_time,omitempty"`
    
    // Metadata for provider-specific options
    Metadata map[string]interface{} `json:"metadata,omitempty"`
}
```

**Example:**

```go
req := interfaces.SMSRequest{
    To:      "+19876543210",
    From:    "+1234567890",
    Body:    "Hello from the SMS Framework!",
    Priority: interfaces.MessagePriorityNormal,
}

resp, err := provider.Send(ctx, req)
```

#### SMSResponse

Response from sending an SMS message.

```go
type SMSResponse struct {
    // MessageID for tracking the message
    MessageID string `json:"message_id"`
    
    // Status is the initial status
    Status MessageStatus `json:"status"`
    
    // Cost information if available
    Cost *MessageCost `json:"cost,omitempty"`
    
    // ProviderResponse contains raw provider response
    ProviderResponse map[string]interface{} `json:"provider_response,omitempty"`
    
    // CreatedAt timestamp
    CreatedAt time.Time `json:"created_at"`
}
```

#### SMSStatus

Current status of an SMS message.

```go
type SMSStatus struct {
    MessageID    string       `json:"message_id"`
    Status       MessageStatus `json:"status"`
    UpdatedAt    time.Time    `json:"updated_at"`
    ErrorCode    *string      `json:"error_code,omitempty"`
    ErrorMessage *string      `json:"error_message,omitempty"`
    DeliveredAt  *time.Time   `json:"delivered_at,omitempty"`
}
```

**Status Methods:**

```go
// Check if message is in final state
if status.Status.IsTerminal() {
    fmt.Println("Message processing complete")
}

// Check if delivery was successful
if status.Status.IsSuccess() {
    fmt.Println("Message delivered successfully")
}

// Check if there was an error
if status.Status.IsError() {
    fmt.Printf("Delivery failed: %s\n", *status.ErrorMessage)
}
```

#### Message Status Constants

```go
const (
    StatusQueued      MessageStatus = "queued"      // Message is queued
    StatusSending     MessageStatus = "sending"     // Message is being sent
    StatusSent        MessageStatus = "sent"        // Message sent to carrier
    StatusDelivered   MessageStatus = "delivered"   // Message delivered
    StatusFailed      MessageStatus = "failed"      // Message failed
    StatusUndelivered MessageStatus = "undelivered" // Failed to deliver
    StatusRejected    MessageStatus = "rejected"    // Rejected by carrier
    StatusCanceled    MessageStatus = "canceled"    // Message canceled
)
```

#### Message Types and Priorities

```go
type MessageType string
const (
    MessageTypeSMS MessageType = "sms"
    MessageTypeMMS MessageType = "mms"
)

type MessagePriority string
const (
    MessagePriorityLow    MessagePriority = "low"
    MessagePriorityNormal MessagePriority = "normal"
    MessagePriorityHigh   MessagePriority = "high"
    MessagePriorityUrgent MessagePriority = "urgent"
)
```

### Voice Provider Interface

The `VoiceProvider` interface enables voice call functionality with AI assistants.

```go
type VoiceProvider interface {
    // CreateCall initiates a new voice call
    CreateCall(ctx context.Context, req VoiceCallRequest) (*VoiceCallResponse, error)
    
    // GetCall retrieves information about an existing call
    GetCall(ctx context.Context, callID string) (*VoiceCallInfo, error)
    
    // ListCalls retrieves calls based on filter criteria
    ListCalls(ctx context.Context, filter CallFilter) (*CallList, error)
    
    // UpdateCall modifies an existing call
    UpdateCall(ctx context.Context, callID string, update CallUpdate) error
    
    // EndCall terminates an active call
    EndCall(ctx context.Context, callID string) error
    
    // GetCallRecording retrieves recording information
    GetCallRecording(ctx context.Context, callID string) (*CallRecording, error)
    
    // GetCallTranscript retrieves the call transcript
    GetCallTranscript(ctx context.Context, callID string) (*CallTranscript, error)
    
    // GetProviderInfo returns provider information
    GetProviderInfo() VoiceProviderInfo
    
    // RegisterWebhook registers webhook for call events
    RegisterWebhook(ctx context.Context, webhookURL string, events []CallEventType) error
    
    // Close releases resources
    Close() error
}
```

#### VoiceCallRequest

Request to create a voice call with AI assistant.

```go
type VoiceCallRequest struct {
    // To is the destination phone number (required)
    To string `json:"to" validate:"required,e164"`
    
    // From is the caller phone number or voice agent ID (required)
    From string `json:"from" validate:"required"`
    
    // Assistant contains AI assistant configuration
    Assistant *VoiceAssistant `json:"assistant,omitempty"`
    
    // CallType specifies the type of call
    CallType CallType `json:"call_type"`
    
    // MaxDuration sets maximum call duration in seconds
    MaxDuration *int `json:"max_duration,omitempty"`
    
    // Record indicates whether to record the call
    Record bool `json:"record,omitempty"`
    
    // Transcribe indicates whether to transcribe the call
    Transcribe bool `json:"transcribe,omitempty"`
    
    // ScheduledTime for future calls
    ScheduledTime *time.Time `json:"scheduled_time,omitempty"`
    
    // Metadata for provider-specific options
    Metadata map[string]interface{} `json:"metadata,omitempty"`
}
```

#### VoiceAssistant

AI assistant configuration for voice calls.

```go
type VoiceAssistant struct {
    ID           string                 `json:"id,omitempty"`
    Name         string                 `json:"name"`
    Voice        *VoiceConfig          `json:"voice,omitempty"`
    Model        string                 `json:"model,omitempty"`
    SystemPrompt string                 `json:"system_prompt,omitempty"`
    Temperature  *float64              `json:"temperature,omitempty"`
    MaxTokens    *int                  `json:"max_tokens,omitempty"`
    Tools        []AssistantTool       `json:"tools,omitempty"`
    KnowledgeBase *string              `json:"knowledge_base,omitempty"`
}
```

**Example:**

```go
assistant := &interfaces.VoiceAssistant{
    Name: "Customer Service Bot",
    Voice: &interfaces.VoiceConfig{
        Provider: "elevenlabs",
        VoiceID:  "emma",
        Speed:    float64Ptr(1.0),
        Language: "en-US",
    },
    Model: "gpt-4",
    SystemPrompt: "You are a helpful customer service representative.",
    Temperature: float64Ptr(0.7),
}

callReq := interfaces.VoiceCallRequest{
    To:        "+19876543210",
    From:      "+1234567890",
    Assistant: assistant,
    Record:    true,
    Transcribe: true,
}

resp, err := voiceProvider.CreateCall(ctx, callReq)
```

### Repository Interface

The `Repository` interface defines data persistence operations.

```go
type Repository interface {
    // Message operations
    SaveMessage(ctx context.Context, message *Message) error
    GetMessage(ctx context.Context, messageID string) (*Message, error)
    ListMessages(ctx context.Context, filter MessageFilter) ([]*Message, error)
    UpdateMessageStatus(ctx context.Context, messageID string, status MessageStatus) error
    
    // Template operations
    SaveTemplate(ctx context.Context, template *Template) error
    GetTemplate(ctx context.Context, templateID string) (*Template, error)
    ListTemplates(ctx context.Context, filter TemplateFilter) ([]*Template, error)
    DeleteTemplate(ctx context.Context, templateID string) error
    
    // Phone validation cache
    SavePhoneValidation(ctx context.Context, validation *PhoneValidation) error
    GetPhoneValidation(ctx context.Context, phoneNumber string) (*PhoneValidation, error)
    
    // Call operations
    SaveCall(ctx context.Context, call *Call) error
    GetCall(ctx context.Context, callID string) (*Call, error)
    ListCalls(ctx context.Context, filter CallFilter) ([]*Call, error)
    
    // Health check
    Health(ctx context.Context) error
    
    // Cleanup
    Close() error
}
```

## Data Types

### Number Validation

Phone number validation with carrier information.

```go
type NumberValidation struct {
    PhoneNumber      string        `json:"phone_number"`
    IsValid          bool          `json:"is_valid"`
    IsMobile         bool          `json:"is_mobile"`
    Carrier          *CarrierInfo  `json:"carrier,omitempty"`
    Country          *CountryInfo  `json:"country,omitempty"`
    ValidationErrors []string      `json:"validation_errors,omitempty"`
}

type CarrierInfo struct {
    Name              string `json:"name"`
    Type              string `json:"type"` // mobile, landline, voip
    MobileCountryCode string `json:"mobile_country_code,omitempty"`
    MobileNetworkCode string `json:"mobile_network_code,omitempty"`
}

type CountryInfo struct {
    Code        string `json:"code"`         // ISO 3166-1 alpha-2
    Name        string `json:"name"`         // Country name
    CountryCode string `json:"country_code"` // International dialing code
}
```

**Example:**

```go
validation, err := provider.ValidateNumber(ctx, "+19876543210")
if err != nil {
    return fmt.Errorf("validation failed: %w", err)
}

if validation.IsValid && validation.IsMobile {
    fmt.Printf("Valid mobile number in %s\n", validation.Country.Name)
    fmt.Printf("Carrier: %s (%s)\n", validation.Carrier.Name, validation.Carrier.Type)
} else {
    fmt.Printf("Invalid or non-mobile number: %v\n", validation.ValidationErrors)
}
```

### Message Cost

Cost information for SMS messages.

```go
type MessageCost struct {
    Amount   string `json:"amount"`   // Decimal string
    Currency string `json:"currency"` // ISO 4217 currency code
    Unit     string `json:"unit"`     // per message, per segment
}
```

### Provider Information

Information about SMS/Voice providers.

```go
type ProviderInfo struct {
    Name             string            `json:"name"`
    Version          string            `json:"version"`
    SupportedRegions []string          `json:"supported_regions"`
    Capabilities     []string          `json:"capabilities"`
    RateLimits       map[string]int    `json:"rate_limits"`
    Configuration    map[string]string `json:"configuration"`
}
```

## Provider Factory

The `ProviderFactory` creates and manages provider instances.

### Basic Usage

```go
import "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"

// Create factory from environment variables
factory, err := sms.NewProviderFactoryFromEnv()
if err != nil {
    return fmt.Errorf("failed to create factory: %w", err)
}

// Create default provider
provider, err := factory.CreateDefaultProvider()
if err != nil {
    return fmt.Errorf("failed to create provider: %w", err)
}
defer provider.Close()

// Use the provider
resp, err := provider.Send(ctx, request)
```

### Custom Configuration

```go
// Create factory with custom configuration
factory := sms.NewProviderFactory()

// Configure Twilio provider
twilioConfig := &sms.ProviderConfig{
    Type: sms.ProviderTypeTwilio,
    Twilio: &sms.TwilioConfig{
        AccountSID:   "ACxxxxxxxx",
        AuthToken:    "your_token",
        FromNumber:   "+1234567890",
        RateLimitRPS: 10,
    },
}

factory.RegisterProvider(sms.ProviderTypeTwilio, twilioConfig)

// Create specific provider
twilioProvider, err := factory.CreateProvider(sms.ProviderTypeTwilio)
```

### Multiple Providers

```go
// Create multiple providers for redundancy
twilioProvider, err := factory.CreateProvider(sms.ProviderTypeTwilio)
if err != nil {
    return err
}

mockProvider, err := factory.CreateProvider(sms.ProviderTypeMock)
if err != nil {
    return err
}

// Try primary provider first, fallback to secondary
func sendWithFallback(req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    resp, err := twilioProvider.Send(ctx, req)
    if err != nil {
        log.Printf("Primary provider failed: %v, trying fallback", err)
        return mockProvider.Send(ctx, req)
    }
    return resp, nil
}
```

## Templates

SMS templates with variable substitution.

### Template Structure

```go
type Template struct {
    ID          string                 `json:"id"`
    Name        string                 `json:"name"`
    Body        string                 `json:"body"`
    Variables   []string              `json:"variables"`
    Category    string                `json:"category"`
    IsActive    bool                  `json:"is_active"`
    CreatedAt   time.Time             `json:"created_at"`
    UpdatedAt   time.Time             `json:"updated_at"`
    Metadata    map[string]interface{} `json:"metadata"`
}
```

### Template Engine Usage

```go
import "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"

// Create template engine
engine := sms.NewTemplateEngine()

// Define template
template := &sms.Template{
    ID:   "welcome",
    Name: "Welcome Message",
    Body: "Welcome {{.Name}} to {{.Company}}! Your account is ready.",
}

// Register template
err := engine.RegisterTemplate(template)
if err != nil {
    return err
}

// Render template with data
data := map[string]interface{}{
    "Name":    "John Doe",
    "Company": "Acme Corp",
}

message, err := engine.RenderTemplate("welcome", data)
if err != nil {
    return err
}

// Send rendered message
req := interfaces.SMSRequest{
    To:   "+19876543210",
    From: "+1234567890",
    Body: message,
}

resp, err := provider.Send(ctx, req)
```

### Advanced Template Features

```go
// Template with conditional logic
template := &sms.Template{
    ID:   "reminder",
    Name: "Appointment Reminder",
    Body: `Hi {{.Name}}, 
{{if .IsUrgent}}URGENT: {{end}}Your appointment is {{.Date}} at {{.Time}}.
{{if .Location}}Location: {{.Location}}{{end}}
Reply STOP to opt out.`,
}

// Template with formatting functions
template := &sms.Template{
    ID:   "receipt",
    Name: "Purchase Receipt",
    Body: `Thank you {{.Name}}! 
Order: {{.OrderID}}
Total: {{.Amount | currency}}
Date: {{.Date | formatDate}}`,
}

// Register custom functions
engine.RegisterFunction("currency", func(amount float64) string {
    return fmt.Sprintf("$%.2f", amount)
})

engine.RegisterFunction("formatDate", func(date time.Time) string {
    return date.Format("Jan 2, 2006")
})
```

## Phone Validation

Phone number validation with detailed information.

### Basic Validation

```go
validation, err := provider.ValidateNumber(ctx, "+19876543210")
if err != nil {
    return fmt.Errorf("validation failed: %w", err)
}

if !validation.IsValid {
    fmt.Printf("Invalid number: %v\n", validation.ValidationErrors)
    return
}

fmt.Printf("Valid number: %s\n", validation.PhoneNumber)
fmt.Printf("Mobile: %t\n", validation.IsMobile)

if validation.Carrier != nil {
    fmt.Printf("Carrier: %s (%s)\n", validation.Carrier.Name, validation.Carrier.Type)
}

if validation.Country != nil {
    fmt.Printf("Country: %s (%s)\n", validation.Country.Name, validation.Country.Code)
}
```

### Bulk Validation

```go
numbers := []string{"+19876543210", "+15551234567", "+442071234567"}
results := make(map[string]*interfaces.NumberValidation)

for _, number := range numbers {
    validation, err := provider.ValidateNumber(ctx, number)
    if err != nil {
        log.Printf("Failed to validate %s: %v", number, err)
        continue
    }
    results[number] = validation
}

// Filter valid mobile numbers
validMobile := make([]string, 0)
for number, validation := range results {
    if validation.IsValid && validation.IsMobile {
        validMobile = append(validMobile, number)
    }
}
```

### Validation Caching

```go
import "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"

// Create validator with cache
validator := sms.NewPhoneValidator(&sms.ValidatorConfig{
    CacheTTL:     time.Hour,
    CacheSize:    1000,
    Provider:     provider,
})

// Validation results are cached automatically
validation1, err := validator.Validate(ctx, "+19876543210")
validation2, err := validator.Validate(ctx, "+19876543210") // Returns cached result
```

## Delivery Tracking

Track message delivery status and handle delivery events.

### Status Polling

```go
// Send message
resp, err := provider.Send(ctx, request)
if err != nil {
    return err
}

// Poll for delivery status
messageID := resp.MessageID
for {
    status, err := provider.GetStatus(ctx, messageID)
    if err != nil {
        return fmt.Errorf("failed to get status: %w", err)
    }
    
    fmt.Printf("Status: %s\n", status.Status)
    
    if status.Status.IsTerminal() {
        if status.Status.IsSuccess() {
            fmt.Printf("Message delivered at %s\n", status.DeliveredAt)
        } else {
            fmt.Printf("Delivery failed: %s\n", *status.ErrorMessage)
        }
        break
    }
    
    time.Sleep(5 * time.Second)
}
```

### Delivery Tracking Service

```go
import "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"

// Create delivery tracker
tracker := sms.NewDeliveryTracker(&sms.TrackerConfig{
    Provider:       provider,
    PollInterval:   time.Second * 5,
    MaxRetries:     10,
    RetryBackoff:   time.Second * 2,
})

// Track message delivery
deliveryChan := make(chan *interfaces.SMSStatus, 1)
errorChan := make(chan error, 1)

go func() {
    err := tracker.TrackDelivery(ctx, messageID, deliveryChan)
    if err != nil {
        errorChan <- err
    }
}()

// Wait for delivery or error
select {
case status := <-deliveryChan:
    if status.Status.IsSuccess() {
        fmt.Println("Message delivered successfully!")
    } else {
        fmt.Printf("Delivery failed: %s\n", *status.ErrorMessage)
    }
case err := <-errorChan:
    fmt.Printf("Tracking error: %v\n", err)
case <-time.After(5 * time.Minute):
    fmt.Println("Delivery tracking timeout")
}
```

### Batch Status Checking

```go
messageIDs := []string{"SM123", "SM456", "SM789"}
statuses := make(map[string]*interfaces.SMSStatus)

// Check all message statuses concurrently
var wg sync.WaitGroup
var mu sync.Mutex

for _, messageID := range messageIDs {
    wg.Add(1)
    go func(id string) {
        defer wg.Done()
        
        status, err := provider.GetStatus(ctx, id)
        if err != nil {
            log.Printf("Failed to get status for %s: %v", id, err)
            return
        }
        
        mu.Lock()
        statuses[id] = status
        mu.Unlock()
    }(messageID)
}

wg.Wait()

// Process results
for messageID, status := range statuses {
    fmt.Printf("%s: %s\n", messageID, status.Status)
}
```

## Error Handling

Comprehensive error handling patterns and error types.

### Error Types

```go
import "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"

// Provider-specific errors
var (
    ErrProviderNotConfigured = errors.New("provider not configured")
    ErrInvalidPhoneNumber   = errors.New("invalid phone number format")
    ErrMessageTooLong       = errors.New("message exceeds length limit")
    ErrRateLimitExceeded    = errors.New("rate limit exceeded")
    ErrInsufficientBalance  = errors.New("insufficient account balance")
    ErrProviderUnavailable  = errors.New("provider service unavailable")
)

// Validation errors
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error in field '%s': %s", e.Field, e.Message)
}

// Provider errors with details
type ProviderError struct {
    Provider    string
    Code        string
    Message     string
    Recoverable bool
}

func (e ProviderError) Error() string {
    return fmt.Sprintf("provider %s error [%s]: %s", e.Provider, e.Code, e.Message)
}
```

### Error Handling Patterns

```go
// Retry with exponential backoff
func sendWithRetry(provider interfaces.SMSProvider, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    const maxRetries = 3
    backoff := time.Second
    
    for i := 0; i < maxRetries; i++ {
        resp, err := provider.Send(ctx, req)
        if err == nil {
            return resp, nil
        }
        
        // Check if error is recoverable
        var providerErr *sms.ProviderError
        if errors.As(err, &providerErr) && !providerErr.Recoverable {
            return nil, fmt.Errorf("non-recoverable error: %w", err)
        }
        
        if i < maxRetries-1 {
            time.Sleep(backoff)
            backoff *= 2
        }
    }
    
    return nil, fmt.Errorf("failed after %d retries", maxRetries)
}

// Validate before sending
func validateAndSend(provider interfaces.SMSProvider, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    // Validate phone number
    validation, err := provider.ValidateNumber(ctx, req.To)
    if err != nil {
        return nil, fmt.Errorf("phone validation failed: %w", err)
    }
    
    if !validation.IsValid {
        return nil, fmt.Errorf("invalid phone number: %v", validation.ValidationErrors)
    }
    
    if !validation.IsMobile {
        return nil, fmt.Errorf("phone number is not mobile: %s", req.To)
    }
    
    // Validate message length
    if len(req.Body) > 1600 {
        return nil, fmt.Errorf("message too long: %d characters (max 1600)", len(req.Body))
    }
    
    // Send message
    return provider.Send(ctx, req)
}
```

### Graceful Degradation

```go
// Circuit breaker pattern
type CircuitBreaker struct {
    provider    interfaces.SMSProvider
    failureCount int
    lastFailure  time.Time
    timeout     time.Duration
    threshold   int
}

func (cb *CircuitBreaker) Send(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    // Check if circuit is open
    if cb.failureCount >= cb.threshold {
        if time.Since(cb.lastFailure) < cb.timeout {
            return nil, fmt.Errorf("circuit breaker is open")
        }
        // Reset circuit breaker
        cb.failureCount = 0
    }
    
    resp, err := cb.provider.Send(ctx, req)
    if err != nil {
        cb.failureCount++
        cb.lastFailure = time.Now()
        return nil, err
    }
    
    cb.failureCount = 0
    return resp, nil
}

// Fallback provider pattern
type FallbackProvider struct {
    primary   interfaces.SMSProvider
    fallback  interfaces.SMSProvider
}

func (fp *FallbackProvider) Send(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    resp, err := fp.primary.Send(ctx, req)
    if err != nil {
        log.Printf("Primary provider failed: %v, trying fallback", err)
        return fp.fallback.Send(ctx, req)
    }
    return resp, nil
}
```

## Configuration

Programmatic configuration of providers and features.

### Provider Configuration

```go
import "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"

// Twilio configuration
twilioConfig := &sms.TwilioConfig{
    AccountSID:        "ACxxxxxxxx",
    AuthToken:         "your_token",
    FromNumber:        "+1234567890",
    StatusCallbackURL: "https://api.example.com/webhooks/sms/status",
    RateLimitRPS:      10,
    MaxRetries:        3,
    Timeout:           30 * time.Second,
    EnableLogging:     true,
}

provider, err := sms.NewTwilioProvider(*twilioConfig)
if err != nil {
    return fmt.Errorf("failed to create Twilio provider: %w", err)
}

// Mock provider configuration for testing
mockConfig := &sms.MockConfig{
    FailureRate:   0.1,  // 10% failure rate
    DeliveryDelay: 2 * time.Second,
    SupportedNumbers: []string{"+1234567890", "+0987654321"},
}

mockProvider := sms.NewMockProvider(*mockConfig)
```

### Feature Configuration

```go
// Rate limiting configuration
rateLimiter := sms.NewRateLimiter(&sms.RateLimiterConfig{
    RequestsPerSecond: 10,
    BurstSize:        20,
    CleanupInterval:  time.Minute,
})

// Template engine configuration
templateEngine := sms.NewTemplateEngine(&sms.TemplateConfig{
    CacheSize:     1000,
    CacheTTL:      time.Hour,
    StrictMode:    true,
    AllowedFunctions: []string{"upper", "lower", "currency", "formatDate"},
})

// Phone validator configuration
validator := sms.NewPhoneValidator(&sms.ValidatorConfig{
    CacheTTL:      time.Hour,
    CacheSize:     1000,
    EnableCarrierLookup: true,
    EnableCountryLookup: true,
})
```

### Database Configuration

```go
import "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"

// PostgreSQL repository
repo, err := sms.NewPostgresRepository(&sms.PostgresConfig{
    ConnectionURL:    "postgres://user:pass@localhost/smsdb",
    MaxConnections:   25,
    ConnMaxLifetime: time.Hour,
    ConnMaxIdleTime: time.Minute * 15,
})
if err != nil {
    return fmt.Errorf("failed to create repository: %w", err)
}

// Save message to database
message := &interfaces.Message{
    ID:        resp.MessageID,
    To:        req.To,
    From:      req.From,
    Body:      req.Body,
    Status:    resp.Status,
    Provider:  "twilio",
    CreatedAt: time.Now(),
}

err = repo.SaveMessage(ctx, message)
if err != nil {
    return fmt.Errorf("failed to save message: %w", err)
}
```

## Examples

### Complete SMS Sending Example

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

func main() {
    ctx := context.Background()

    // Create provider factory from environment
    factory, err := sms.NewProviderFactoryFromEnv()
    if err != nil {
        log.Fatal(err)
    }

    // Create SMS provider
    provider, err := factory.CreateDefaultProvider()
    if err != nil {
        log.Fatal(err)
    }
    defer provider.Close()

    // Send SMS
    req := interfaces.SMSRequest{
        To:       "+19876543210",
        From:     "+1234567890",
        Body:     "Hello from the SMS Framework!",
        Priority: interfaces.MessagePriorityNormal,
    }

    resp, err := provider.Send(ctx, req)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("SMS sent successfully!\n")
    fmt.Printf("Message ID: %s\n", resp.MessageID)
    fmt.Printf("Status: %s\n", resp.Status)

    // Track delivery
    for {
        status, err := provider.GetStatus(ctx, resp.MessageID)
        if err != nil {
            log.Printf("Failed to get status: %v", err)
            break
        }

        fmt.Printf("Current status: %s\n", status.Status)

        if status.Status.IsTerminal() {
            if status.Status.IsSuccess() {
                fmt.Printf("Message delivered at %s!\n", status.DeliveredAt.Format(time.RFC3339))
            } else if status.Status.IsError() {
                fmt.Printf("Delivery failed: %s\n", *status.ErrorMessage)
            }
            break
        }

        time.Sleep(5 * time.Second)
    }
}
```

### Template-Based Messaging

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

func main() {
    ctx := context.Background()

    // Create provider and template engine
    factory, _ := sms.NewProviderFactoryFromEnv()
    provider, _ := factory.CreateDefaultProvider()
    defer provider.Close()

    engine := sms.NewTemplateEngine()

    // Register template
    template := &sms.Template{
        ID:   "appointment_reminder",
        Name: "Appointment Reminder",
        Body: "Hi {{.Name}}, this is a reminder about your appointment on {{.Date}} at {{.Time}}. Location: {{.Location}}. Reply STOP to opt out.",
    }

    err := engine.RegisterTemplate(template)
    if err != nil {
        log.Fatal(err)
    }

    // Customer data
    customers := []map[string]interface{}{
        {
            "Name":     "John Doe",
            "Phone":    "+19876543210",
            "Date":     "Monday, Jan 15",
            "Time":     "3:00 PM",
            "Location": "123 Main St, Suite 100",
        },
        {
            "Name":     "Jane Smith",
            "Phone":    "+15551234567",
            "Date":     "Tuesday, Jan 16",
            "Time":     "10:00 AM",
            "Location": "456 Oak Ave, Floor 2",
        },
    }

    // Send personalized messages
    for _, customer := range customers {
        // Render template
        message, err := engine.RenderTemplate("appointment_reminder", customer)
        if err != nil {
            log.Printf("Failed to render template for %s: %v", customer["Name"], err)
            continue
        }

        // Send SMS
        req := interfaces.SMSRequest{
            To:   customer["Phone"].(string),
            From: "+1234567890",
            Body: message,
        }

        resp, err := provider.Send(ctx, req)
        if err != nil {
            log.Printf("Failed to send SMS to %s: %v", customer["Name"], err)
            continue
        }

        fmt.Printf("Sent reminder to %s (ID: %s)\n", customer["Name"], resp.MessageID)
    }
}
```

### Voice Call with AI Assistant

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/voice"
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

func main() {
    ctx := context.Background()

    // Create voice provider (assuming VAPI configuration)
    provider, err := voice.NewVAPIProvider(&voice.VAPIConfig{
        APIKey:      "your_vapi_key",
        PhoneNumber: "+1234567890",
        WebhookURL:  "https://api.example.com/webhooks/vapi",
    })
    if err != nil {
        log.Fatal(err)
    }
    defer provider.Close()

    // Configure AI assistant
    assistant := &interfaces.VoiceAssistant{
        Name: "Customer Service Bot",
        Voice: &interfaces.VoiceConfig{
            Provider: "elevenlabs",
            VoiceID:  "emma",
            Speed:    float64Ptr(1.0),
            Language: "en-US",
        },
        Model: "gpt-4",
        SystemPrompt: `You are a helpful customer service representative. 
                      Be friendly, professional, and concise. 
                      Help customers with their questions and concerns.`,
        Temperature: float64Ptr(0.7),
        MaxTokens:   intPtr(150),
    }

    // Create call request
    callReq := interfaces.VoiceCallRequest{
        To:        "+19876543210",
        From:      "+1234567890",
        Assistant: assistant,
        Record:    true,
        Transcribe: true,
        MaxDuration: intPtr(300), // 5 minutes max
    }

    // Initiate call
    resp, err := provider.CreateCall(ctx, callReq)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Call initiated successfully!\n")
    fmt.Printf("Call ID: %s\n", resp.CallID)
    fmt.Printf("Status: %s\n", resp.Status)

    // Monitor call status
    callID := resp.CallID
    for {
        callInfo, err := provider.GetCall(ctx, callID)
        if err != nil {
            log.Printf("Failed to get call info: %v", err)
            break
        }

        fmt.Printf("Call status: %s\n", callInfo.Status)

        if callInfo.Status.IsTerminal() {
            if callInfo.Status == interfaces.CallStatusCompleted {
                fmt.Printf("Call completed successfully! Duration: %d seconds\n", *callInfo.Duration)
                
                // Get transcript if available
                if callInfo.TranscriptID != nil {
                    transcript, err := provider.GetCallTranscript(ctx, callID)
                    if err == nil {
                        fmt.Printf("Transcript:\n%s\n", transcript.Content)
                    }
                }
            } else {
                fmt.Printf("Call ended with status: %s\n", callInfo.Status)
            }
            break
        }

        time.Sleep(10 * time.Second)
    }
}

// Helper functions
func float64Ptr(f float64) *float64 { return &f }
func intPtr(i int) *int { return &i }
```

This comprehensive API reference provides detailed documentation for all interfaces, types, and usage patterns in the SMS Abstraction Framework. Use this as your complete guide for integrating the framework into your applications.

---

Next: [Architecture Guide](ARCHITECTURE.md) - Learn about the system design and architecture patterns.