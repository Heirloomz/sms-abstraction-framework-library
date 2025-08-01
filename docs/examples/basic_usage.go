// Package examples demonstrates basic usage of the SMS Abstraction Framework
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
)

func main() {
	// Example 1: Basic SMS sending
	basicSMSExample()

	// Example 2: SMS with templates
	templateExample()

	// Example 3: Phone number validation
	phoneValidationExample()

	// Example 4: Delivery tracking
	deliveryTrackingExample()

	// Example 5: Batch SMS sending
	batchSMSExample()

	// Example 6: Error handling
	errorHandlingExample()
}

// Example 1: Basic SMS sending
func basicSMSExample() {
	fmt.Println("=== Basic SMS Example ===")

	// Create provider factory from environment variables
	factory, err := sms.NewProviderFactoryFromEnv()
	if err != nil {
		log.Printf("Failed to create factory: %v", err)
		return
	}

	// Create SMS provider (uses SMS_PROVIDER env var or defaults to Twilio)
	provider, err := factory.CreateDefaultProvider()
	if err != nil {
		log.Printf("Failed to create provider: %v", err)
		return
	}
	defer provider.Close()

	// Create SMS request
	req := interfaces.SMSRequest{
		To:       "+19876543210",  // Recipient phone number
		From:     "+1234567890",   // Your Twilio number
		Body:     "Hello from the SMS Abstraction Framework!",
		Priority: interfaces.MessagePriorityNormal,
	}

	// Send SMS
	ctx := context.Background()
	resp, err := provider.Send(ctx, req)
	if err != nil {
		log.Printf("Failed to send SMS: %v", err)
		return
	}

	fmt.Printf("SMS sent successfully!\n")
	fmt.Printf("Message ID: %s\n", resp.MessageID)
	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Created At: %s\n", resp.CreatedAt.Format(time.RFC3339))

	if resp.Cost != nil {
		fmt.Printf("Cost: %s %s\n", resp.Cost.Amount, resp.Cost.Currency)
	}

	fmt.Println()
}

// Example 2: SMS with templates
func templateExample() {
	fmt.Println("=== Template Example ===")

	// Create provider
	factory, err := sms.NewProviderFactoryFromEnv()
	if err != nil {
		log.Printf("Failed to create factory: %v", err)
		return
	}

	provider, err := factory.CreateDefaultProvider()
	if err != nil {
		log.Printf("Failed to create provider: %v", err)
		return
	}
	defer provider.Close()

	// Create template engine
	engine := sms.NewTemplateEngine()

	// Register a template
	template := &sms.Template{
		ID:   "welcome",
		Name: "Welcome Message",
		Body: "Welcome {{.Name}} to {{.Company}}! Your account is now active. Your username is {{.Username}}.",
	}

	err = engine.RegisterTemplate(template)
	if err != nil {
		log.Printf("Failed to register template: %v", err)
		return
	}

	// Prepare template data
	data := map[string]interface{}{
		"Name":     "John Doe",
		"Company":  "Acme Corporation",
		"Username": "john.doe",
	}

	// Render template
	message, err := engine.RenderTemplate("welcome", data)
	if err != nil {
		log.Printf("Failed to render template: %v", err)
		return
	}

	fmt.Printf("Rendered template: %s\n", message)

	// Send templated SMS
	req := interfaces.SMSRequest{
		To:   "+19876543210",
		From: "+1234567890",
		Body: message,
	}

	ctx := context.Background()
	resp, err := provider.Send(ctx, req)
	if err != nil {
		log.Printf("Failed to send templated SMS: %v", err)
		return
	}

	fmt.Printf("Templated SMS sent: %s\n", resp.MessageID)
	fmt.Println()
}

// Example 3: Phone number validation
func phoneValidationExample() {
	fmt.Println("=== Phone Validation Example ===")

	factory, err := sms.NewProviderFactoryFromEnv()
	if err != nil {
		log.Printf("Failed to create factory: %v", err)
		return
	}

	provider, err := factory.CreateDefaultProvider()
	if err != nil {
		log.Printf("Failed to create provider: %v", err)
		return
	}
	defer provider.Close()

	// Phone numbers to validate
	phoneNumbers := []string{
		"+19876543210",    // Valid US mobile
		"+441234567890",   // Valid UK number
		"+1234567890",     // Valid but ambiguous
		"9876543210",      // Invalid format (missing +)
		"+1invalid",       // Invalid format
	}

	ctx := context.Background()

	for _, phoneNumber := range phoneNumbers {
		fmt.Printf("Validating: %s\n", phoneNumber)

		validation, err := provider.ValidateNumber(ctx, phoneNumber)
		if err != nil {
			log.Printf("  Validation failed: %v", err)
			continue
		}

		fmt.Printf("  Valid: %t\n", validation.IsValid)
		fmt.Printf("  Mobile: %t\n", validation.IsMobile)

		if validation.Country != nil {
			fmt.Printf("  Country: %s (%s)\n", validation.Country.Name, validation.Country.Code)
		}

		if validation.Carrier != nil {
			fmt.Printf("  Carrier: %s (%s)\n", validation.Carrier.Name, validation.Carrier.Type)
		}

		if len(validation.ValidationErrors) > 0 {
			fmt.Printf("  Errors: %v\n", validation.ValidationErrors)
		}

		fmt.Println()
	}
}

// Example 4: Delivery tracking
func deliveryTrackingExample() {
	fmt.Println("=== Delivery Tracking Example ===")

	factory, err := sms.NewProviderFactoryFromEnv()
	if err != nil {
		log.Printf("Failed to create factory: %v", err)
		return
	}

	provider, err := factory.CreateDefaultProvider()
	if err != nil {
		log.Printf("Failed to create provider: %v", err)
		return
	}
	defer provider.Close()

	// Send SMS
	req := interfaces.SMSRequest{
		To:   "+19876543210",
		From: "+1234567890",
		Body: "This is a test message for delivery tracking.",
	}

	ctx := context.Background()
	resp, err := provider.Send(ctx, req)
	if err != nil {
		log.Printf("Failed to send SMS: %v", err)
		return
	}

	fmt.Printf("SMS sent: %s\n", resp.MessageID)

	// Track delivery status
	messageID := resp.MessageID
	maxAttempts := 12 // Check for 1 minute (12 * 5 seconds)

	for attempt := 0; attempt < maxAttempts; attempt++ {
		status, err := provider.GetStatus(ctx, messageID)
		if err != nil {
			log.Printf("Failed to get status: %v", err)
			break
		}

		fmt.Printf("Status check %d: %s\n", attempt+1, status.Status)

		// Check if message is in final state
		if status.Status.IsTerminal() {
			if status.Status.IsSuccess() {
				fmt.Printf("✅ Message delivered successfully!\n")
				if status.DeliveredAt != nil {
					fmt.Printf("Delivered at: %s\n", status.DeliveredAt.Format(time.RFC3339))
				}
			} else {
				fmt.Printf("❌ Message delivery failed\n")
				if status.ErrorMessage != nil {
					fmt.Printf("Error: %s\n", *status.ErrorMessage)
				}
			}
			break
		}

		// Wait before next check
		time.Sleep(5 * time.Second)
	}

	fmt.Println()
}

// Example 5: Batch SMS sending
func batchSMSExample() {
	fmt.Println("=== Batch SMS Example ===")

	factory, err := sms.NewProviderFactoryFromEnv()
	if err != nil {
		log.Printf("Failed to create factory: %v", err)
		return
	}

	provider, err := factory.CreateDefaultProvider()
	if err != nil {
		log.Printf("Failed to create provider: %v", err)
		return
	}
	defer provider.Close()

	// Prepare batch messages
	messages := []struct {
		To      string
		Message string
	}{
		{"+19876543210", "Hello John! Welcome to our service."},
		{"+15551234567", "Hi Sarah! Your order has been confirmed."},
		{"+14167890123", "Hey Mike! Your appointment is tomorrow at 3 PM."},
	}

	ctx := context.Background()
	var results []interfaces.SMSResponse

	// Send messages with rate limiting
	for i, msg := range messages {
		fmt.Printf("Sending message %d/%d to %s\n", i+1, len(messages), msg.To)

		req := interfaces.SMSRequest{
			To:   msg.To,
			From: "+1234567890",
			Body: msg.Message,
		}

		resp, err := provider.Send(ctx, req)
		if err != nil {
			log.Printf("Failed to send message to %s: %v", msg.To, err)
			continue
		}

		results = append(results, *resp)
		fmt.Printf("Sent: %s\n", resp.MessageID)

		// Rate limiting: wait 1 second between messages
		if i < len(messages)-1 {
			time.Sleep(1 * time.Second)
		}
	}

	fmt.Printf("Batch sending complete. Sent %d messages.\n", len(results))
	fmt.Println()
}

// Example 6: Error handling
func errorHandlingExample() {
	fmt.Println("=== Error Handling Example ===")

	factory, err := sms.NewProviderFactoryFromEnv()
	if err != nil {
		log.Printf("Failed to create factory: %v", err)
		return
	}

	provider, err := factory.CreateDefaultProvider()
	if err != nil {
		log.Printf("Failed to create provider: %v", err)
		return
	}
	defer provider.Close()

	ctx := context.Background()

	// Example of various error scenarios
	errorCases := []struct {
		name string
		req  interfaces.SMSRequest
	}{
		{
			name: "Invalid phone number format",
			req: interfaces.SMSRequest{
				To:   "invalid-phone",
				From: "+1234567890",
				Body: "Test message",
			},
		},
		{
			name: "Empty message body",
			req: interfaces.SMSRequest{
				To:   "+19876543210",
				From: "+1234567890",
				Body: "",
			},
		},
		{
			name: "Message too long",
			req: interfaces.SMSRequest{
				To:   "+19876543210",
				From: "+1234567890",
				Body: generateLongMessage(2000), // SMS limit is typically 1600 chars
			},
		},
	}

	for _, testCase := range errorCases {
		fmt.Printf("Testing: %s\n", testCase.name)

		resp, err := provider.Send(ctx, testCase.req)
		if err != nil {
			fmt.Printf("  ❌ Expected error: %v\n", err)

			// Handle different types of errors
			switch {
			case isValidationError(err):
				fmt.Printf("  → Validation error detected\n")
			case isRateLimitError(err):
				fmt.Printf("  → Rate limit error detected\n")
			case isProviderError(err):
				fmt.Printf("  → Provider error detected\n")
			default:
				fmt.Printf("  → Unknown error type\n")
			}
		} else {
			fmt.Printf("  ✅ Unexpected success: %s\n", resp.MessageID)
		}

		fmt.Println()
	}
}

// Helper functions

func generateLongMessage(length int) string {
	message := "This is a very long test message. "
	for len(message) < length {
		message += "Lorem ipsum dolor sit amet, consectetur adipiscing elit. "
	}
	return message[:length]
}

func isValidationError(err error) bool {
	// Check if error is a validation error
	return err != nil && (
		fmt.Sprintf("%v", err) == "invalid request" ||
		fmt.Sprintf("%v", err) == "validation error")
}

func isRateLimitError(err error) bool {
	// Check if error is a rate limit error
	return err != nil && fmt.Sprintf("%v", err) == "rate limit exceeded"
}

func isProviderError(err error) bool {
	// Check if error is a provider-specific error
	return err != nil && fmt.Sprintf("%v", err) == "provider error"
}