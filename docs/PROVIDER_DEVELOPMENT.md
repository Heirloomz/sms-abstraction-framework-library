# Provider Development Guide

Complete guide to developing custom SMS and Voice providers for the SMS Abstraction Framework. This guide covers everything from basic provider implementation to advanced features like rate limiting, error handling, and testing.

## Table of Contents

- [Overview](#overview)
- [SMS Provider Development](#sms-provider-development)
- [Voice Provider Development](#voice-provider-development)
- [Provider Registration](#provider-registration)
- [Configuration Management](#configuration-management)
- [Error Handling](#error-handling)
- [Rate Limiting](#rate-limiting)
- [Testing](#testing)
- [Best Practices](#best-practices)
- [Examples](#examples)

## Overview

The SMS Abstraction Framework uses a plugin-based architecture that allows you to create custom providers for any SMS or Voice service. Providers implement standardized interfaces while handling service-specific details internally.

### Why Create Custom Providers?

- **New Service Integration**: Add support for SMS/Voice services not yet supported
- **Custom Business Logic**: Implement organization-specific requirements
- **Cost Optimization**: Route messages through different providers based on cost
- **Regional Compliance**: Handle region-specific messaging requirements
- **Performance Optimization**: Implement provider-specific optimizations

### Provider Types

The framework supports two main provider types:

1. **SMS Providers**: Handle text messaging (SMS/MMS)
2. **Voice Providers**: Handle voice calls with AI assistants

## SMS Provider Development

### Basic SMS Provider Structure

All SMS providers must implement the `SMSProvider` interface:

```go
package interfaces

type SMSProvider interface {
    Send(ctx context.Context, req SMSRequest) (*SMSResponse, error)
    GetStatus(ctx context.Context, messageID string) (*SMSStatus, error)
    ValidateNumber(ctx context.Context, phoneNumber string) (*NumberValidation, error)
    GetProviderInfo() ProviderInfo
    Close() error
}
```

### Step 1: Basic Provider Implementation

Create a new provider by implementing the interface:

```go
package myprovider

import (
    "context"
    "fmt"
    "time"
    
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

// MyProvider implements the SMSProvider interface
type MyProvider struct {
    config    MyProviderConfig
    client    *MyProviderClient
    logger    Logger
    closed    bool
    mutex     sync.RWMutex
}

// MyProviderConfig holds configuration for your provider
type MyProviderConfig struct {
    APIKey        string        `json:"api_key"`
    BaseURL       string        `json:"base_url"`
    FromNumber    string        `json:"from_number"`
    RateLimitRPS  int          `json:"rate_limit_rps"`
    Timeout       time.Duration `json:"timeout"`
    EnableLogging bool         `json:"enable_logging"`
}

// MyProviderClient wraps HTTP client or SDK
type MyProviderClient struct {
    httpClient *http.Client
    baseURL    string
    apiKey     string
}

// NewMyProvider creates a new instance of your provider
func NewMyProvider(config MyProviderConfig) (*MyProvider, error) {
    // Validate configuration
    if config.APIKey == "" {
        return nil, fmt.Errorf("api_key is required")
    }
    if config.BaseURL == "" {
        config.BaseURL = "https://api.myprovider.com"
    }
    if config.Timeout == 0 {
        config.Timeout = 30 * time.Second
    }

    // Create HTTP client
    client := &MyProviderClient{
        httpClient: &http.Client{
            Timeout: config.Timeout,
        },
        baseURL: config.BaseURL,
        apiKey:  config.APIKey,
    }

    return &MyProvider{
        config: config,
        client: client,
        logger: NewLogger(config.EnableLogging),
    }, nil
}
```

### Step 2: Implement Core Methods

#### Send Method

```go
func (p *MyProvider) Send(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    p.mutex.RLock()
    defer p.mutex.RUnlock()
    
    if p.closed {
        return nil, fmt.Errorf("provider is closed")
    }

    // Validate request
    if err := p.validateRequest(req); err != nil {
        return nil, fmt.Errorf("invalid request: %w", err)
    }

    p.logger.Printf("Sending SMS to %s via MyProvider", req.To)

    // Convert to provider-specific format
    providerReq := &MyProviderSMSRequest{
        To:      req.To,
        From:    req.From,
        Message: req.Body,
        Type:    string(req.MessageType),
    }

    // Add media URLs for MMS
    if len(req.MediaURLs) > 0 {
        providerReq.MediaURLs = req.MediaURLs
    }

    // Send via provider API
    providerResp, err := p.client.SendSMS(ctx, providerReq)
    if err != nil {
        p.logger.Printf("Failed to send SMS: %v", err)
        return nil, fmt.Errorf("provider API error: %w", err)
    }

    // Convert response to standard format
    resp := &interfaces.SMSResponse{
        MessageID: providerResp.ID,
        Status:    p.mapStatus(providerResp.Status),
        CreatedAt: time.Now(),
    }

    // Add cost information if available
    if providerResp.Cost != nil {
        resp.Cost = &interfaces.MessageCost{
            Amount:   providerResp.Cost.Amount,
            Currency: providerResp.Cost.Currency,
            Unit:     "message",
        }
    }

    // Store raw provider response for debugging
    resp.ProviderResponse = map[string]interface{}{
        "provider_id":     providerResp.ID,
        "provider_status": providerResp.Status,
        "timestamp":       providerResp.Timestamp,
    }

    p.logger.Printf("SMS sent successfully: %s", resp.MessageID)
    return resp, nil
}

// Helper method to validate requests
func (p *MyProvider) validateRequest(req interfaces.SMSRequest) error {
    if req.To == "" {
        return fmt.Errorf("destination phone number is required")
    }
    if req.Body == "" {
        return fmt.Errorf("message body is required")
    }
    if len(req.Body) > 1600 {
        return fmt.Errorf("message body too long: %d characters (max 1600)", len(req.Body))
    }
    return nil
}

// Helper method to map provider status to standard status
func (p *MyProvider) mapStatus(providerStatus string) interfaces.MessageStatus {
    switch providerStatus {
    case "pending":
        return interfaces.StatusQueued
    case "sending":
        return interfaces.StatusSending
    case "sent":
        return interfaces.StatusSent
    case "delivered":
        return interfaces.StatusDelivered
    case "failed":
        return interfaces.StatusFailed
    case "rejected":
        return interfaces.StatusRejected
    default:
        return interfaces.StatusQueued
    }
}
```

#### GetStatus Method

```go
func (p *MyProvider) GetStatus(ctx context.Context, messageID string) (*interfaces.SMSStatus, error) {
    p.mutex.RLock()
    defer p.mutex.RUnlock()
    
    if p.closed {
        return nil, fmt.Errorf("provider is closed")
    }

    if messageID == "" {
        return nil, fmt.Errorf("message ID is required")
    }

    p.logger.Printf("Getting status for message: %s", messageID)

    // Get status from provider API
    providerStatus, err := p.client.GetMessageStatus(ctx, messageID)
    if err != nil {
        return nil, fmt.Errorf("failed to get message status: %w", err)
    }

    // Convert to standard format
    status := &interfaces.SMSStatus{
        MessageID: messageID,
        Status:    p.mapStatus(providerStatus.Status),
        UpdatedAt: providerStatus.UpdatedAt,
    }

    // Add error information if available
    if providerStatus.ErrorCode != "" {
        status.ErrorCode = &providerStatus.ErrorCode
        status.ErrorMessage = &providerStatus.ErrorMessage
    }

    // Add delivery timestamp if available
    if providerStatus.DeliveredAt != nil {
        status.DeliveredAt = providerStatus.DeliveredAt
    }

    return status, nil
}
```

#### ValidateNumber Method

```go
func (p *MyProvider) ValidateNumber(ctx context.Context, phoneNumber string) (*interfaces.NumberValidation, error) {
    p.mutex.RLock()
    defer p.mutex.RUnlock()
    
    if p.closed {
        return nil, fmt.Errorf("provider is closed")
    }

    if phoneNumber == "" {
        return nil, fmt.Errorf("phone number is required")
    }

    p.logger.Printf("Validating phone number: %s", phoneNumber)

    // Basic E.164 format validation
    if !strings.HasPrefix(phoneNumber, "+") {
        return &interfaces.NumberValidation{
            PhoneNumber:      phoneNumber,
            IsValid:          false,
            ValidationErrors: []string{"phone number must be in E.164 format (start with +)"},
        }, nil
    }

    // Use provider API for validation if available
    providerValidation, err := p.client.ValidateNumber(ctx, phoneNumber)
    if err != nil {
        // Fall back to basic validation
        return &interfaces.NumberValidation{
            PhoneNumber: phoneNumber,
            IsValid:     len(phoneNumber) >= 10,
            IsMobile:    true, // Assume mobile if we can't determine
        }, nil
    }

    // Convert to standard format
    validation := &interfaces.NumberValidation{
        PhoneNumber: phoneNumber,
        IsValid:     providerValidation.Valid,
        IsMobile:    providerValidation.Type == "mobile",
    }

    // Add carrier information if available
    if providerValidation.Carrier != nil {
        validation.Carrier = &interfaces.CarrierInfo{
            Name: providerValidation.Carrier.Name,
            Type: providerValidation.Carrier.Type,
        }
    }

    // Add country information if available
    if providerValidation.Country != nil {
        validation.Country = &interfaces.CountryInfo{
            Code:        providerValidation.Country.Code,
            Name:        providerValidation.Country.Name,
            CountryCode: providerValidation.Country.CallingCode,
        }
    }

    return validation, nil
}
```

#### GetProviderInfo Method

```go
func (p *MyProvider) GetProviderInfo() interfaces.ProviderInfo {
    return interfaces.ProviderInfo{
        Name:    "MyProvider",
        Version: "1.0.0",
        SupportedRegions: []string{
            "US", "CA", "GB", "AU", // Add supported regions
        },
        Capabilities: []string{
            "SMS",
            "MMS",
            "DeliveryStatus",
            "NumberValidation",
        },
        RateLimits: map[string]int{
            "messages_per_second": p.config.RateLimitRPS,
            "messages_per_minute": p.config.RateLimitRPS * 60,
        },
        Configuration: map[string]string{
            "base_url":    p.config.BaseURL,
            "from_number": p.config.FromNumber,
        },
    }
}
```

#### Close Method

```go
func (p *MyProvider) Close() error {
    p.mutex.Lock()
    defer p.mutex.Unlock()
    
    if p.closed {
        return nil
    }

    p.logger.Printf("Closing MyProvider")
    
    // Close HTTP connections
    if p.client != nil && p.client.httpClient != nil {
        p.client.httpClient.CloseIdleConnections()
    }

    p.closed = true
    p.logger.Printf("MyProvider closed successfully")
    return nil
}
```

### Step 3: HTTP Client Implementation

```go
// HTTP client for your provider's API
type MyProviderClient struct {
    httpClient *http.Client
    baseURL    string
    apiKey     string
}

type MyProviderSMSRequest struct {
    To        string   `json:"to"`
    From      string   `json:"from"`
    Message   string   `json:"message"`
    Type      string   `json:"type,omitempty"`
    MediaURLs []string `json:"media_urls,omitempty"`
}

type MyProviderSMSResponse struct {
    ID        string                 `json:"id"`
    Status    string                 `json:"status"`
    Timestamp time.Time             `json:"timestamp"`
    Cost      *MyProviderCost       `json:"cost,omitempty"`
}

type MyProviderCost struct {
    Amount   string `json:"amount"`
    Currency string `json:"currency"`
}

func (c *MyProviderClient) SendSMS(ctx context.Context, req *MyProviderSMSRequest) (*MyProviderSMSResponse, error) {
    // Prepare request body
    jsonData, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }

    // Create HTTP request
    httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/sms/send", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }

    // Set headers
    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
    httpReq.Header.Set("User-Agent", "SMS-Framework/1.0")

    // Send request
    httpResp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, fmt.Errorf("HTTP request failed: %w", err)
    }
    defer httpResp.Body.Close()

    // Read response body
    body, err := io.ReadAll(httpResp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read response: %w", err)
    }

    // Check HTTP status
    if httpResp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("API error: status %d, body: %s", httpResp.StatusCode, string(body))
    }

    // Parse response
    var resp MyProviderSMSResponse
    if err := json.Unmarshal(body, &resp); err != nil {
        return nil, fmt.Errorf("failed to parse response: %w", err)
    }

    return &resp, nil
}

func (c *MyProviderClient) GetMessageStatus(ctx context.Context, messageID string) (*MyProviderStatusResponse, error) {
    // Similar implementation for status endpoint
    url := fmt.Sprintf("%s/sms/%s/status", c.baseURL, messageID)
    
    httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }

    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
    
    // ... rest of implementation
}
```

## Voice Provider Development

Voice providers implement the `VoiceProvider` interface for AI-powered voice calls:

```go
type VoiceProvider interface {
    CreateCall(ctx context.Context, req VoiceCallRequest) (*VoiceCallResponse, error)
    GetCall(ctx context.Context, callID string) (*VoiceCallInfo, error)
    ListCalls(ctx context.Context, filter CallFilter) (*CallList, error)
    UpdateCall(ctx context.Context, callID string, update CallUpdate) error
    EndCall(ctx context.Context, callID string) error
    GetCallRecording(ctx context.Context, callID string) (*CallRecording, error)
    GetCallTranscript(ctx context.Context, callID string) (*CallTranscript, error)
    GetProviderInfo() VoiceProviderInfo
    RegisterWebhook(ctx context.Context, webhookURL string, events []CallEventType) error
    Close() error
}
```

### Voice Provider Example

```go
type MyVoiceProvider struct {
    config MyVoiceConfig
    client *MyVoiceClient
    logger Logger
    closed bool
    mutex  sync.RWMutex
}

type MyVoiceConfig struct {
    APIKey      string        `json:"api_key"`
    BaseURL     string        `json:"base_url"`
    PhoneNumber string        `json:"phone_number"`
    WebhookURL  string        `json:"webhook_url"`
    Timeout     time.Duration `json:"timeout"`
}

func NewMyVoiceProvider(config MyVoiceConfig) (*MyVoiceProvider, error) {
    // Similar to SMS provider initialization
    return &MyVoiceProvider{
        config: config,
        client: NewMyVoiceClient(config),
        logger: NewLogger(true),
    }, nil
}

func (p *MyVoiceProvider) CreateCall(ctx context.Context, req interfaces.VoiceCallRequest) (*interfaces.VoiceCallResponse, error) {
    // Convert request to provider format
    providerReq := &MyVoiceCallRequest{
        To:   req.To,
        From: req.From,
    }

    // Configure AI assistant
    if req.Assistant != nil {
        providerReq.Assistant = &MyVoiceAssistant{
            Name:         req.Assistant.Name,
            Model:        req.Assistant.Model,
            SystemPrompt: req.Assistant.SystemPrompt,
            Temperature:  req.Assistant.Temperature,
        }

        // Configure voice settings
        if req.Assistant.Voice != nil {
            providerReq.Voice = &MyVoiceSettings{
                VoiceID:  req.Assistant.Voice.VoiceID,
                Speed:    req.Assistant.Voice.Speed,
                Language: req.Assistant.Voice.Language,
            }
        }
    }

    // Set call options
    if req.Record {
        providerReq.Record = true
    }
    if req.Transcribe {
        providerReq.Transcribe = true
    }
    if req.MaxDuration != nil {
        providerReq.MaxDuration = *req.MaxDuration
    }

    // Make API call
    providerResp, err := p.client.CreateCall(ctx, providerReq)
    if err != nil {
        return nil, fmt.Errorf("failed to create call: %w", err)
    }

    // Convert response
    resp := &interfaces.VoiceCallResponse{
        CallID:    providerResp.ID,
        Status:    p.mapCallStatus(providerResp.Status),
        CreatedAt: time.Now(),
    }

    return resp, nil
}

func (p *MyVoiceProvider) GetCall(ctx context.Context, callID string) (*interfaces.VoiceCallInfo, error) {
    providerCall, err := p.client.GetCall(ctx, callID)
    if err != nil {
        return nil, fmt.Errorf("failed to get call: %w", err)
    }

    callInfo := &interfaces.VoiceCallInfo{
        CallID:    callID,
        Status:    p.mapCallStatus(providerCall.Status),
        To:        providerCall.To,
        From:      providerCall.From,
        StartedAt: providerCall.StartedAt,
        EndedAt:   providerCall.EndedAt,
    }

    if providerCall.Duration > 0 {
        duration := int(providerCall.Duration)
        callInfo.Duration = &duration
    }

    return callInfo, nil
}

// Helper method to map provider call status
func (p *MyVoiceProvider) mapCallStatus(status string) interfaces.CallStatus {
    switch status {
    case "queued":
        return interfaces.CallStatusQueued
    case "ringing":
        return interfaces.CallStatusRinging
    case "in-progress":
        return interfaces.CallStatusInProgress
    case "completed":
        return interfaces.CallStatusCompleted
    case "failed":
        return interfaces.CallStatusFailed
    case "busy":
        return interfaces.CallStatusBusy
    case "no-answer":
        return interfaces.CallStatusNoAnswer
    default:
        return interfaces.CallStatusQueued
    }
}
```

## Provider Registration

### Factory Function

Create a factory function for your provider:

```go
// ProviderFactoryFunc creates provider instances
type ProviderFactoryFunc func(ctx context.Context, config map[string]interface{}) (interfaces.SMSProvider, error)

func NewMyProviderFactory() ProviderFactoryFunc {
    return func(ctx context.Context, config map[string]interface{}) (interfaces.SMSProvider, error) {
        // Extract configuration
        apiKey, _ := config["api_key"].(string)
        baseURL, _ := config["base_url"].(string)
        fromNumber, _ := config["from_number"].(string)
        
        // Convert rate limit
        var rateLimitRPS int
        if rate, ok := config["rate_limit_rps"]; ok {
            if r, ok := rate.(float64); ok {
                rateLimitRPS = int(r)
            }
        }
        
        // Create provider configuration
        providerConfig := MyProviderConfig{
            APIKey:       apiKey,
            BaseURL:      baseURL,
            FromNumber:   fromNumber,
            RateLimitRPS: rateLimitRPS,
            Timeout:      30 * time.Second,
            EnableLogging: true,
        }
        
        return NewMyProvider(providerConfig)
    }
}
```

### Registration with Framework

Register your provider with the framework:

```go
package main

import (
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
    "path/to/your/myprovider"
)

func init() {
    // Register provider type
    sms.RegisterProviderType("myprovider", myprovider.NewMyProviderFactory())
}

// Or register at runtime
func main() {
    factory := sms.NewProviderFactory()
    
    // Register custom provider
    err := factory.RegisterProviderFactory("myprovider", myprovider.NewMyProviderFactory())
    if err != nil {
        log.Fatal(err)
    }
    
    // Create provider instance
    provider, err := factory.CreateProvider("myprovider")
    if err != nil {
        log.Fatal(err)
    }
    
    // Use provider
    resp, err := provider.Send(ctx, request)
}
```

## Configuration Management

### Configuration Structure

Define a clear configuration structure:

```go
type MyProviderConfig struct {
    // Required fields
    APIKey        string `json:"api_key" yaml:"api_key" validate:"required"`
    BaseURL       string `json:"base_url" yaml:"base_url"`
    FromNumber    string `json:"from_number" yaml:"from_number" validate:"required"`
    
    // Optional fields with defaults
    RateLimitRPS  int           `json:"rate_limit_rps" yaml:"rate_limit_rps" default:"10"`
    Timeout       time.Duration `json:"timeout" yaml:"timeout" default:"30s"`
    EnableLogging bool          `json:"enable_logging" yaml:"enable_logging" default:"true"`
    
    // Advanced settings
    RetryConfig   *RetryConfig  `json:"retry" yaml:"retry"`
    WebhookConfig *WebhookConfig `json:"webhook" yaml:"webhook"`
}

type RetryConfig struct {
    MaxRetries int           `json:"max_retries" default:"3"`
    BackoffMin time.Duration `json:"backoff_min" default:"1s"`
    BackoffMax time.Duration `json:"backoff_max" default:"30s"`
}

type WebhookConfig struct {
    URL            string            `json:"url"`
    Secret         string            `json:"secret"`
    Events         []string          `json:"events"`
    Headers        map[string]string `json:"headers"`
    TimeoutSeconds int               `json:"timeout_seconds" default:"10"`
}
```

### Configuration Validation

```go
func (c *MyProviderConfig) Validate() error {
    if c.APIKey == "" {
        return fmt.Errorf("api_key is required")
    }
    if c.FromNumber == "" {
        return fmt.Errorf("from_number is required")
    }
    if c.BaseURL == "" {
        c.BaseURL = "https://api.myprovider.com" // Set default
    }
    if c.RateLimitRPS <= 0 {
        c.RateLimitRPS = 10 // Set default
    }
    if c.Timeout <= 0 {
        c.Timeout = 30 * time.Second // Set default
    }
    
    // Validate phone number format
    if !strings.HasPrefix(c.FromNumber, "+") {
        return fmt.Errorf("from_number must be in E.164 format")
    }
    
    return nil
}
```

### Environment Variable Support

```go
func NewMyProviderConfigFromEnv() (*MyProviderConfig, error) {
    config := &MyProviderConfig{
        APIKey:        os.Getenv("MYPROVIDER_API_KEY"),
        BaseURL:       os.Getenv("MYPROVIDER_BASE_URL"),
        FromNumber:    os.Getenv("MYPROVIDER_FROM_NUMBER"),
        EnableLogging: os.Getenv("MYPROVIDER_ENABLE_LOGGING") == "true",
    }
    
    // Parse rate limit
    if rateStr := os.Getenv("MYPROVIDER_RATE_LIMIT_RPS"); rateStr != "" {
        if rate, err := strconv.Atoi(rateStr); err == nil {
            config.RateLimitRPS = rate
        }
    }
    
    // Parse timeout
    if timeoutStr := os.Getenv("MYPROVIDER_TIMEOUT"); timeoutStr != "" {
        if timeout, err := time.ParseDuration(timeoutStr); err == nil {
            config.Timeout = timeout
        }
    }
    
    return config, config.Validate()
}
```

## Error Handling

### Provider-Specific Errors

Define meaningful error types:

```go
// Error types for your provider
var (
    ErrInvalidAPIKey      = errors.New("invalid API key")
    ErrInsufficientCredit = errors.New("insufficient account credit")
    ErrInvalidPhoneNumber = errors.New("invalid phone number format")
    ErrMessageTooLong     = errors.New("message exceeds maximum length")
    ErrRateLimitExceeded  = errors.New("rate limit exceeded")
    ErrServiceUnavailable = errors.New("provider service unavailable")
)

// Provider error with details
type MyProviderError struct {
    Code       string `json:"code"`
    Message    string `json:"message"`
    StatusCode int    `json:"status_code"`
    Retryable  bool   `json:"retryable"`
}

func (e *MyProviderError) Error() string {
    return fmt.Sprintf("MyProvider error [%s]: %s", e.Code, e.Message)
}

func (e *MyProviderError) IsRetryable() bool {
    return e.Retryable
}
```

### Error Mapping

Map provider-specific errors to standard errors:

```go
func (p *MyProvider) mapError(err error, statusCode int) error {
    if err == nil {
        return nil
    }
    
    // Parse provider error response
    var providerErr struct {
        Code    string `json:"error_code"`
        Message string `json:"error_message"`
    }
    
    if json.Unmarshal([]byte(err.Error()), &providerErr) == nil {
        switch providerErr.Code {
        case "INVALID_API_KEY":
            return ErrInvalidAPIKey
        case "INSUFFICIENT_CREDIT":
            return ErrInsufficientCredit
        case "INVALID_PHONE":
            return ErrInvalidPhoneNumber
        case "MESSAGE_TOO_LONG":
            return ErrMessageTooLong
        case "RATE_LIMIT":
            return ErrRateLimitExceeded
        case "SERVICE_UNAVAILABLE":
            return ErrServiceUnavailable
        default:
            return &MyProviderError{
                Code:       providerErr.Code,
                Message:    providerErr.Message,
                StatusCode: statusCode,
                Retryable:  statusCode >= 500 || statusCode == 429,
            }
        }
    }
    
    // Fallback to original error
    return err
}
```

### Retry Logic

Implement intelligent retry logic:

```go
type RetryConfig struct {
    MaxRetries    int
    BackoffMin    time.Duration
    BackoffMax    time.Duration
    BackoffFactor float64
}

func (p *MyProvider) sendWithRetry(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    var lastErr error
    
    for attempt := 0; attempt <= p.config.RetryConfig.MaxRetries; attempt++ {
        if attempt > 0 {
            // Calculate backoff delay
            delay := time.Duration(float64(p.config.RetryConfig.BackoffMin) * 
                math.Pow(p.config.RetryConfig.BackoffFactor, float64(attempt-1)))
            
            if delay > p.config.RetryConfig.BackoffMax {
                delay = p.config.RetryConfig.BackoffMax
            }
            
            p.logger.Printf("Retrying in %s (attempt %d)", delay, attempt+1)
            
            select {
            case <-ctx.Done():
                return nil, ctx.Err()
            case <-time.After(delay):
            }
        }
        
        resp, err := p.sendInternal(ctx, req)
        if err == nil {
            return resp, nil
        }
        
        lastErr = err
        
        // Check if error is retryable
        if providerErr, ok := err.(*MyProviderError); ok && !providerErr.IsRetryable() {
            break
        }
        
        p.logger.Printf("Attempt %d failed: %v", attempt+1, err)
    }
    
    return nil, fmt.Errorf("failed after %d retries: %w", p.config.RetryConfig.MaxRetries+1, lastErr)
}
```

## Rate Limiting

Implement rate limiting to respect provider limits:

```go
import "golang.org/x/time/rate"

type RateLimiter struct {
    limiter *rate.Limiter
    config  RateLimitConfig
}

type RateLimitConfig struct {
    RequestsPerSecond int
    BurstSize         int
}

func NewRateLimiter(config RateLimitConfig) *RateLimiter {
    return &RateLimiter{
        limiter: rate.NewLimiter(rate.Limit(config.RequestsPerSecond), config.BurstSize),
        config:  config,
    }
}

func (rl *RateLimiter) Wait(ctx context.Context) error {
    return rl.limiter.Wait(ctx)
}

func (rl *RateLimiter) Allow() bool {
    return rl.limiter.Allow()
}

// In your provider
func (p *MyProvider) Send(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    // Wait for rate limit
    if err := p.rateLimiter.Wait(ctx); err != nil {
        return nil, fmt.Errorf("rate limit wait failed: %w", err)
    }
    
    return p.sendInternal(ctx, req)
}
```

## Testing

### Unit Tests

Create comprehensive unit tests for your provider:

```go
package myprovider

import (
    "context"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
    
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestMyProvider_Send(t *testing.T) {
    // Create mock server
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        assert.Equal(t, "POST", r.Method)
        assert.Equal(t, "/sms/send", r.URL.Path)
        assert.Equal(t, "Bearer test-api-key", r.Header.Get("Authorization"))
        
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{
            "id": "msg123",
            "status": "sent",
            "timestamp": "2024-01-15T10:30:00Z"
        }`))
    }))
    defer server.Close()
    
    // Create provider with mock server
    config := MyProviderConfig{
        APIKey:     "test-api-key",
        BaseURL:    server.URL,
        FromNumber: "+1234567890",
        Timeout:    5 * time.Second,
    }
    
    provider, err := NewMyProvider(config)
    require.NoError(t, err)
    defer provider.Close()
    
    // Test send
    req := interfaces.SMSRequest{
        To:   "+19876543210",
        From: "+1234567890",
        Body: "Test message",
    }
    
    resp, err := provider.Send(context.Background(), req)
    require.NoError(t, err)
    
    assert.Equal(t, "msg123", resp.MessageID)
    assert.Equal(t, interfaces.StatusSent, resp.Status)
}

func TestMyProvider_Send_Error(t *testing.T) {
    // Test error scenarios
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusBadRequest)
        w.Write([]byte(`{
            "error_code": "INVALID_PHONE",
            "error_message": "Invalid phone number format"
        }`))
    }))
    defer server.Close()
    
    config := MyProviderConfig{
        APIKey:  "test-api-key",
        BaseURL: server.URL,
    }
    
    provider, err := NewMyProvider(config)
    require.NoError(t, err)
    defer provider.Close()
    
    req := interfaces.SMSRequest{
        To:   "invalid-phone",
        From: "+1234567890",
        Body: "Test message",
    }
    
    _, err = provider.Send(context.Background(), req)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "Invalid phone number format")
}

func TestMyProvider_GetStatus(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        assert.Equal(t, "GET", r.Method)
        assert.Equal(t, "/sms/msg123/status", r.URL.Path)
        
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{
            "id": "msg123",
            "status": "delivered",
            "updated_at": "2024-01-15T10:30:05Z",
            "delivered_at": "2024-01-15T10:30:05Z"
        }`))
    }))
    defer server.Close()
    
    config := MyProviderConfig{
        APIKey:  "test-api-key",
        BaseURL: server.URL,
    }
    
    provider, err := NewMyProvider(config)
    require.NoError(t, err)
    defer provider.Close()
    
    status, err := provider.GetStatus(context.Background(), "msg123")
    require.NoError(t, err)
    
    assert.Equal(t, "msg123", status.MessageID)
    assert.Equal(t, interfaces.StatusDelivered, status.Status)
    assert.NotNil(t, status.DeliveredAt)
}
```

### Integration Tests

Create integration tests with real provider APIs:

```go
// +build integration

func TestMyProvider_Integration(t *testing.T) {
    // Skip if API key not provided
    apiKey := os.Getenv("MYPROVIDER_API_KEY")
    if apiKey == "" {
        t.Skip("MYPROVIDER_API_KEY not set, skipping integration test")
    }
    
    config := MyProviderConfig{
        APIKey:     apiKey,
        FromNumber: os.Getenv("MYPROVIDER_FROM_NUMBER"),
    }
    
    provider, err := NewMyProvider(config)
    require.NoError(t, err)
    defer provider.Close()
    
    // Test with real API (use test numbers)
    req := interfaces.SMSRequest{
        To:   "+15005550006", // Twilio test number
        From: config.FromNumber,
        Body: "Integration test message",
    }
    
    resp, err := provider.Send(context.Background(), req)
    require.NoError(t, err)
    
    assert.NotEmpty(t, resp.MessageID)
    assert.True(t, resp.Status == interfaces.StatusSent || resp.Status == interfaces.StatusQueued)
}
```

### Mock Provider for Testing

Create a mock implementation for testing:

```go
type MockMyProvider struct {
    messages map[string]*interfaces.SMSStatus
    config   MockConfig
    mutex    sync.RWMutex
}

type MockConfig struct {
    FailureRate   float64
    DeliveryDelay time.Duration
}

func NewMockMyProvider(config MockConfig) *MockMyProvider {
    return &MockMyProvider{
        messages: make(map[string]*interfaces.SMSStatus),
        config:   config,
    }
}

func (m *MockMyProvider) Send(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
    // Simulate failure rate
    if rand.Float64() < m.config.FailureRate {
        return nil, fmt.Errorf("simulated provider failure")
    }
    
    messageID := fmt.Sprintf("mock_%d", time.Now().Unix())
    
    m.mutex.Lock()
    m.messages[messageID] = &interfaces.SMSStatus{
        MessageID: messageID,
        Status:    interfaces.StatusSent,
        UpdatedAt: time.Now(),
    }
    m.mutex.Unlock()
    
    // Simulate delivery after delay
    go func() {
        time.Sleep(m.config.DeliveryDelay)
        
        m.mutex.Lock()
        if status, exists := m.messages[messageID]; exists {
            status.Status = interfaces.StatusDelivered
            deliveredAt := time.Now()
            status.DeliveredAt = &deliveredAt
            status.UpdatedAt = deliveredAt
        }
        m.mutex.Unlock()
    }()
    
    return &interfaces.SMSResponse{
        MessageID: messageID,
        Status:    interfaces.StatusSent,
        CreatedAt: time.Now(),
    }, nil
}

func (m *MockMyProvider) GetStatus(ctx context.Context, messageID string) (*interfaces.SMSStatus, error) {
    m.mutex.RLock()
    defer m.mutex.RUnlock()
    
    status, exists := m.messages[messageID]
    if !exists {
        return nil, fmt.Errorf("message not found: %s", messageID)
    }
    
    return status, nil
}
```

## Best Practices

### 1. Configuration Management

- **Use environment variables** for sensitive data like API keys
- **Provide sensible defaults** for optional configuration
- **Validate configuration** on provider initialization
- **Support multiple configuration formats** (JSON, YAML, environment)

### 2. Error Handling

- **Map provider errors** to standard error types when possible
- **Include context** in error messages
- **Distinguish between retryable and non-retryable errors**
- **Log errors** with appropriate detail levels

### 3. Rate Limiting

- **Respect provider rate limits** to avoid throttling
- **Implement exponential backoff** for retries
- **Use token bucket algorithm** for smooth rate limiting
- **Make rate limits configurable**

### 4. Logging

- **Use structured logging** with consistent fields
- **Log all API interactions** (requests and responses)
- **Include correlation IDs** for request tracing
- **Respect user privacy** in logs (mask sensitive data)

### 5. Testing

- **Write comprehensive unit tests** with mocks
- **Create integration tests** for real API testing
- **Test error scenarios** and edge cases
- **Use test fixtures** for consistent test data

### 6. Documentation

- **Document all configuration options**
- **Provide usage examples**
- **Document error codes** and their meanings
- **Include troubleshooting guides**

### 7. Performance

- **Reuse HTTP connections** with connection pooling
- **Implement request batching** where supported
- **Cache validation results** to reduce API calls
- **Use context for timeout control**

### 8. Security

- **Validate all inputs** before processing
- **Use HTTPS** for all API communications
- **Implement webhook signature verification**
- **Store credentials securely**

## Examples

### Complete SMS Provider Example

See the complete example in the repository:
- `examples/custom_sms_provider/` - Full SMS provider implementation
- `examples/custom_voice_provider/` - Full Voice provider implementation
- `examples/provider_testing/` - Testing examples and utilities

### Provider Registration Example

```go
package main

import (
    "log"
    
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
    "your-org/custom-providers/myprovider"
)

func main() {
    // Create factory
    factory := sms.NewProviderFactory()
    
    // Register custom provider
    err := factory.RegisterProviderFactory("myprovider", myprovider.NewMyProviderFactory())
    if err != nil {
        log.Fatal(err)
    }
    
    // Configure provider
    config := map[string]interface{}{
        "api_key":        "your-api-key",
        "base_url":       "https://api.myprovider.com",
        "from_number":    "+1234567890",
        "rate_limit_rps": 10,
    }
    
    err = factory.RegisterProviderConfig("myprovider", config)
    if err != nil {
        log.Fatal(err)
    }
    
    // Create and use provider
    provider, err := factory.CreateProvider("myprovider")
    if err != nil {
        log.Fatal(err)
    }
    defer provider.Close()
    
    // Send SMS
    req := interfaces.SMSRequest{
        To:   "+19876543210",
        From: "+1234567890",
        Body: "Hello from custom provider!",
    }
    
    resp, err := provider.Send(context.Background(), req)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("SMS sent: %s", resp.MessageID)
}
```

This comprehensive guide provides everything you need to develop custom SMS and Voice providers for the SMS Abstraction Framework. Follow the patterns and best practices outlined here to create robust, production-ready providers.

---

Next: [Deployment Guide](DEPLOYMENT.md) - Learn how to deploy the SMS framework in production environments.