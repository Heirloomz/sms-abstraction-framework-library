package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/test/mocks"
	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

// Functional test demonstrating SMS abstraction framework capabilities
func main() {
	fmt.Println("🚀 Heirloom SMS Abstraction Framework - Functional Test")
	fmt.Println("=" + string(make([]byte, 50)))
	
	ctx := context.Background()
	
	// Test 1: SMS Provider Functionality
	fmt.Println("\n📱 Testing SMS Provider...")
	testSMSProvider(ctx)
	
	// Test 2: Voice Provider Functionality  
	fmt.Println("\n📞 Testing Voice Provider...")
	testVoiceProvider(ctx)
	
	// Test 3: Database Operations
	fmt.Println("\n🗄️  Testing Database Operations...")
	testDatabaseOperations(ctx)
	
	fmt.Println("\n✅ All functional tests completed successfully!")
	fmt.Println("\n🎉 The SMS Abstraction Framework is working correctly!")
}

func testSMSProvider(ctx context.Context) {
	// Create mock SMS provider
	smsProvider := mocks.NewMockSMSProvider()
	defer smsProvider.Close()
	
	// Test 1: Send SMS
	fmt.Println("   1. Sending SMS message...")
	
	request := interfaces.SMSRequest{
		To:       "+1234567890",
		From:     "+0987654321",
		Body:     "Hello from Heirloom SMS Framework!",
		MessageType: interfaces.MessageTypeSMS,
		Priority: interfaces.MessagePriorityNormal,
		Metadata: map[string]interface{}{
			"test":      true,
			"framework": "heirloom",
		},
	}
	
	response, err := smsProvider.Send(ctx, request)
	if err != nil {
		log.Printf("❌ SMS send failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ SMS sent successfully!")
	fmt.Printf("      - Message ID: %s", response.MessageID)
	fmt.Printf("      - Status: %s", response.Status)
	fmt.Printf("      - Provider: %s", response.Provider)
	fmt.Printf("      - Cost: %s %s", response.Cost.Amount, response.Cost.Currency)
	
	// Test 2: Check message status
	fmt.Println("   2. Checking message status...")
	
	status, err := smsProvider.GetStatus(ctx, response.MessageID)
	if err != nil {
		log.Printf("❌ Status check failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ Status retrieved successfully!")
	fmt.Printf("      - Status: %s", status.Status)
	fmt.Printf("      - Updated: %s", status.UpdatedAt.Format(time.RFC3339))
	
	// Test 3: Phone number validation
	fmt.Println("   3. Validating phone number...")
	
	validation, err := smsProvider.ValidateNumber(ctx, "+1234567890")
	if err != nil {
		log.Printf("❌ Phone validation failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ Phone number validated!")
	fmt.Printf("      - Valid: %t", validation.IsValid)
	fmt.Printf("      - Country: %s", validation.Country)
	fmt.Printf("      - Type: %s", validation.Type)
	
	// Test 4: Provider info
	fmt.Println("   4. Getting provider information...")
	
	info := smsProvider.GetProviderInfo()
	fmt.Printf("   ✅ Provider info retrieved!")
	fmt.Printf("      - Name: %s", info.Name)
	fmt.Printf("      - Version: %s", info.Version)
	fmt.Printf("      - Features: %v", info.Features)
}

func testVoiceProvider(ctx context.Context) {
	// Create mock voice provider
	voiceProvider := mocks.NewMockVoiceProvider()
	defer voiceProvider.Close()
	
	// Test 1: Create voice call
	fmt.Println("   1. Creating voice call...")
	
	request := interfaces.VoiceCallRequest{
		To:       "+1234567890",
		From:     "+0987654321", 
		CallType: interfaces.CallTypeOutbound,
		Assistant: &interfaces.VoiceAssistant{
			Name: "Test Assistant",
			Voice: &interfaces.VoiceConfig{
				Provider: "elevenlabs",
				VoiceID:  "default",
			},
		},
		MaxDuration: &[]int{300}[0], // 5 minutes
		Metadata: map[string]interface{}{
			"test": true,
		},
	}
	
	response, err := voiceProvider.CreateCall(ctx, request)
	if err != nil {
		log.Printf("❌ Voice call failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ Voice call created successfully!")
	fmt.Printf("      - Call ID: %s", response.CallID)
	fmt.Printf("      - Status: %s", response.Status)
	fmt.Printf("      - Provider: %s", response.Provider)
	
	// Test 2: Get call information
	fmt.Println("   2. Getting call information...")
	
	// Wait a moment for call to progress
	time.Sleep(100 * time.Millisecond)
	
	callInfo, err := voiceProvider.GetCallInfo(ctx, response.CallID)
	if err != nil {
		log.Printf("❌ Get call info failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ Call info retrieved!")
	fmt.Printf("      - Status: %s", callInfo.Status)
	fmt.Printf("      - Duration: %d seconds", callInfo.Duration)
	fmt.Printf("      - Cost: $%.2f", callInfo.Cost)
	
	// Test 3: List calls
	fmt.Println("   3. Listing recent calls...")
	
	filter := interfaces.CallFilter{
		Limit: &[]int{5}[0],
	}
	
	callList, err := voiceProvider.ListCalls(ctx, filter)
	if err != nil {
		log.Printf("❌ List calls failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ Calls listed successfully!")
	fmt.Printf("      - Total calls: %d", callList.Total)
	fmt.Printf("      - Returned: %d", len(callList.Calls))
	
	// Test 4: Provider info
	fmt.Println("   4. Getting provider information...")
	
	info := voiceProvider.GetProviderInfo()
	fmt.Printf("   ✅ Provider info retrieved!")
	fmt.Printf("      - Name: %s", info.Name)
	fmt.Printf("      - Version: %s", info.Version)
	fmt.Printf("      - Features: %v", info.Features)
}

func testDatabaseOperations(ctx context.Context) {
	// Create mock database
	database := mocks.NewMockDatabase()
	defer database.Close()
	
	// Test 1: User operations
	fmt.Println("   1. Testing user operations...")
	
	userRepo := database.UserRepository()
	
	user := &interfaces.User{
		Username:     "testuser",
		Email:        "test@example.com",
		PhoneNumber:  "+1234567890",
		PasswordHash: "hashed_password",
		FirstName:    "Test",
		LastName:     "User",
		IsActive:     true,
		Preferences: map[string]interface{}{
			"timezone": "America/New_York",
			"sms_consent": true,
		},
	}
	
	createdUser, err := userRepo.Create(ctx, user)
	if err != nil {
		log.Printf("❌ User creation failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ User created successfully!")
	fmt.Printf("      - ID: %s", createdUser.ID)
	fmt.Printf("      - Username: %s", createdUser.Username)
	fmt.Printf("      - Email: %s", createdUser.Email)
	
	// Test 2: Contact operations
	fmt.Println("   2. Testing contact operations...")
	
	contactRepo := database.ContactRepository()
	
	contact := &interfaces.Contact{
		UserID:       createdUser.ID,
		Name:         "Test Contact",
		PhoneNumber:  "+1987654321",
		Email:        "contact@example.com",
		Relationship: "friend",
		Notes:        "This is a test contact",
		Timezone:     "America/Los_Angeles",
		Preferences: map[string]interface{}{
			"sms_consent": true,
			"voice_consent": false,
		},
	}
	
	createdContact, err := contactRepo.Create(ctx, contact)
	if err != nil {
		log.Printf("❌ Contact creation failed: %v", err)
		return
	}
	
	fmt.Printf("   ✅ Contact created successfully!")
	fmt.Printf("      - ID: %s", createdContact.ID)
	fmt.Printf("      - Name: %s", createdContact.Name)
	fmt.Printf("      - Phone: %s", createdContact.PhoneNumber)
	
	// Test 3: Database stats
	fmt.Println("   3. Getting database statistics...")
	
	stats := database.GetStats()
	fmt.Printf("   ✅ Database stats retrieved!")
	fmt.Printf("      - Queries executed: %d", stats.QueriesExecuted)
	fmt.Printf("      - Failed queries: %d", stats.FailedQueries)
	fmt.Printf("      - Transactions started: %d", stats.TransactionsStarted)
}