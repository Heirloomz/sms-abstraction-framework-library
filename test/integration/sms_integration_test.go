// Package integration provides integration tests for SMS provider functionality.
// These tests verify the interaction between SMS components and mock providers.
package integration

import (
	"context"
	"testing"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
	"github.com/Heirloomz/sms-abstraction-framework-library/test/mocks"
	"github.com/Heirloomz/sms-abstraction-framework-library/test/utils"
)

func TestSMSProviderIntegration(t *testing.T) {
	env := utils.SetupTestEnvironment(t)

	t.Run("SendSMSMessage", func(t *testing.T) {
		testSendSMSMessage(t, env)
	})

	t.Run("GetMessageStatus", func(t *testing.T) {
		testGetMessageStatus(t, env)
	})

	t.Run("ValidatePhoneNumber", func(t *testing.T) {
		testValidatePhoneNumber(t, env)
	})

	t.Run("ProviderInfo", func(t *testing.T) {
		testProviderInfo(t, env)
	})

	t.Run("MessageDeliveryFlow", func(t *testing.T) {
		testMessageDeliveryFlow(t, env)
	})

	t.Run("FailureHandling", func(t *testing.T) {
		testSMSFailureHandling(t, env)
	})

	t.Run("ConcurrentSending", func(t *testing.T) {
		testConcurrentSMSSending(t, env)
	})
}

func testSendSMSMessage(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	testCases := []struct {
		name    string
		request interfaces.SMSRequest
		wantErr bool
	}{
		{
			name: "ValidSMSRequest",
			request: utils.CreateTestSMSRequest(
				"+15551234567",
				"+15559876543",
				"Hello, this is a test message.",
			),
			wantErr: false,
		},
		{
			name: "LongMessage",
			request: utils.CreateTestSMSRequest(
				"+15551234567",
				"+15559876543",
				"This is a very long message that exceeds the normal SMS length limit to test message segmentation and handling of longer content in the SMS provider implementation.",
			),
			wantErr: false,
		},
		{
			name: "EmptyMessage",
			request: utils.CreateTestSMSRequest(
				"+15551234567",
				"+15559876543",
				"",
			),
			wantErr: true,
		},
		{
			name: "InvalidDestination",
			request: utils.CreateTestSMSRequest(
				"invalid-phone",
				"+15559876543",
				"Test message",
			),
			wantErr: true,
		},
		{
			name: "EmptyDestination",
			request: utils.CreateTestSMSRequest(
				"",
				"+15559876543",
				"Test message",
			),
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			response, err := env.SMSProvider.Send(ctx, tc.request)

			if tc.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if response == nil {
				t.Fatal("Response is nil")
			}

			if response.MessageID == "" {
				t.Error("Message ID is empty")
			}

			if response.Status == "" {
				t.Error("Status is empty")
			}

			if response.CreatedAt.IsZero() {
				t.Error("CreatedAt is zero")
			}

			// Verify message is trackable
			status, err := env.SMSProvider.GetStatus(ctx, response.MessageID)
			if err != nil {
				t.Errorf("Failed to get status: %v", err)
			}

			if status.MessageID != response.MessageID {
				t.Errorf("Message ID mismatch: got %s, want %s", status.MessageID, response.MessageID)
			}
		})
	}
}

func testGetMessageStatus(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Send a test message first
	request := utils.CreateTestSMSRequest(
		"+15551234567",
		"+15559876543",
		"Test message for status checking",
	)

	response, err := env.SMSProvider.Send(ctx, request)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	t.Run("ValidMessageID", func(t *testing.T) {
		status, err := env.SMSProvider.GetStatus(ctx, response.MessageID)
		if err != nil {
			t.Fatalf("Failed to get status: %v", err)
		}

		if status.MessageID != response.MessageID {
			t.Errorf("Message ID mismatch: got %s, want %s", status.MessageID, response.MessageID)
		}

		if status.Status == "" {
			t.Error("Status is empty")
		}

		if status.UpdatedAt.IsZero() {
			t.Error("UpdatedAt is zero")
		}
	})

	t.Run("InvalidMessageID", func(t *testing.T) {
		_, err := env.SMSProvider.GetStatus(ctx, "invalid-message-id")
		if err == nil {
			t.Error("Expected error for invalid message ID")
		}
	})

	t.Run("EmptyMessageID", func(t *testing.T) {
		_, err := env.SMSProvider.GetStatus(ctx, "")
		if err == nil {
			t.Error("Expected error for empty message ID")
		}
	})
}

func testValidatePhoneNumber(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	testCases := []struct {
		name        string
		phoneNumber string
		expectValid bool
		expectError bool
	}{
		{
			name:        "ValidUSNumber",
			phoneNumber: "+15551234567",
			expectValid: true,
			expectError: false,
		},
		{
			name:        "ValidCanadianNumber",
			phoneNumber: "+15141234567",
			expectValid: true,
			expectError: false,
		},
		{
			name:        "ValidUKNumber",
			phoneNumber: "+447123456789",
			expectValid: true,
			expectError: false,
		},
		{
			name:        "InvalidFormat",
			phoneNumber: "5551234567",
			expectValid: false,
			expectError: false,
		},
		{
			name:        "TooShort",
			phoneNumber: "+1555",
			expectValid: false,
			expectError: false,
		},
		{
			name:        "TooLong",
			phoneNumber: "+155512345678901234",
			expectValid: false,
			expectError: false,
		},
		{
			name:        "InvalidCharacters",
			phoneNumber: "+1555abc4567",
			expectValid: false,
			expectError: false,
		},
		{
			name:        "EmptyNumber",
			phoneNumber: "",
			expectValid: false,
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			validation, err := env.SMSProvider.ValidateNumber(ctx, tc.phoneNumber)

			if tc.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if validation == nil {
				t.Fatal("Validation result is nil")
			}

			if validation.PhoneNumber != tc.phoneNumber {
				t.Errorf("Phone number mismatch: got %s, want %s", validation.PhoneNumber, tc.phoneNumber)
			}

			if validation.IsValid != tc.expectValid {
				t.Errorf("Validity mismatch: got %t, want %t", validation.IsValid, tc.expectValid)
			}

			if tc.expectValid {
				if validation.Country == nil {
					t.Error("Country info is nil for valid number")
				}
				if validation.Carrier == nil {
					t.Error("Carrier info is nil for valid number")
				}
			} else {
				if len(validation.ValidationErrors) == 0 {
					t.Error("Expected validation errors for invalid number")
				}
			}
		})
	}
}

func testProviderInfo(t *testing.T, env *utils.TestEnvironment) {
	info := env.SMSProvider.GetProviderInfo()

	if info.Name == "" {
		t.Error("Provider name is empty")
	}

	if info.Version == "" {
		t.Error("Provider version is empty")
	}

	if len(info.SupportedRegions) == 0 {
		t.Error("No supported regions")
	}

	if len(info.Capabilities) == 0 {
		t.Error("No capabilities listed")
	}

	// Check for expected capabilities
	expectedCapabilities := []string{"sms", "delivery_status", "number_validation"}
	for _, expected := range expectedCapabilities {
		found := false
		for _, capability := range info.Capabilities {
			if capability == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Missing expected capability: %s", expected)
		}
	}

	if len(info.RateLimits) == 0 {
		t.Error("No rate limits specified")
	}
}

func testMessageDeliveryFlow(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Send a message
	request := utils.CreateTestSMSRequest(
		"+15551234567",
		"+15559876543",
		"Test message for delivery flow",
	)

	response, err := env.SMSProvider.Send(ctx, request)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	// Wait for delivery
	env.AssertSMSDelivered(t, response.MessageID)

	// Check final status
	status, err := env.SMSProvider.GetStatus(ctx, response.MessageID)
	if err != nil {
		t.Fatalf("Failed to get final status: %v", err)
	}

	if !status.Status.IsSuccess() {
		t.Errorf("Expected successful delivery, got: %s", status.Status)
	}

	if status.DeliveredAt == nil {
		t.Error("DeliveredAt should be set for delivered message")
	}

	// Verify message is stored in mock provider
	mockMessage, exists := env.SMSProvider.GetMessage(response.MessageID)
	if !exists {
		t.Error("Message not found in mock provider")
	}

	if mockMessage.Request.Body != request.Body {
		t.Errorf("Message content mismatch: got %s, want %s", mockMessage.Request.Body, request.Body)
	}
}

func testSMSFailureHandling(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Use a test phone number configured to always fail
	request := utils.CreateTestSMSRequest(
		"+15551234568", // This number is configured to always fail
		"+15559876543",
		"This message should fail",
	)

	_, err := env.SMSProvider.Send(ctx, request)
	if err == nil {
		t.Error("Expected send to fail for always-fail number")
	}

	// Test failure with manual simulation
	normalRequest := utils.CreateTestSMSRequest(
		"+15551234567",
		"+15559876543",
		"Normal message for failure simulation",
	)

	response, err := env.SMSProvider.Send(ctx, normalRequest)
	if err != nil {
		t.Fatalf("Failed to send normal message: %v", err)
	}

	// Simulate failure
	err = env.SMSProvider.SimulateFailure(response.MessageID, "DELIVERY_FAILED", "Test failure")
	if err != nil {
		t.Fatalf("Failed to simulate failure: %v", err)
	}

	// Check status shows failure
	status, err := env.SMSProvider.GetStatus(ctx, response.MessageID)
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}

	if !status.Status.IsError() {
		t.Errorf("Expected error status, got: %s", status.Status)
	}

	if status.ErrorCode == nil || *status.ErrorCode != "DELIVERY_FAILED" {
		t.Error("Error code not set correctly")
	}

	if status.ErrorMessage == nil || *status.ErrorMessage != "Test failure" {
		t.Error("Error message not set correctly")
	}
}

func testConcurrentSMSSending(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()
	concurrency := 10
	messagesPerWorker := 5

	// Channel to collect results
	results := make(chan error, concurrency*messagesPerWorker)

	// Start concurrent workers
	for i := 0; i < concurrency; i++ {
		go func(workerID int) {
			for j := 0; j < messagesPerWorker; j++ {
				request := utils.CreateTestSMSRequest(
					utils.GenerateTestPhoneNumber(),
					"+15559876543",
					"Concurrent test message",
				)

				_, err := env.SMSProvider.Send(ctx, request)
				results <- err
			}
		}(i)
	}

	// Collect results
	totalMessages := concurrency * messagesPerWorker
	successCount := 0
	errorCount := 0

	for i := 0; i < totalMessages; i++ {
		err := <-results
		if err != nil {
			errorCount++
		} else {
			successCount++
		}
	}

	t.Logf("Concurrent SMS sending results: %d success, %d errors", successCount, errorCount)

	// Most messages should succeed (allowing for some test failures due to mock failure rate)
	if float64(successCount)/float64(totalMessages) < 0.8 {
		t.Errorf("Too many failures in concurrent sending: %d/%d succeeded", successCount, totalMessages)
	}

	// Check provider statistics
	stats := env.SMSProvider.GetStats()
	if stats.MessagesSent < successCount {
		t.Errorf("Provider stats inconsistent: sent=%d, successful=%d", stats.MessagesSent, successCount)
	}
}

func TestSMSProviderClosure(t *testing.T) {
	env := utils.SetupTestEnvironment(t)
	ctx := context.Background()

	// Close the provider
	err := env.SMSProvider.Close()
	if err != nil {
		t.Fatalf("Failed to close provider: %v", err)
	}

	// Try to send a message after closure
	request := utils.CreateTestSMSRequest(
		"+15551234567",
		"+15559876543",
		"This should fail",
	)

	_, err = env.SMSProvider.Send(ctx, request)
	if err == nil {
		t.Error("Expected error when sending to closed provider")
	}

	// Try to get status after closure
	_, err = env.SMSProvider.GetStatus(ctx, "any-message-id")
	if err == nil {
		t.Error("Expected error when getting status from closed provider")
	}

	// Try to validate number after closure
	_, err = env.SMSProvider.ValidateNumber(ctx, "+15551234567")
	if err == nil {
		t.Error("Expected error when validating number with closed provider")
	}
}

func TestSMSProviderReset(t *testing.T) {
	env := utils.SetupTestEnvironment(t)
	ctx := context.Background()

	// Send some messages
	for i := 0; i < 5; i++ {
		request := utils.CreateTestSMSRequest(
			utils.GenerateTestPhoneNumber(),
			"+15559876543",
			"Test message",
		)

		_, err := env.SMSProvider.Send(ctx, request)
		if err != nil {
			t.Fatalf("Failed to send message %d: %v", i, err)
		}
	}

	// Check stats before reset
	statsBefore := env.SMSProvider.GetStats()
	if statsBefore.MessagesSent == 0 {
		t.Error("No messages sent before reset")
	}

	// Reset the provider
	env.SMSProvider.Reset()

	// Check stats after reset
	statsAfter := env.SMSProvider.GetStats()
	if statsAfter.MessagesSent != 0 {
		t.Errorf("Stats not reset: MessagesSent=%d", statsAfter.MessagesSent)
	}

	if statsAfter.TotalRequests != 0 {
		t.Errorf("Stats not reset: TotalRequests=%d", statsAfter.TotalRequests)
	}
}

func TestSMSProviderBehaviorConfiguration(t *testing.T) {
	env := utils.SetupTestEnvironment(t)
	ctx := context.Background()

	// Configure custom behavior for a test number
	testPhone := "+15551111111"
	customDelay := 5 * time.Second

	env.SMSProvider.SetBehavior(testPhone, mocks.MockBehavior{
		AlwaysFail:  false,
		CustomDelay: &customDelay,
	})

	// Send message to configured number
	request := utils.CreateTestSMSRequest(
		testPhone,
		"+15559876543",
		"Test message with custom behavior",
	)

	response, err := env.SMSProvider.Send(ctx, request)
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	// Message should initially be queued
	status, err := env.SMSProvider.GetStatus(ctx, response.MessageID)
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}

	if status.Status != interfaces.StatusQueued && status.Status != interfaces.StatusSending {
		t.Errorf("Expected queued or sending status, got: %s", status.Status)
	}

	// Wait for the custom delay
	time.Sleep(customDelay + 1*time.Second)

	// Now check if it has progressed
	status, err = env.SMSProvider.GetStatus(ctx, response.MessageID)
	if err != nil {
		t.Fatalf("Failed to get status after delay: %v", err)
	}

	// Should have progressed beyond initial status
	if status.Status == interfaces.StatusQueued {
		t.Error("Message still queued after custom delay")
	}
}