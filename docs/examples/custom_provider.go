// Package examples demonstrates how to create a custom SMS provider
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

// ExampleProvider demonstrates a custom SMS provider implementation
type ExampleProvider struct {
	config ExampleConfig
	client *http.Client
	logger Logger
	closed bool
	mutex  sync.RWMutex
}

// ExampleConfig holds configuration for the example provider
type ExampleConfig struct {
	APIKey        string        `json:"api_key"`
	BaseURL       string        `json:"base_url"`
	FromNumber    string        `json:"from_number"`
	Timeout       time.Duration `json:"timeout"`
	EnableLogging bool          `json:"enable_logging"`
}

// Logger interface for logging
type Logger interface {
	Printf(format string, v ...interface{})
}

// SimpleLogger is a basic logger implementation
type SimpleLogger struct {
	enabled bool
}

func (l SimpleLogger) Printf(format string, v ...interface{}) {
	if l.enabled {
		log.Printf("[ExampleProvider] "+format, v...)
	}
}

// NewExampleProvider creates a new instance of the example provider
func NewExampleProvider(config ExampleConfig) (*ExampleProvider, error) {
	// Validate required configuration
	if config.APIKey == "" {
		return nil, fmt.Errorf("api_key is required")
	}
	if config.FromNumber == "" {
		return nil, fmt.Errorf("from_number is required")
	}

	// Set defaults
	if config.BaseURL == "" {
		config.BaseURL = "https://api.example-sms.com"
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: config.Timeout,
	}

	// Create logger
	logger := SimpleLogger{enabled: config.EnableLogging}

	return &ExampleProvider{
		config: config,
		client: client,
		logger: logger,
	}, nil
}

// Send implements the SMSProvider.Send method
func (p *ExampleProvider) Send(ctx context.Context, req interfaces.SMSRequest) (*interfaces.SMSResponse, error) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if p.closed {
		return nil, fmt.Errorf("provider is closed")
	}

	// Validate request
	if err := p.validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	p.logger.Printf("Sending SMS to %s", req.To)

	// Prepare API request
	apiReq := ExampleAPIRequest{
		To:      req.To,
		From:    req.From,
		Message: req.Body,
		Type:    string(req.MessageType),
	}

	// Add media URLs for MMS
	if len(req.MediaURLs) > 0 {
		apiReq.MediaURLs = req.MediaURLs
	}

	// Convert to JSON
	jsonData, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.config.BaseURL+"/sms/send", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	httpReq.Header.Set("User-Agent", "SMS-Framework-Example/1.0")

	// Send request
	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		p.logger.Printf("HTTP request failed: %v", err)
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
		return nil, p.handleAPIError(httpResp.StatusCode, body)
	}

	// Parse response
	var apiResp ExampleAPIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert to standard response format
	resp := &interfaces.SMSResponse{
		MessageID: apiResp.ID,
		Status:    p.mapStatus(apiResp.Status),
		CreatedAt: time.Now(),
	}

	// Add cost information if available
	if apiResp.Cost != nil {
		resp.Cost = &interfaces.MessageCost{
			Amount:   apiResp.Cost.Amount,
			Currency: apiResp.Cost.Currency,
			Unit:     "message",
		}
	}

	// Store raw provider response for debugging
	resp.ProviderResponse = map[string]interface{}{
		"provider_id":     apiResp.ID,
		"provider_status": apiResp.Status,
		"timestamp":       apiResp.Timestamp,
	}

	p.logger.Printf("SMS sent successfully: %s", resp.MessageID)
	return resp, nil
}

// GetStatus implements the SMSProvider.GetStatus method
func (p *ExampleProvider) GetStatus(ctx context.Context, messageID string) (*interfaces.SMSStatus, error) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if p.closed {
		return nil, fmt.Errorf("provider is closed")
	}

	if messageID == "" {
		return nil, fmt.Errorf("message ID is required")
	}

	p.logger.Printf("Getting status for message: %s", messageID)

	// Create HTTP request
	url := fmt.Sprintf("%s/sms/%s/status", p.config.BaseURL, messageID)
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Authorization", "Bearer "+p.config.APIKey)

	// Send request
	httpResp, err := p.client.Do(httpReq)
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
	if httpResp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("message not found: %s", messageID)
	}
	if httpResp.StatusCode != http.StatusOK {
		return nil, p.handleAPIError(httpResp.StatusCode, body)
	}

	// Parse response
	var apiStatus ExampleStatusResponse
	if err := json.Unmarshal(body, &apiStatus); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert to standard format
	status := &interfaces.SMSStatus{
		MessageID: messageID,
		Status:    p.mapStatus(apiStatus.Status),
		UpdatedAt: apiStatus.UpdatedAt,
	}

	// Add error information if available
	if apiStatus.ErrorCode != "" {
		status.ErrorCode = &apiStatus.ErrorCode
		status.ErrorMessage = &apiStatus.ErrorMessage
	}

	// Add delivery timestamp if available
	if apiStatus.DeliveredAt != nil {
		status.DeliveredAt = apiStatus.DeliveredAt
	}

	return status, nil
}

// ValidateNumber implements the SMSProvider.ValidateNumber method
func (p *ExampleProvider) ValidateNumber(ctx context.Context, phoneNumber string) (*interfaces.NumberValidation, error) {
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

	// Create HTTP request for provider validation
	url := fmt.Sprintf("%s/validate?number=%s", p.config.BaseURL, phoneNumber)
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		// Fall back to basic validation
		return p.basicValidation(phoneNumber), nil
	}

	// Set headers
	httpReq.Header.Set("Authorization", "Bearer "+p.config.APIKey)

	// Send request
	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		// Fall back to basic validation
		return p.basicValidation(phoneNumber), nil
	}
	defer httpResp.Body.Close()

	// Check if validation is not supported
	if httpResp.StatusCode == http.StatusNotImplemented {
		return p.basicValidation(phoneNumber), nil
	}

	// Read response body
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return p.basicValidation(phoneNumber), nil
	}

	// Parse response
	var apiValidation ExampleValidationResponse
	if err := json.Unmarshal(body, &apiValidation); err != nil {
		return p.basicValidation(phoneNumber), nil
	}

	// Convert to standard format
	validation := &interfaces.NumberValidation{
		PhoneNumber: phoneNumber,
		IsValid:     apiValidation.Valid,
		IsMobile:    apiValidation.Type == "mobile",
	}

	// Add carrier information if available
	if apiValidation.Carrier != nil {
		validation.Carrier = &interfaces.CarrierInfo{
			Name: apiValidation.Carrier.Name,
			Type: apiValidation.Carrier.Type,
		}
	}

	// Add country information if available
	if apiValidation.Country != nil {
		validation.Country = &interfaces.CountryInfo{
			Code:        apiValidation.Country.Code,
			Name:        apiValidation.Country.Name,
			CountryCode: apiValidation.Country.CallingCode,
		}
	}

	return validation, nil
}

// GetProviderInfo implements the SMSProvider.GetProviderInfo method
func (p *ExampleProvider) GetProviderInfo() interfaces.ProviderInfo {
	return interfaces.ProviderInfo{
		Name:    "ExampleProvider",
		Version: "1.0.0",
		SupportedRegions: []string{
			"US", "CA", "GB", "AU", "DE", "FR",
		},
		Capabilities: []string{
			"SMS",
			"MMS",
			"DeliveryStatus",
			"NumberValidation",
		},
		RateLimits: map[string]int{
			"messages_per_second": 10,
			"messages_per_minute": 600,
			"messages_per_hour":   10000,
		},
		Configuration: map[string]string{
			"base_url":    p.config.BaseURL,
			"from_number": p.config.FromNumber,
		},
	}
}

// Close implements the SMSProvider.Close method
func (p *ExampleProvider) Close() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.closed {
		return nil
	}

	p.logger.Printf("Closing ExampleProvider")

	// Close HTTP connections
	if p.client != nil {
		p.client.CloseIdleConnections()
	}

	p.closed = true
	p.logger.Printf("ExampleProvider closed successfully")
	return nil
}

// Helper methods

func (p *ExampleProvider) validateRequest(req interfaces.SMSRequest) error {
	if req.To == "" {
		return fmt.Errorf("destination phone number is required")
	}
	if req.Body == "" {
		return fmt.Errorf("message body is required")
	}
	if len(req.Body) > 1600 {
		return fmt.Errorf("message body too long: %d characters (max 1600)", len(req.Body))
	}
	if !strings.HasPrefix(req.To, "+") {
		return fmt.Errorf("phone number must be in E.164 format")
	}
	return nil
}

func (p *ExampleProvider) mapStatus(providerStatus string) interfaces.MessageStatus {
	switch strings.ToLower(providerStatus) {
	case "pending", "queued":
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
	case "undelivered":
		return interfaces.StatusUndelivered
	case "canceled", "cancelled":
		return interfaces.StatusCanceled
	default:
		return interfaces.StatusQueued
	}
}

func (p *ExampleProvider) handleAPIError(statusCode int, body []byte) error {
	// Try to parse error response
	var errorResp struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &errorResp); err == nil && errorResp.Error.Code != "" {
		return fmt.Errorf("API error [%s]: %s", errorResp.Error.Code, errorResp.Error.Message)
	}

	// Fallback to HTTP status
	return fmt.Errorf("API error: HTTP %d: %s", statusCode, string(body))
}

func (p *ExampleProvider) basicValidation(phoneNumber string) *interfaces.NumberValidation {
	return &interfaces.NumberValidation{
		PhoneNumber: phoneNumber,
		IsValid:     len(phoneNumber) >= 10 && strings.HasPrefix(phoneNumber, "+"),
		IsMobile:    true, // Assume mobile if we can't determine
	}
}

// API request/response types

type ExampleAPIRequest struct {
	To        string   `json:"to"`
	From      string   `json:"from"`
	Message   string   `json:"message"`
	Type      string   `json:"type,omitempty"`
	MediaURLs []string `json:"media_urls,omitempty"`
}

type ExampleAPIResponse struct {
	ID        string            `json:"id"`
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Cost      *ExampleCost      `json:"cost,omitempty"`
}

type ExampleCost struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type ExampleStatusResponse struct {
	ID           string     `json:"id"`
	Status       string     `json:"status"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeliveredAt  *time.Time `json:"delivered_at,omitempty"`
	ErrorCode    string     `json:"error_code,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

type ExampleValidationResponse struct {
	Valid   bool                    `json:"valid"`
	Type    string                  `json:"type"`
	Carrier *ExampleCarrierInfo     `json:"carrier,omitempty"`
	Country *ExampleCountryInfo     `json:"country,omitempty"`
}

type ExampleCarrierInfo struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type ExampleCountryInfo struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	CallingCode string `json:"calling_code"`
}

// Factory function for provider registration
func NewExampleProviderFactory() func(ctx context.Context, config map[string]interface{}) (interfaces.SMSProvider, error) {
	return func(ctx context.Context, config map[string]interface{}) (interfaces.SMSProvider, error) {
		// Extract configuration
		apiKey, _ := config["api_key"].(string)
		baseURL, _ := config["base_url"].(string)
		fromNumber, _ := config["from_number"].(string)

		// Parse timeout
		var timeout time.Duration
		if timeoutStr, ok := config["timeout"].(string); ok {
			if t, err := time.ParseDuration(timeoutStr); err == nil {
				timeout = t
			}
		}

		// Parse logging flag
		enableLogging, _ := config["enable_logging"].(bool)

		// Create provider configuration
		providerConfig := ExampleConfig{
			APIKey:        apiKey,
			BaseURL:       baseURL,
			FromNumber:    fromNumber,
			Timeout:       timeout,
			EnableLogging: enableLogging,
		}

		return NewExampleProvider(providerConfig)
	}
}

// Example usage
func main() {
	// Example 1: Create provider directly
	config := ExampleConfig{
		APIKey:        "your-api-key",
		BaseURL:       "https://api.example-sms.com",
		FromNumber:    "+1234567890",
		Timeout:       30 * time.Second,
		EnableLogging: true,
	}

	provider, err := NewExampleProvider(config)
	if err != nil {
		log.Fatal(err)
	}
	defer provider.Close()

	// Example 2: Use the provider
	ctx := context.Background()

	// Send SMS
	req := interfaces.SMSRequest{
		To:   "+19876543210",
		From: "+1234567890",
		Body: "Hello from custom provider!",
	}

	resp, err := provider.Send(ctx, req)
	if err != nil {
		log.Printf("Failed to send SMS: %v", err)
		return
	}

	fmt.Printf("SMS sent: %s\n", resp.MessageID)

	// Check status
	status, err := provider.GetStatus(ctx, resp.MessageID)
	if err != nil {
		log.Printf("Failed to get status: %v", err)
		return
	}

	fmt.Printf("Status: %s\n", status.Status)

	// Validate number
	validation, err := provider.ValidateNumber(ctx, "+19876543210")
	if err != nil {
		log.Printf("Failed to validate number: %v", err)
		return
	}

	fmt.Printf("Number valid: %t\n", validation.IsValid)

	// Example 3: Register with framework
	// This would typically be done in an init() function or during setup
	fmt.Println("Custom provider implementation complete!")
}