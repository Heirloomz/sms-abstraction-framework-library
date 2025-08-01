package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Heirloomz/sms-abstraction-framework-library/test/mocks"
	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

// Simple CLI-style demo showing SMS framework capabilities
func main() {
	if len(os.Args) < 2 {
		showHelp()
		return
	}
	
	ctx := context.Background()
	command := os.Args[1]
	
	switch command {
	case "sms":
		handleSMSCommand(ctx, os.Args[2:])
	case "voice":
		handleVoiceCommand(ctx, os.Args[2:])
	case "test":
		handleTestCommand(ctx, os.Args[2:])
	case "help", "--help", "-h":
		showHelp()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		showHelp()
	}
}

func handleSMSCommand(ctx context.Context, args []string) {
	if len(args) == 0 {
		fmt.Println("SMS commands: send, status, validate")
		return
	}
	
	smsProvider := mocks.NewMockSMSProvider()
	
	switch args[0] {
	case "send":
		if len(args) < 3 {
			fmt.Println("Usage: sms send <to> <message>")
			return
		}
		
		to := args[1]
		message := args[2]
		
		request := interfaces.SMSRequest{
			To:          to,
			From:        "+0987654321",
			Body:        message,
			MessageType: interfaces.MessageTypeSMS,
			Priority:    interfaces.MessagePriorityNormal,
		}
		
		response, err := smsProvider.Send(ctx, request)
		if err != nil {
			fmt.Printf("❌ Failed to send SMS: %v\n", err)
			return
		}
		
		fmt.Printf("✅ SMS sent successfully!\n")
		fmt.Printf("   Message ID: %s\n", response.MessageID)
		fmt.Printf("   Status: %s\n", response.Status)
		fmt.Printf("   Cost: %s %s\n", response.Cost.Amount, response.Cost.Currency)
		
	case "validate":
		if len(args) < 2 {
			fmt.Println("Usage: sms validate <phone_number>")
			return
		}
		
		phone := args[1]
		validation, err := smsProvider.ValidateNumber(ctx, phone)
		if err != nil {
			fmt.Printf("❌ Validation failed: %v\n", err)
			return
		}
		
		fmt.Printf("✅ Phone number validation:\n")
		fmt.Printf("   Number: %s\n", validation.PhoneNumber)
		fmt.Printf("   Valid: %t\n", validation.IsValid)
		fmt.Printf("   Country: %s\n", validation.Country)
		fmt.Printf("   Carrier: %s\n", validation.Carrier)
		
	default:
		fmt.Printf("Unknown SMS command: %s\n", args[0])
	}
}

func handleVoiceCommand(ctx context.Context, args []string) {
	if len(args) == 0 {
		fmt.Println("Voice commands: call, list")
		return
	}
	
	voiceProvider := mocks.NewMockVoiceProvider()
	
	switch args[0] {
	case "call":
		if len(args) < 2 {
			fmt.Println("Usage: voice call <to>")
			return
		}
		
		to := args[1]
		
		request := interfaces.VoiceCallRequest{
			To:       to,
			From:     "+0987654321",
			CallType: interfaces.CallTypeOutbound,
			Assistant: &interfaces.VoiceAssistant{
				Name: "Demo Assistant",
				Voice: &interfaces.VoiceConfig{
					Provider: "mock",
					VoiceID:  "default",
				},
			},
		}
		
		response, err := voiceProvider.CreateCall(ctx, request)
		if err != nil {
			fmt.Printf("❌ Failed to create call: %v\n", err)
			return
		}
		
		fmt.Printf("✅ Voice call created successfully!\n")
		fmt.Printf("   Call ID: %s\n", response.CallID)
		fmt.Printf("   Status: %s\n", response.Status)
		
	case "list":
		filter := interfaces.CallFilter{
			Limit: &[]int{5}[0],
		}
		
		callList, err := voiceProvider.ListCalls(ctx, filter)
		if err != nil {
			fmt.Printf("❌ Failed to list calls: %v\n", err)
			return
		}
		
		fmt.Printf("✅ Recent calls:\n")
		fmt.Printf("   Total: %d calls\n", callList.Total)
		for i, call := range callList.Calls {
			fmt.Printf("   %d. Call ID: %s, Status: %s\n", i+1, call.CallID, call.Status)
		}
		
	default:
		fmt.Printf("Unknown voice command: %s\n", args[0])
	}
}

func handleTestCommand(ctx context.Context, args []string) {
	if len(args) == 0 {
		fmt.Println("Test commands: health, all")
		return
	}
	
	switch args[0] {
	case "health":
		fmt.Println("🔍 Running health checks...")
		
		// Test SMS provider
		smsProvider := mocks.NewMockSMSProvider()
		info := smsProvider.GetProviderInfo()
		fmt.Printf("✅ SMS Provider: %s v%s\n", info.Name, info.Version)
		
		// Test Voice provider
		voiceProvider := mocks.NewMockVoiceProvider()
		voiceInfo := voiceProvider.GetProviderInfo()
		fmt.Printf("✅ Voice Provider: %s v%s\n", voiceInfo.Name, voiceInfo.Version)
		
		// Test Database
		database := mocks.NewMockDatabase()
		stats := database.GetStats()
		fmt.Printf("✅ Database: %d queries executed\n", stats.QueriesExecuted)
		
	case "all":
		fmt.Println("🧪 Running comprehensive tests...")
		
		// Run the same tests as our demo
		smsProvider := mocks.NewMockSMSProvider()
		
		request := interfaces.SMSRequest{
			To:   "+1234567890",
			From: "+0987654321",
			Body: "Test message",
		}
		
		response, err := smsProvider.Send(ctx, request)
		if err != nil {
			fmt.Printf("❌ SMS test failed: %v\n", err)
		} else {
			fmt.Printf("✅ SMS test passed: Message ID %s\n", response.MessageID)
		}
		
		// Test database
		database := mocks.NewMockDatabase()
		userRepo := database.UserRepository()
		
		user := &interfaces.User{
			Username: "testuser",
			Email:    "test@example.com",
		}
		
		_, err = userRepo.Create(ctx, user)
		if err != nil {
			fmt.Printf("❌ Database test failed: %v\n", err)
		} else {
			fmt.Printf("✅ Database test passed\n")
		}
		
		fmt.Println("✅ All tests completed!")
		
	default:
		fmt.Printf("Unknown test command: %s\n", args[0])
	}
}

func showHelp() {
	fmt.Println("Heirloom SMS Abstraction Framework - Demo CLI")
	fmt.Println("===========================================")
	fmt.Println()
	fmt.Println("Usage: go run simple_cli_demo.go <command> [args...]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  sms send <to> <message>     Send an SMS message")
	fmt.Println("  sms validate <phone>        Validate a phone number")
	fmt.Println("  voice call <to>             Make a voice call")
	fmt.Println("  voice list                  List recent calls")
	fmt.Println("  test health                 Run health checks")
	fmt.Println("  test all                    Run all tests")
	fmt.Println("  help                        Show this help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run simple_cli_demo.go sms send +1234567890 \"Hello World\"")
	fmt.Println("  go run simple_cli_demo.go sms validate +1234567890")
	fmt.Println("  go run simple_cli_demo.go voice call +1234567890")
	fmt.Println("  go run simple_cli_demo.go test health")
}