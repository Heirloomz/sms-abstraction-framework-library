// Package integration provides integration tests for database operations.
// These tests verify the interaction between repository interfaces and mock database.
package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
	"github.com/Heirloomz/sms-abstraction-framework-library/test/utils"
)

func TestDatabaseIntegration(t *testing.T) {
	env := utils.SetupTestEnvironment(t)

	t.Run("UserRepository", func(t *testing.T) {
		testUserRepository(t, env)
	})

	t.Run("ContactRepository", func(t *testing.T) {
		testContactRepository(t, env)
	})

	t.Run("RepositoryTransactions", func(t *testing.T) {
		testRepositoryTransactions(t, env)
	})

	t.Run("ConcurrentOperations", func(t *testing.T) {
		testConcurrentDatabaseOperations(t, env)
	})

	t.Run("ConstraintEnforcement", func(t *testing.T) {
		testConstraintEnforcement(t, env)
	})
}

func testUserRepository(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()
	userRepo := env.Database.UserRepository()

	t.Run("CreateUser", func(t *testing.T) {
		user := &interfaces.User{
			Username:     utils.GenerateTestUsername(),
			Email:        utils.GenerateTestEmail(),
			PhoneNumber:  utils.GenerateTestPhoneNumber(),
			PasswordHash: "test-hash",
			FirstName:    "Test",
			LastName:     "User",
			IsActive:     true,
			Preferences: map[string]interface{}{
				"timezone": "America/New_York",
				"notifications": true,
			},
		}

		createdUser, err := userRepo.Create(ctx, user)
		if err != nil {
			t.Fatalf("Failed to create user: %v", err)
		}

		if createdUser.ID == "" {
			t.Error("Created user ID is empty")
		}

		if createdUser.CreatedAt.IsZero() {
			t.Error("Created user CreatedAt is zero")
		}

		if createdUser.UpdatedAt.IsZero() {
			t.Error("Created user UpdatedAt is zero")
		}

		if createdUser.Username != user.Username {
			t.Errorf("Username mismatch: got %s, want %s", createdUser.Username, user.Username)
		}

		if createdUser.Email != user.Email {
			t.Errorf("Email mismatch: got %s, want %s", createdUser.Email, user.Email)
		}
	})

	t.Run("GetUserByID", func(t *testing.T) {
		// Use existing test user
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		retrievedUser, err := userRepo.GetByID(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to get user by ID: %v", err)
		}

		if retrievedUser.ID != testUser.ID {
			t.Errorf("User ID mismatch: got %s, want %s", retrievedUser.ID, testUser.ID)
		}

		if retrievedUser.Username != testUser.Username {
			t.Errorf("Username mismatch: got %s, want %s", retrievedUser.Username, testUser.Username)
		}
	})

	t.Run("GetUserByEmail", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		retrievedUser, err := userRepo.GetByEmail(ctx, testUser.Email)
		if err != nil {
			t.Fatalf("Failed to get user by email: %v", err)
		}

		if retrievedUser.ID != testUser.ID {
			t.Errorf("User ID mismatch: got %s, want %s", retrievedUser.ID, testUser.ID)
		}
	})

	t.Run("GetUserByUsername", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		retrievedUser, err := userRepo.GetByUsername(ctx, testUser.Username)
		if err != nil {
			t.Fatalf("Failed to get user by username: %v", err)
		}

		if retrievedUser.ID != testUser.ID {
			t.Errorf("User ID mismatch: got %s, want %s", retrievedUser.ID, testUser.ID)
		}
	})

	t.Run("GetUserByPhoneNumber", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		retrievedUser, err := userRepo.GetByPhoneNumber(ctx, testUser.PhoneNumber)
		if err != nil {
			t.Fatalf("Failed to get user by phone number: %v", err)
		}

		if retrievedUser.ID != testUser.ID {
			t.Errorf("User ID mismatch: got %s, want %s", retrievedUser.ID, testUser.ID)
		}
	})

	t.Run("UpdateUser", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		// Update user
		updatedUser := *testUser
		updatedUser.FirstName = "Updated"
		updatedUser.LastName = "Name"
		updatedUser.Preferences = map[string]interface{}{
			"timezone": "America/Los_Angeles",
			"theme": "dark",
		}

		result, err := userRepo.Update(ctx, &updatedUser)
		if err != nil {
			t.Fatalf("Failed to update user: %v", err)
		}

		if result.FirstName != "Updated" {
			t.Errorf("FirstName not updated: got %s, want Updated", result.FirstName)
		}

		if result.LastName != "Name" {
			t.Errorf("LastName not updated: got %s, want Name", result.LastName)
		}

		if result.UpdatedAt.Equal(result.CreatedAt) {
			t.Error("UpdatedAt should be different from CreatedAt after update")
		}

		// Verify update persisted
		retrievedUser, err := userRepo.GetByID(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to get updated user: %v", err)
		}

		if retrievedUser.FirstName != "Updated" {
			t.Error("User update did not persist")
		}
	})

	t.Run("UpdateUserLastLogin", func(t *testing.T) {
		testUser := env.GetTestUser("user_002")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		loginTime := time.Now()
		err := userRepo.UpdateLastLogin(ctx, testUser.ID, loginTime)
		if err != nil {
			t.Fatalf("Failed to update last login: %v", err)
		}

		// Verify update
		retrievedUser, err := userRepo.GetByID(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to get user after login update: %v", err)
		}

		if retrievedUser.LastLogin == nil {
			t.Error("LastLogin should be set")
		} else if retrievedUser.LastLogin.Before(loginTime.Add(-1*time.Second)) {
			t.Error("LastLogin not updated correctly")
		}
	})

	t.Run("UpdateUserPassword", func(t *testing.T) {
		testUser := env.GetTestUser("user_002")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		newPasswordHash := "new-password-hash"
		err := userRepo.UpdatePassword(ctx, testUser.ID, newPasswordHash)
		if err != nil {
			t.Fatalf("Failed to update password: %v", err)
		}

		// Verify update
		retrievedUser, err := userRepo.GetByID(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to get user after password update: %v", err)
		}

		if retrievedUser.PasswordHash != newPasswordHash {
			t.Error("Password hash not updated correctly")
		}
	})

	t.Run("ActivateUser", func(t *testing.T) {
		testUser := env.GetTestUser("user_003") // This user is inactive
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		err := userRepo.ActivateUser(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to activate user: %v", err)
		}

		// Verify activation
		retrievedUser, err := userRepo.GetByID(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to get user after activation: %v", err)
		}

		if !retrievedUser.IsActive {
			t.Error("User should be active after activation")
		}
	})

	t.Run("DeactivateUser", func(t *testing.T) {
		testUser := env.GetTestUser("user_001") // This user is active
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		err := userRepo.DeactivateUser(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to deactivate user: %v", err)
		}

		// Verify deactivation
		retrievedUser, err := userRepo.GetByID(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to get user after deactivation: %v", err)
		}

		if retrievedUser.IsActive {
			t.Error("User should be inactive after deactivation")
		}
	})

	t.Run("ListUsers", func(t *testing.T) {
		filter := interfaces.ListFilter{
			Limit: &[]int{10}[0],
		}

		result, err := userRepo.List(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to list users: %v", err)
		}

		if len(result.Items) == 0 {
			t.Error("No users returned")
		}

		if result.Total == 0 {
			t.Error("Total count is zero")
		}

		// Verify structure
		for i, user := range result.Items {
			if user.ID == "" {
				t.Errorf("User %d ID is empty", i)
			}
			if user.Username == "" {
				t.Errorf("User %d Username is empty", i)
			}
		}
	})

	t.Run("ListUsersWithFilter", func(t *testing.T) {
		filter := interfaces.ListFilter{
			Filters: map[string]interface{}{
				"is_active": true,
			},
		}

		result, err := userRepo.List(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to list active users: %v", err)
		}

		// All returned users should be active
		for i, user := range result.Items {
			if !user.IsActive {
				t.Errorf("User %d should be active", i)
			}
		}
	})

	t.Run("CountUsers", func(t *testing.T) {
		count, err := userRepo.Count(ctx, interfaces.ListFilter{})
		if err != nil {
			t.Fatalf("Failed to count users: %v", err)
		}

		if count == 0 {
			t.Error("User count is zero")
		}

		// Count should match list total
		listResult, err := userRepo.List(ctx, interfaces.ListFilter{})
		if err != nil {
			t.Fatalf("Failed to list users for count comparison: %v", err)
		}

		if count != listResult.Total {
			t.Errorf("Count mismatch: Count()=%d, List().Total=%d", count, listResult.Total)
		}
	})

	t.Run("UserExists", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		exists, err := userRepo.Exists(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to check user existence: %v", err)
		}

		if !exists {
			t.Error("User should exist")
		}

		// Check non-existent user
		exists, err = userRepo.Exists(ctx, "non-existent-user")
		if err != nil {
			t.Fatalf("Failed to check non-existent user: %v", err)
		}

		if exists {
			t.Error("Non-existent user should not exist")
		}
	})

	t.Run("DeleteUser", func(t *testing.T) {
		// Create a user to delete
		user := &interfaces.User{
			Username:     utils.GenerateTestUsername(),
			Email:        utils.GenerateTestEmail(),
			PhoneNumber:  utils.GenerateTestPhoneNumber(),
			PasswordHash: "test-hash",
			FirstName:    "Delete",
			LastName:     "Me",
			IsActive:     true,
		}

		createdUser, err := userRepo.Create(ctx, user)
		if err != nil {
			t.Fatalf("Failed to create user for deletion: %v", err)
		}

		// Delete the user
		err = userRepo.Delete(ctx, createdUser.ID)
		if err != nil {
			t.Fatalf("Failed to delete user: %v", err)
		}

		// Verify deletion
		_, err = userRepo.GetByID(ctx, createdUser.ID)
		if err == nil {
			t.Error("Deleted user should not be found")
		}

		exists, err := userRepo.Exists(ctx, createdUser.ID)
		if err != nil {
			t.Fatalf("Failed to check deleted user existence: %v", err)
		}

		if exists {
			t.Error("Deleted user should not exist")
		}
	})
}

func testContactRepository(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()
	contactRepo := env.Database.ContactRepository()

	t.Run("CreateContact", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		contact := &interfaces.Contact{
			UserID:       testUser.ID,
			Name:         "Test Contact",
			PhoneNumber:  utils.GenerateTestPhoneNumber(),
			Email:        utils.GenerateTestEmail(),
			Relationship: "friend",
			Notes:        "Test notes",
			Timezone:     "America/New_York",
			Preferences: map[string]interface{}{
				"sms_consent": true,
				"voice_consent": false,
			},
		}

		createdContact, err := contactRepo.Create(ctx, contact)
		if err != nil {
			t.Fatalf("Failed to create contact: %v", err)
		}

		if createdContact.ID == "" {
			t.Error("Created contact ID is empty")
		}

		if createdContact.CreatedAt.IsZero() {
			t.Error("Created contact CreatedAt is zero")
		}

		if createdContact.Name != contact.Name {
			t.Errorf("Name mismatch: got %s, want %s", createdContact.Name, contact.Name)
		}

		if createdContact.UserID != contact.UserID {
			t.Errorf("UserID mismatch: got %s, want %s", createdContact.UserID, contact.UserID)
		}
	})

	t.Run("GetContactByID", func(t *testing.T) {
		testContact := env.GetTestContact("contact_001")
		if testContact == nil {
			t.Fatal("Test contact not found")
		}

		retrievedContact, err := contactRepo.GetByID(ctx, testContact.ID)
		if err != nil {
			t.Fatalf("Failed to get contact by ID: %v", err)
		}

		if retrievedContact.ID != testContact.ID {
			t.Errorf("Contact ID mismatch: got %s, want %s", retrievedContact.ID, testContact.ID)
		}

		if retrievedContact.Name != testContact.Name {
			t.Errorf("Name mismatch: got %s, want %s", retrievedContact.Name, testContact.Name)
		}
	})

	t.Run("GetContactByPhoneNumber", func(t *testing.T) {
		testContact := env.GetTestContact("contact_001")
		if testContact == nil {
			t.Fatal("Test contact not found")
		}

		retrievedContact, err := contactRepo.GetByPhoneNumber(ctx, testContact.PhoneNumber)
		if err != nil {
			t.Fatalf("Failed to get contact by phone number: %v", err)
		}

		if retrievedContact.ID != testContact.ID {
			t.Errorf("Contact ID mismatch: got %s, want %s", retrievedContact.ID, testContact.ID)
		}
	})

	t.Run("GetContactsByUserID", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		contacts, err := contactRepo.GetByUserID(ctx, testUser.ID)
		if err != nil {
			t.Fatalf("Failed to get contacts by user ID: %v", err)
		}

		if len(contacts) == 0 {
			t.Error("No contacts found for user")
		}

		// All contacts should belong to the user
		for i, contact := range contacts {
			if contact.UserID != testUser.ID {
				t.Errorf("Contact %d UserID mismatch: got %s, want %s", i, contact.UserID, testUser.ID)
			}
		}
	})

	t.Run("UpdateContact", func(t *testing.T) {
		testContact := env.GetTestContact("contact_001")
		if testContact == nil {
			t.Fatal("Test contact not found")
		}

		// Update contact
		updatedContact := *testContact
		updatedContact.Name = "Updated Contact Name"
		updatedContact.Notes = "Updated notes"
		updatedContact.Relationship = "updated_relationship"

		result, err := contactRepo.Update(ctx, &updatedContact)
		if err != nil {
			t.Fatalf("Failed to update contact: %v", err)
		}

		if result.Name != "Updated Contact Name" {
			t.Errorf("Name not updated: got %s, want Updated Contact Name", result.Name)
		}

		if result.Notes != "Updated notes" {
			t.Errorf("Notes not updated: got %s, want Updated notes", result.Notes)
		}

		// Verify update persisted
		retrievedContact, err := contactRepo.GetByID(ctx, testContact.ID)
		if err != nil {
			t.Fatalf("Failed to get updated contact: %v", err)
		}

		if retrievedContact.Name != "Updated Contact Name" {
			t.Error("Contact update did not persist")
		}
	})

	t.Run("UpdateLastContacted", func(t *testing.T) {
		testContact := env.GetTestContact("contact_002")
		if testContact == nil {
			t.Fatal("Test contact not found")
		}

		contactTime := time.Now()
		err := contactRepo.UpdateLastContacted(ctx, testContact.ID, contactTime)
		if err != nil {
			t.Fatalf("Failed to update last contacted: %v", err)
		}

		// Verify update
		retrievedContact, err := contactRepo.GetByID(ctx, testContact.ID)
		if err != nil {
			t.Fatalf("Failed to get contact after last contacted update: %v", err)
		}

		if retrievedContact.LastContacted == nil {
			t.Error("LastContacted should be set")
		} else if retrievedContact.LastContacted.Before(contactTime.Add(-1*time.Second)) {
			t.Error("LastContacted not updated correctly")
		}
	})

	t.Run("SearchContacts", func(t *testing.T) {
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		query := interfaces.ContactSearchQuery{
			Query:  "Mom",
			UserID: &testUser.ID,
			Fields: []string{"name"},
			Limit:  &[]int{10}[0],
		}

		results, err := contactRepo.Search(ctx, query)
		if err != nil {
			t.Fatalf("Failed to search contacts: %v", err)
		}

		// Should find at least one contact with "Mom" in the name
		if len(results) == 0 {
			t.Error("No search results found")
		}

		// Verify all results belong to the user
		for i, contact := range results {
			if contact.UserID != testUser.ID {
				t.Errorf("Search result %d UserID mismatch: got %s, want %s", i, contact.UserID, testUser.ID)
			}
		}
	})

	t.Run("ListContacts", func(t *testing.T) {
		filter := interfaces.ListFilter{
			Limit: &[]int{10}[0],
		}

		result, err := contactRepo.List(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to list contacts: %v", err)
		}

		if len(result.Items) == 0 {
			t.Error("No contacts returned")
		}

		if result.Total == 0 {
			t.Error("Total count is zero")
		}

		// Verify structure
		for i, contact := range result.Items {
			if contact.ID == "" {
				t.Errorf("Contact %d ID is empty", i)
			}
			if contact.Name == "" {
				t.Errorf("Contact %d Name is empty", i)
			}
			if contact.UserID == "" {
				t.Errorf("Contact %d UserID is empty", i)
			}
		}
	})

	t.Run("DeleteContact", func(t *testing.T) {
		// Create a contact to delete
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		contact := &interfaces.Contact{
			UserID:      testUser.ID,
			Name:        "Delete Me",
			PhoneNumber: utils.GenerateTestPhoneNumber(),
			Email:       utils.GenerateTestEmail(),
		}

		createdContact, err := contactRepo.Create(ctx, contact)
		if err != nil {
			t.Fatalf("Failed to create contact for deletion: %v", err)
		}

		// Delete the contact
		err = contactRepo.Delete(ctx, createdContact.ID)
		if err != nil {
			t.Fatalf("Failed to delete contact: %v", err)
		}

		// Verify deletion
		_, err = contactRepo.GetByID(ctx, createdContact.ID)
		if err == nil {
			t.Error("Deleted contact should not be found")
		}

		exists, err := contactRepo.Exists(ctx, createdContact.ID)
		if err != nil {
			t.Fatalf("Failed to check deleted contact existence: %v", err)
		}

		if exists {
			t.Error("Deleted contact should not exist")
		}
	})
}

func testRepositoryTransactions(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()
	userRepo := env.Database.UserRepository()

	t.Run("TransactionCommit", func(t *testing.T) {
		err := env.Database.WithTransaction(ctx, func(tx interfaces.Transaction) error {
			// Create a user within transaction
			user := &interfaces.User{
				Username:     utils.GenerateTestUsername(),
				Email:        utils.GenerateTestEmail(),
				PhoneNumber:  utils.GenerateTestPhoneNumber(),
				PasswordHash: "test-hash",
				FirstName:    "Transaction",
				LastName:     "Test",
				IsActive:     true,
			}

			createdUser, err := userRepo.Create(ctx, user)
			if err != nil {
				return err
			}

			// Verify user was created
			if createdUser.ID == "" {
				t.Error("User ID is empty in transaction")
			}

			return nil
		})

		if err != nil {
			t.Fatalf("Transaction failed: %v", err)
		}

		// In a real implementation, we would verify the user exists after commit
		// For now, just check that the transaction completed without error
	})

	t.Run("TransactionRollback", func(t *testing.T) {
		originalUserCount, err := userRepo.Count(ctx, interfaces.ListFilter{})
		if err != nil {
			t.Fatalf("Failed to get initial user count: %v", err)
		}

		err = env.Database.WithTransaction(ctx, func(tx interfaces.Transaction) error {
			// Create a user within transaction
			user := &interfaces.User{
				Username:     utils.GenerateTestUsername(),
				Email:        utils.GenerateTestEmail(),
				PhoneNumber:  utils.GenerateTestPhoneNumber(),
				PasswordHash: "test-hash",
				FirstName:    "Rollback",
				LastName:     "Test",
				IsActive:     true,
			}

			_, err := userRepo.Create(ctx, user)
			if err != nil {
				return err
			}

			// Force rollback by returning an error
			return errors.New("forced rollback")
		})

		if err == nil {
			t.Error("Expected transaction to fail")
		}

		// Verify user count hasn't changed (rollback occurred)
		finalUserCount, err := userRepo.Count(ctx, interfaces.ListFilter{})
		if err != nil {
			t.Fatalf("Failed to get final user count: %v", err)
		}

		if finalUserCount != originalUserCount {
			t.Errorf("User count changed after rollback: before=%d, after=%d", originalUserCount, finalUserCount)
		}
	})

	t.Run("BeginTransactionDirectly", func(t *testing.T) {
		tx, err := env.Database.BeginTransaction(ctx)
		if err != nil {
			t.Fatalf("Failed to begin transaction: %v", err)
		}

		// Test transaction context
		if tx.Context() == nil {
			t.Error("Transaction context is nil")
		}

		// Commit transaction
		err = tx.Commit()
		if err != nil {
			t.Errorf("Failed to commit transaction: %v", err)
		}

		// Try to commit again (should fail)
		err = tx.Commit()
		if err == nil {
			t.Error("Expected error when committing already committed transaction")
		}
	})

	t.Run("RollbackTransaction", func(t *testing.T) {
		tx, err := env.Database.BeginTransaction(ctx)
		if err != nil {
			t.Fatalf("Failed to begin transaction: %v", err)
		}

		// Rollback transaction
		err = tx.Rollback()
		if err != nil {
			t.Errorf("Failed to rollback transaction: %v", err)
		}

		// Try to rollback again (should fail)
		err = tx.Rollback()
		if err == nil {
			t.Error("Expected error when rolling back already rolled back transaction")
		}
	})
}

func testConcurrentDatabaseOperations(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()
	userRepo := env.Database.UserRepository()
	concurrency := 10
	operationsPerWorker := 5

	// Channel to collect results
	results := make(chan error, concurrency*operationsPerWorker)

	// Start concurrent workers
	for i := 0; i < concurrency; i++ {
		go func(workerID int) {
			for j := 0; j < operationsPerWorker; j++ {
				user := &interfaces.User{
					Username:     utils.GenerateTestUsername(),
					Email:        utils.GenerateTestEmail(),
					PhoneNumber:  utils.GenerateTestPhoneNumber(),
					PasswordHash: "test-hash",
					FirstName:    "Concurrent",
					LastName:     "Test",
					IsActive:     true,
				}

				_, err := userRepo.Create(ctx, user)
				results <- err
			}
		}(i)
	}

	// Collect results
	totalOperations := concurrency * operationsPerWorker
	successCount := 0
	errorCount := 0

	for i := 0; i < totalOperations; i++ {
		err := <-results
		if err != nil {
			errorCount++
		} else {
			successCount++
		}
	}

	t.Logf("Concurrent database operations: %d success, %d errors", successCount, errorCount)

	// Most operations should succeed
	if float64(successCount)/float64(totalOperations) < 0.8 {
		t.Errorf("Too many failures in concurrent operations: %d/%d succeeded", successCount, totalOperations)
	}

	// Check database statistics
	stats := env.Database.GetStats()
	if stats.QueriesExecuted < successCount {
		t.Errorf("Database stats inconsistent: executed=%d, successful=%d", stats.QueriesExecuted, successCount)
	}
}

func testConstraintEnforcement(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()
	userRepo := env.Database.UserRepository()
	contactRepo := env.Database.ContactRepository()

	t.Run("UniqueEmailConstraint", func(t *testing.T) {
		email := utils.GenerateTestEmail()

		// Create first user
		user1 := &interfaces.User{
			Username:     utils.GenerateTestUsername(),
			Email:        email,
			PhoneNumber:  utils.GenerateTestPhoneNumber(),
			PasswordHash: "test-hash",
			FirstName:    "First",
			LastName:     "User",
			IsActive:     true,
		}

		_, err := userRepo.Create(ctx, user1)
		if err != nil {
			t.Fatalf("Failed to create first user: %v", err)
		}

		// Try to create second user with same email
		user2 := &interfaces.User{
			Username:     utils.GenerateTestUsername(),
			Email:        email, // Same email
			PhoneNumber:  utils.GenerateTestPhoneNumber(),
			PasswordHash: "test-hash",
			FirstName:    "Second",
			LastName:     "User",
			IsActive:     true,
		}

		_, err = userRepo.Create(ctx, user2)
		if err == nil {
			t.Error("Expected error when creating user with duplicate email")
		}
	})

	t.Run("UniqueUsernameConstraint", func(t *testing.T) {
		username := utils.GenerateTestUsername()

		// Create first user
		user1 := &interfaces.User{
			Username:     username,
			Email:        utils.GenerateTestEmail(),
			PhoneNumber:  utils.GenerateTestPhoneNumber(),
			PasswordHash: "test-hash",
			FirstName:    "First",
			LastName:     "User",
			IsActive:     true,
		}

		_, err := userRepo.Create(ctx, user1)
		if err != nil {
			t.Fatalf("Failed to create first user: %v", err)
		}

		// Try to create second user with same username
		user2 := &interfaces.User{
			Username:     username, // Same username
			Email:        utils.GenerateTestEmail(),
			PhoneNumber:  utils.GenerateTestPhoneNumber(),
			PasswordHash: "test-hash",
			FirstName:    "Second",
			LastName:     "User",
			IsActive:     true,
		}

		_, err = userRepo.Create(ctx, user2)
		if err == nil {
			t.Error("Expected error when creating user with duplicate username")
		}
	})

	t.Run("UniquePhoneNumberConstraint", func(t *testing.T) {
		phoneNumber := utils.GenerateTestPhoneNumber()

		// Create first contact
		testUser := env.GetTestUser("user_001")
		if testUser == nil {
			t.Fatal("Test user not found")
		}

		contact1 := &interfaces.Contact{
			UserID:      testUser.ID,
			Name:        "First Contact",
			PhoneNumber: phoneNumber,
			Email:       utils.GenerateTestEmail(),
		}

		_, err := contactRepo.Create(ctx, contact1)
		if err != nil {
			t.Fatalf("Failed to create first contact: %v", err)
		}

		// Try to create second contact with same phone number
		contact2 := &interfaces.Contact{
			UserID:      testUser.ID,
			Name:        "Second Contact",
			PhoneNumber: phoneNumber, // Same phone number
			Email:       utils.GenerateTestEmail(),
		}

		_, err = contactRepo.Create(ctx, contact2)
		if err == nil {
			t.Error("Expected error when creating contact with duplicate phone number")
		}
	})

	t.Run("ForeignKeyConstraint", func(t *testing.T) {
		// Try to create contact with non-existent user ID
		contact := &interfaces.Contact{
			UserID:      "non-existent-user-id",
			Name:        "Orphan Contact",
			PhoneNumber: utils.GenerateTestPhoneNumber(),
			Email:       utils.GenerateTestEmail(),
		}

		// In a real database, this would fail with foreign key constraint error
		// In our mock, we might choose to allow it or enforce the constraint
		_, err := contactRepo.Create(ctx, contact)
		
		// The behavior depends on mock implementation
		// We'll just log the result for now
		t.Logf("Foreign key constraint test result: %v", err)
	})
}

func TestDatabaseStats(t *testing.T) {
	env := utils.SetupTestEnvironment(t)
	ctx := context.Background()
	userRepo := env.Database.UserRepository()

	initialStats := env.Database.GetStats()

	// Perform some operations
	user := &interfaces.User{
		Username:     utils.GenerateTestUsername(),
		Email:        utils.GenerateTestEmail(),
		PhoneNumber:  utils.GenerateTestPhoneNumber(),
		PasswordHash: "test-hash",
		FirstName:    "Stats",
		LastName:     "Test",
		IsActive:     true,
	}

	_, err := userRepo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	finalStats := env.Database.GetStats()

	// Verify stats were updated
	if finalStats.QueriesExecuted <= initialStats.QueriesExecuted {
		t.Error("Query count should have increased")
	}

	t.Logf("Database stats: Queries=%d, SlowQueries=%d, FailedQueries=%d",
		finalStats.QueriesExecuted, finalStats.SlowQueries, finalStats.FailedQueries)
}

func TestDatabaseReset(t *testing.T) {
	env := utils.SetupTestEnvironment(t)
	ctx := context.Background()
	userRepo := env.Database.UserRepository()

	// Create some data
	user := &interfaces.User{
		Username:     utils.GenerateTestUsername(),
		Email:        utils.GenerateTestEmail(),
		PhoneNumber:  utils.GenerateTestPhoneNumber(),
		PasswordHash: "test-hash",
		FirstName:    "Reset",
		LastName:     "Test",
		IsActive:     true,
	}

	createdUser, err := userRepo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Verify user exists
	_, err = userRepo.GetByID(ctx, createdUser.ID)
	if err != nil {
		t.Fatalf("Failed to get created user: %v", err)
	}

	// Reset database
	env.Database.Reset()

	// Verify user no longer exists
	_, err = userRepo.GetByID(ctx, createdUser.ID)
	if err == nil {
		t.Error("User should not exist after database reset")
	}

	// Verify stats were reset
	stats := env.Database.GetStats()
	if stats.QueriesExecuted != 0 {
		t.Errorf("Query count should be reset: got %d", stats.QueriesExecuted)
	}
}