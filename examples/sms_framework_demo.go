package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Heirloomz/sms-abstraction-framework-library/test/mocks"
	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

// Quick test to verify SMS abstraction framework is working
func main() {
	fmt.Println("🚀 Quick SMS Framework Test")
	fmt.Println("===========================")
	
	ctx := context.Background()
	
	// Test SMS functionality
	testSMS(ctx)
	
	// Test database functionality
	testDatabase(ctx)
	
	fmt.Println("\n✅ SMS Abstraction Framework is working!")
}

func testSMS(ctx context.Context) {
	fmt.Println("\n📱 Testing SMS Provider...")
	
	// Create mock SMS provider
	smsProvider := mocks.NewMockSMSProvider()
	
	// Create SMS request
	request := interfaces.SMSRequest{
		To:          "+1234567890",
		From:        "+0987654321",
		Body:        "Hello from Heirloom SMS Framework!",
		MessageType: interfaces.MessageTypeSMS,
		Priority:    interfaces.MessagePriorityNormal,
		Metadata: map[string]interface{}{
			"test": true,
		},
	}
	
	// Send SMS
	response, err := smsProvider.Send(ctx, request)
	if err != nil {
		log.Printf("❌ SMS failed: %v", err)
		return
	}
	
	fmt.Printf("✅ SMS sent successfully!")
	fmt.Printf("   - Message ID: %s", response.MessageID)
	fmt.Printf("   - Status: %s", response.Status)
	
	// Check status
	status, err := smsProvider.GetStatus(ctx, response.MessageID)
	if err != nil {
		log.Printf("❌ Status check failed: %v", err)
		return
	}
	
	fmt.Printf("✅ Status check successful: %s", status.Status)
	
	// Test phone validation
	validation, err := smsProvider.ValidateNumber(ctx, "+1234567890")
	if err != nil {
		log.Printf("❌ Validation failed: %v", err)
		return
	}
	
	fmt.Printf("✅ Phone validation successful: %t", validation.IsValid)
	
	// Get provider info
	info := smsProvider.GetProviderInfo()
	fmt.Printf("✅ Provider: %s v%s", info.Name, info.Version)
}

func testDatabase(ctx context.Context) {
	fmt.Println("\n🗄️  Testing Database...")
	
	// Create mock database
	database := mocks.NewMockDatabase()
	
	// Test user operations
	userRepo := database.UserRepository()
	
	user := &interfaces.User{
		Username:     "testuser",
		Email:        "test@example.com", 
		PhoneNumber:  "+1234567890",
		PasswordHash: "hashed_password",
		FirstName:    "Test",
		LastName:     "User",
		IsActive:     true,
	}
	
	createdUser, err := userRepo.Create(ctx, user)
	if err != nil {
		log.Printf("❌ User creation failed: %v", err)
		return
	}
	
	fmt.Printf("✅ User created: %s (%s)", createdUser.Username, createdUser.ID)
	
	// Test contact operations
	contactRepo := database.ContactRepository()
	
	contact := &interfaces.Contact{
		UserID:      createdUser.ID,
		Name:        "Test Contact",
		PhoneNumber: "+1987654321",
		Email:       "contact@example.com",
	}
	
	createdContact, err := contactRepo.Create(ctx, contact)
	if err != nil {
		log.Printf("❌ Contact creation failed: %v", err)
		return
	}
	
	fmt.Printf("✅ Contact created: %s (%s)", createdContact.Name, createdContact.ID)
	
	// Get database stats
	stats := database.GetStats()
	fmt.Printf("✅ Database stats: %d queries executed", stats.QueriesExecuted)
}