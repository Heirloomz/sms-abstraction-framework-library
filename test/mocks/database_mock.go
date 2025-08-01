// Package mocks provides mock implementations for database testing.
// This mock enables comprehensive repository testing without real database dependencies.
package mocks

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

// MockDatabase provides a mock implementation of database operations for testing.
// It uses in-memory storage to simulate database behavior.
type MockDatabase struct {
	mu sync.RWMutex

	// In-memory storage
	contacts     map[string]*interfaces.Contact
	users        map[string]*interfaces.User
	schedules    map[string]*interfaces.Schedule
	executions   map[string]*interfaces.Execution
	messages     map[string]*interfaces.Message
	voiceAgents  map[string]*interfaces.VoiceAgent
	configs      map[string]*interfaces.Config

	// Indexes for efficient lookups
	usersByEmail    map[string]string
	usersByUsername map[string]string
	usersByPhone    map[string]string
	contactsByUser  map[string][]string
	contactsByPhone map[string]string
	messagesByUser  map[string][]string
	messagesByContact map[string][]string
	schedulesByUser map[string][]string
	executionsBySchedule map[string][]string
	voiceAgentsByUser map[string][]string
	voiceAgentsByContact map[string][]string

	// Configuration
	config MockDatabaseConfig

	// Statistics
	stats MockDatabaseStats

	// Transaction state
	transactions map[string]*MockTransaction
	nextTxID     int
}

// MockDatabaseConfig contains configuration for the mock database.
type MockDatabaseConfig struct {
	// EnableTransactions controls transaction support
	EnableTransactions bool

	// EnableConstraints controls foreign key constraints
	EnableConstraints bool

	// SlowQueryThreshold simulates slow queries
	SlowQueryThreshold time.Duration

	// FailureRate simulates random database failures
	FailureRate float64

	// MaxConnections limits concurrent operations
	MaxConnections int
}

// MockDatabaseStats tracks database operation statistics.
type MockDatabaseStats struct {
	QueriesExecuted   int
	SlowQueries      int
	FailedQueries    int
	TransactionsStarted int
	TransactionsCommitted int
	TransactionsRolledBack int
	ActiveConnections int
}

// MockTransaction represents a database transaction.
type MockTransaction struct {
	ID        string
	Ctx       context.Context
	StartTime time.Time
	Changes   map[string]interface{}
	Committed bool
	RolledBack bool
}

// NewMockDatabase creates a new mock database with default configuration.
func NewMockDatabase() *MockDatabase {
	return NewMockDatabaseWithConfig(DefaultMockDatabaseConfig())
}

// NewMockDatabaseWithConfig creates a mock database with custom configuration.
func NewMockDatabaseWithConfig(config MockDatabaseConfig) *MockDatabase {
	return &MockDatabase{
		contacts:     make(map[string]*interfaces.Contact),
		users:        make(map[string]*interfaces.User),
		schedules:    make(map[string]*interfaces.Schedule),
		executions:   make(map[string]*interfaces.Execution),
		messages:     make(map[string]*interfaces.Message),
		voiceAgents:  make(map[string]*interfaces.VoiceAgent),
		configs:      make(map[string]*interfaces.Config),
		
		usersByEmail:    make(map[string]string),
		usersByUsername: make(map[string]string),
		usersByPhone:    make(map[string]string),
		contactsByUser:  make(map[string][]string),
		contactsByPhone: make(map[string]string),
		messagesByUser:  make(map[string][]string),
		messagesByContact: make(map[string][]string),
		schedulesByUser: make(map[string][]string),
		executionsBySchedule: make(map[string][]string),
		voiceAgentsByUser: make(map[string][]string),
		voiceAgentsByContact: make(map[string][]string),
		
		config:       config,
		stats:        MockDatabaseStats{},
		transactions: make(map[string]*MockTransaction),
	}
}

// DefaultMockDatabaseConfig returns default configuration for testing.
func DefaultMockDatabaseConfig() MockDatabaseConfig {
	return MockDatabaseConfig{
		EnableTransactions: true,
		EnableConstraints:  true,
		SlowQueryThreshold: 100 * time.Millisecond,
		FailureRate:        0.01, // 1% failure rate
		MaxConnections:     10,
	}
}

// Repository implementations

// MockContactRepository implements ContactRepository interface.
type MockContactRepository struct {
	db *MockDatabase
}

func (m *MockDatabase) ContactRepository() interfaces.ContactRepository {
	return &MockContactRepository{db: m}
}

func (r *MockContactRepository) Create(ctx context.Context, entity *interfaces.Contact) (*interfaces.Contact, error) {
	return r.db.createContact(ctx, entity)
}

func (r *MockContactRepository) GetByID(ctx context.Context, id string) (*interfaces.Contact, error) {
	return r.db.getContactByID(ctx, id)
}

func (r *MockContactRepository) Update(ctx context.Context, entity *interfaces.Contact) (*interfaces.Contact, error) {
	return r.db.updateContact(ctx, entity)
}

func (r *MockContactRepository) Delete(ctx context.Context, id string) error {
	return r.db.deleteContact(ctx, id)
}

func (r *MockContactRepository) List(ctx context.Context, filter interfaces.ListFilter) (*interfaces.ListResult[interfaces.Contact], error) {
	return r.db.listContacts(ctx, filter)
}

func (r *MockContactRepository) Count(ctx context.Context, filter interfaces.ListFilter) (int64, error) {
	result, err := r.db.listContacts(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.Total, nil
}

func (r *MockContactRepository) Exists(ctx context.Context, id string) (bool, error) {
	_, err := r.db.getContactByID(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *MockContactRepository) Close() error {
	return nil
}

func (r *MockContactRepository) GetByUserID(ctx context.Context, userID string) ([]interfaces.Contact, error) {
	return r.db.getContactsByUserID(ctx, userID)
}

func (r *MockContactRepository) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*interfaces.Contact, error) {
	return r.db.getContactByPhoneNumber(ctx, phoneNumber)
}

func (r *MockContactRepository) Search(ctx context.Context, query interfaces.ContactSearchQuery) ([]interfaces.Contact, error) {
	return r.db.searchContacts(ctx, query)
}

func (r *MockContactRepository) UpdateLastContacted(ctx context.Context, contactID string, timestamp time.Time) error {
	return r.db.updateContactLastContacted(ctx, contactID, timestamp)
}

// MockUserRepository implements UserRepository interface.
type MockUserRepository struct {
	db *MockDatabase
}

func (m *MockDatabase) UserRepository() interfaces.UserRepository {
	return &MockUserRepository{db: m}
}

func (r *MockUserRepository) Create(ctx context.Context, entity *interfaces.User) (*interfaces.User, error) {
	return r.db.createUser(ctx, entity)
}

func (r *MockUserRepository) GetByID(ctx context.Context, id string) (*interfaces.User, error) {
	return r.db.getUserByID(ctx, id)
}

func (r *MockUserRepository) Update(ctx context.Context, entity *interfaces.User) (*interfaces.User, error) {
	return r.db.updateUser(ctx, entity)
}

func (r *MockUserRepository) Delete(ctx context.Context, id string) error {
	return r.db.deleteUser(ctx, id)
}

func (r *MockUserRepository) List(ctx context.Context, filter interfaces.ListFilter) (*interfaces.ListResult[interfaces.User], error) {
	return r.db.listUsers(ctx, filter)
}

func (r *MockUserRepository) Count(ctx context.Context, filter interfaces.ListFilter) (int64, error) {
	result, err := r.db.listUsers(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.Total, nil
}

func (r *MockUserRepository) Exists(ctx context.Context, id string) (bool, error) {
	_, err := r.db.getUserByID(ctx, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *MockUserRepository) Close() error {
	return nil
}

func (r *MockUserRepository) GetByUsername(ctx context.Context, username string) (*interfaces.User, error) {
	return r.db.getUserByUsername(ctx, username)
}

func (r *MockUserRepository) GetByEmail(ctx context.Context, email string) (*interfaces.User, error) {
	return r.db.getUserByEmail(ctx, email)
}

func (r *MockUserRepository) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*interfaces.User, error) {
	return r.db.getUserByPhoneNumber(ctx, phoneNumber)
}

func (r *MockUserRepository) UpdateLastLogin(ctx context.Context, userID string, timestamp time.Time) error {
	return r.db.updateUserLastLogin(ctx, userID, timestamp)
}

func (r *MockUserRepository) UpdatePassword(ctx context.Context, userID string, passwordHash string) error {
	return r.db.updateUserPassword(ctx, userID, passwordHash)
}

func (r *MockUserRepository) ActivateUser(ctx context.Context, userID string) error {
	return r.db.activateUser(ctx, userID)
}

func (r *MockUserRepository) DeactivateUser(ctx context.Context, userID string) error {
	return r.db.deactivateUser(ctx, userID)
}

// Database operation implementations

func (m *MockDatabase) simulateOperation(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.stats.QueriesExecuted++

	// Simulate connection limits
	if m.stats.ActiveConnections >= m.config.MaxConnections {
		return errors.New("connection pool exhausted")
	}

	// Simulate random failures
	if m.config.FailureRate > 0 && (float64(m.stats.QueriesExecuted%100)/100.0) < m.config.FailureRate {
		m.stats.FailedQueries++
		return errors.New("simulated database failure")
	}

	// Simulate slow queries
	if m.config.SlowQueryThreshold > 0 {
		time.Sleep(m.config.SlowQueryThreshold / 10) // 10% of threshold for mock
		m.stats.SlowQueries++
	}

	return nil
}

// Contact operations
func (m *MockDatabase) createContact(ctx context.Context, contact *interfaces.Contact) (*interfaces.Contact, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Generate ID if not provided
	if contact.ID == "" {
		contact.ID = fmt.Sprintf("contact_%d", time.Now().UnixNano())
	}

	// Check for duplicates if constraints enabled
	if m.config.EnableConstraints {
		if _, exists := m.contacts[contact.ID]; exists {
			return nil, fmt.Errorf("contact with ID %s already exists", contact.ID)
		}
		if contact.PhoneNumber != "" {
			if existingID, exists := m.contactsByPhone[contact.PhoneNumber]; exists {
				return nil, fmt.Errorf("contact with phone number %s already exists (ID: %s)", contact.PhoneNumber, existingID)
			}
		}
	}

	// Set timestamps
	now := time.Now()
	contact.CreatedAt = now
	contact.UpdatedAt = now

	// Store contact
	contactCopy := *contact
	m.contacts[contact.ID] = &contactCopy

	// Update indexes
	if contact.PhoneNumber != "" {
		m.contactsByPhone[contact.PhoneNumber] = contact.ID
	}
	m.contactsByUser[contact.UserID] = append(m.contactsByUser[contact.UserID], contact.ID)

	return &contactCopy, nil
}

func (m *MockDatabase) getContactByID(ctx context.Context, id string) (*interfaces.Contact, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	contact, exists := m.contacts[id]
	if !exists {
		return nil, fmt.Errorf("contact not found: %s", id)
	}

	contactCopy := *contact
	return &contactCopy, nil
}

func (m *MockDatabase) updateContact(ctx context.Context, contact *interfaces.Contact) (*interfaces.Contact, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	existing, exists := m.contacts[contact.ID]
	if !exists {
		return nil, fmt.Errorf("contact not found: %s", contact.ID)
	}

	// Update phone index if changed
	if existing.PhoneNumber != contact.PhoneNumber {
		if existing.PhoneNumber != "" {
			delete(m.contactsByPhone, existing.PhoneNumber)
		}
		if contact.PhoneNumber != "" {
			m.contactsByPhone[contact.PhoneNumber] = contact.ID
		}
	}

	// Update timestamps
	contact.CreatedAt = existing.CreatedAt
	contact.UpdatedAt = time.Now()

	// Store updated contact
	contactCopy := *contact
	m.contacts[contact.ID] = &contactCopy

	return &contactCopy, nil
}

func (m *MockDatabase) deleteContact(ctx context.Context, id string) error {
	if err := m.simulateOperation(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	contact, exists := m.contacts[id]
	if !exists {
		return fmt.Errorf("contact not found: %s", id)
	}

	// Remove from indexes
	if contact.PhoneNumber != "" {
		delete(m.contactsByPhone, contact.PhoneNumber)
	}

	// Remove from user's contact list
	userContacts := m.contactsByUser[contact.UserID]
	for i, contactID := range userContacts {
		if contactID == id {
			m.contactsByUser[contact.UserID] = append(userContacts[:i], userContacts[i+1:]...)
			break
		}
	}

	delete(m.contacts, id)
	return nil
}

func (m *MockDatabase) listContacts(ctx context.Context, filter interfaces.ListFilter) (*interfaces.ListResult[interfaces.Contact], error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Collect all contacts
	var allContacts []*interfaces.Contact
	for _, contact := range m.contacts {
		allContacts = append(allContacts, contact)
	}

	// Apply filters
	var filteredContacts []*interfaces.Contact
	for _, contact := range allContacts {
		if m.matchesContactFilter(contact, filter) {
			filteredContacts = append(filteredContacts, contact)
		}
	}

	// Sort results
	if filter.SortBy != nil {
		m.sortContacts(filteredContacts, *filter.SortBy, filter.SortOrder)
	}

	// Apply pagination
	total := int64(len(filteredContacts))
	offset := 0
	if filter.Offset != nil {
		offset = *filter.Offset
	}

	limit := 50 // Default
	if filter.Limit != nil {
		limit = *filter.Limit
	}

	end := offset + limit
	if end > len(filteredContacts) {
		end = len(filteredContacts)
	}

	var paginatedContacts []interfaces.Contact
	if offset < len(filteredContacts) {
		for _, contact := range filteredContacts[offset:end] {
			paginatedContacts = append(paginatedContacts, *contact)
		}
	}

	hasMore := end < len(filteredContacts)
	var nextOffset *int
	if hasMore {
		nextOffset = &end
	}

	return &interfaces.ListResult[interfaces.Contact]{
		Items:      paginatedContacts,
		Total:      total,
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}, nil
}

func (m *MockDatabase) getContactsByUserID(ctx context.Context, userID string) ([]interfaces.Contact, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	contactIDs := m.contactsByUser[userID]
	contacts := make([]interfaces.Contact, 0, len(contactIDs))

	for _, id := range contactIDs {
		if contact, exists := m.contacts[id]; exists {
			contacts = append(contacts, *contact)
		}
	}

	return contacts, nil
}

func (m *MockDatabase) getContactByPhoneNumber(ctx context.Context, phoneNumber string) (*interfaces.Contact, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	contactID, exists := m.contactsByPhone[phoneNumber]
	if !exists {
		return nil, fmt.Errorf("contact not found with phone number: %s", phoneNumber)
	}

	contact := m.contacts[contactID]
	contactCopy := *contact
	return &contactCopy, nil
}

func (m *MockDatabase) searchContacts(ctx context.Context, query interfaces.ContactSearchQuery) ([]interfaces.Contact, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []interfaces.Contact
	searchTerm := strings.ToLower(query.Query)

	for _, contact := range m.contacts {
		// Apply user filter if specified
		if query.UserID != nil && contact.UserID != *query.UserID {
			continue
		}

		// Search in specified fields or all fields
		fields := query.Fields
		if len(fields) == 0 {
			fields = []string{"name", "phone_number", "email", "notes"}
		}

		matched := false
		for _, field := range fields {
			var fieldValue string
			switch field {
			case "name":
				fieldValue = strings.ToLower(contact.Name)
			case "phone_number":
				fieldValue = strings.ToLower(contact.PhoneNumber)
			case "email":
				fieldValue = strings.ToLower(contact.Email)
			case "notes":
				fieldValue = strings.ToLower(contact.Notes)
			case "relationship":
				fieldValue = strings.ToLower(contact.Relationship)
			}

			if strings.Contains(fieldValue, searchTerm) {
				matched = true
				break
			}
		}

		if matched {
			results = append(results, *contact)
		}

		// Apply limit
		if query.Limit != nil && len(results) >= *query.Limit {
			break
		}
	}

	return results, nil
}

func (m *MockDatabase) updateContactLastContacted(ctx context.Context, contactID string, timestamp time.Time) error {
	if err := m.simulateOperation(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	contact, exists := m.contacts[contactID]
	if !exists {
		return fmt.Errorf("contact not found: %s", contactID)
	}

	contact.LastContacted = &timestamp
	contact.UpdatedAt = time.Now()

	return nil
}

// User operations
func (m *MockDatabase) createUser(ctx context.Context, user *interfaces.User) (*interfaces.User, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Generate ID if not provided
	if user.ID == "" {
		user.ID = fmt.Sprintf("user_%d", time.Now().UnixNano())
	}

	// Check for duplicates if constraints enabled
	if m.config.EnableConstraints {
		if _, exists := m.users[user.ID]; exists {
			return nil, fmt.Errorf("user with ID %s already exists", user.ID)
		}
		if user.Email != "" {
			if _, exists := m.usersByEmail[user.Email]; exists {
				return nil, fmt.Errorf("user with email %s already exists", user.Email)
			}
		}
		if user.Username != "" {
			if _, exists := m.usersByUsername[user.Username]; exists {
				return nil, fmt.Errorf("user with username %s already exists", user.Username)
			}
		}
		if user.PhoneNumber != "" {
			if _, exists := m.usersByPhone[user.PhoneNumber]; exists {
				return nil, fmt.Errorf("user with phone number %s already exists", user.PhoneNumber)
			}
		}
	}

	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Store user
	userCopy := *user
	m.users[user.ID] = &userCopy

	// Update indexes
	if user.Email != "" {
		m.usersByEmail[user.Email] = user.ID
	}
	if user.Username != "" {
		m.usersByUsername[user.Username] = user.ID
	}
	if user.PhoneNumber != "" {
		m.usersByPhone[user.PhoneNumber] = user.ID
	}

	return &userCopy, nil
}

func (m *MockDatabase) getUserByID(ctx context.Context, id string) (*interfaces.User, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	user, exists := m.users[id]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", id)
	}

	userCopy := *user
	return &userCopy, nil
}

func (m *MockDatabase) getUserByEmail(ctx context.Context, email string) (*interfaces.User, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	userID, exists := m.usersByEmail[email]
	if !exists {
		return nil, fmt.Errorf("user not found with email: %s", email)
	}

	user := m.users[userID]
	userCopy := *user
	return &userCopy, nil
}

func (m *MockDatabase) getUserByUsername(ctx context.Context, username string) (*interfaces.User, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	userID, exists := m.usersByUsername[username]
	if !exists {
		return nil, fmt.Errorf("user not found with username: %s", username)
	}

	user := m.users[userID]
	userCopy := *user
	return &userCopy, nil
}

func (m *MockDatabase) getUserByPhoneNumber(ctx context.Context, phoneNumber string) (*interfaces.User, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	userID, exists := m.usersByPhone[phoneNumber]
	if !exists {
		return nil, fmt.Errorf("user not found with phone number: %s", phoneNumber)
	}

	user := m.users[userID]
	userCopy := *user
	return &userCopy, nil
}

func (m *MockDatabase) updateUser(ctx context.Context, user *interfaces.User) (*interfaces.User, error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	existing, exists := m.users[user.ID]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", user.ID)
	}

	// Update indexes if values changed
	if existing.Email != user.Email {
		if existing.Email != "" {
			delete(m.usersByEmail, existing.Email)
		}
		if user.Email != "" {
			m.usersByEmail[user.Email] = user.ID
		}
	}

	if existing.Username != user.Username {
		if existing.Username != "" {
			delete(m.usersByUsername, existing.Username)
		}
		if user.Username != "" {
			m.usersByUsername[user.Username] = user.ID
		}
	}

	if existing.PhoneNumber != user.PhoneNumber {
		if existing.PhoneNumber != "" {
			delete(m.usersByPhone, existing.PhoneNumber)
		}
		if user.PhoneNumber != "" {
			m.usersByPhone[user.PhoneNumber] = user.ID
		}
	}

	// Update timestamps
	user.CreatedAt = existing.CreatedAt
	user.UpdatedAt = time.Now()

	// Store updated user
	userCopy := *user
	m.users[user.ID] = &userCopy

	return &userCopy, nil
}

func (m *MockDatabase) deleteUser(ctx context.Context, id string) error {
	if err := m.simulateOperation(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	user, exists := m.users[id]
	if !exists {
		return fmt.Errorf("user not found: %s", id)
	}

	// Remove from indexes
	if user.Email != "" {
		delete(m.usersByEmail, user.Email)
	}
	if user.Username != "" {
		delete(m.usersByUsername, user.Username)
	}
	if user.PhoneNumber != "" {
		delete(m.usersByPhone, user.PhoneNumber)
	}

	delete(m.users, id)
	return nil
}

func (m *MockDatabase) listUsers(ctx context.Context, filter interfaces.ListFilter) (*interfaces.ListResult[interfaces.User], error) {
	if err := m.simulateOperation(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Collect all users
	var allUsers []*interfaces.User
	for _, user := range m.users {
		allUsers = append(allUsers, user)
	}

	// Apply filters
	var filteredUsers []*interfaces.User
	for _, user := range allUsers {
		if m.matchesUserFilter(user, filter) {
			filteredUsers = append(filteredUsers, user)
		}
	}

	// Sort and paginate (similar to contacts)
	total := int64(len(filteredUsers))
	offset := 0
	if filter.Offset != nil {
		offset = *filter.Offset
	}

	limit := 50
	if filter.Limit != nil {
		limit = *filter.Limit
	}

	end := offset + limit
	if end > len(filteredUsers) {
		end = len(filteredUsers)
	}

	var paginatedUsers []interfaces.User
	if offset < len(filteredUsers) {
		for _, user := range filteredUsers[offset:end] {
			paginatedUsers = append(paginatedUsers, *user)
		}
	}

	hasMore := end < len(filteredUsers)
	var nextOffset *int
	if hasMore {
		nextOffset = &end
	}

	return &interfaces.ListResult[interfaces.User]{
		Items:      paginatedUsers,
		Total:      total,
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}, nil
}

func (m *MockDatabase) updateUserLastLogin(ctx context.Context, userID string, timestamp time.Time) error {
	if err := m.simulateOperation(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	user, exists := m.users[userID]
	if !exists {
		return fmt.Errorf("user not found: %s", userID)
	}

	user.LastLogin = &timestamp
	user.UpdatedAt = time.Now()

	return nil
}

func (m *MockDatabase) updateUserPassword(ctx context.Context, userID string, passwordHash string) error {
	if err := m.simulateOperation(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	user, exists := m.users[userID]
	if !exists {
		return fmt.Errorf("user not found: %s", userID)
	}

	user.PasswordHash = passwordHash
	user.UpdatedAt = time.Now()

	return nil
}

func (m *MockDatabase) activateUser(ctx context.Context, userID string) error {
	if err := m.simulateOperation(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	user, exists := m.users[userID]
	if !exists {
		return fmt.Errorf("user not found: %s", userID)
	}

	user.IsActive = true
	user.UpdatedAt = time.Now()

	return nil
}

func (m *MockDatabase) deactivateUser(ctx context.Context, userID string) error {
	if err := m.simulateOperation(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	user, exists := m.users[userID]
	if !exists {
		return fmt.Errorf("user not found: %s", userID)
	}

	user.IsActive = false
	user.UpdatedAt = time.Now()

	return nil
}

// Helper methods
func (m *MockDatabase) matchesContactFilter(contact *interfaces.Contact, filter interfaces.ListFilter) bool {
	// Date filters
	if filter.StartDate != nil && contact.CreatedAt.Before(*filter.StartDate) {
		return false
	}
	if filter.EndDate != nil && contact.CreatedAt.After(*filter.EndDate) {
		return false
	}

	// Additional filters from Filters map
	if filter.Filters != nil {
		if userID, ok := filter.Filters["user_id"].(string); ok && contact.UserID != userID {
			return false
		}
	}

	return true
}

func (m *MockDatabase) matchesUserFilter(user *interfaces.User, filter interfaces.ListFilter) bool {
	// Date filters
	if filter.StartDate != nil && user.CreatedAt.Before(*filter.StartDate) {
		return false
	}
	if filter.EndDate != nil && user.CreatedAt.After(*filter.EndDate) {
		return false
	}

	// Additional filters from Filters map
	if filter.Filters != nil {
		if isActive, ok := filter.Filters["is_active"].(bool); ok && user.IsActive != isActive {
			return false
		}
	}

	return true
}

func (m *MockDatabase) sortContacts(contacts []*interfaces.Contact, sortBy string, sortOrder *string) {
	ascending := true
	if sortOrder != nil && strings.ToLower(*sortOrder) == "desc" {
		ascending = false
	}

	sort.Slice(contacts, func(i, j int) bool {
		var result bool
		switch sortBy {
		case "name":
			result = contacts[i].Name < contacts[j].Name
		case "created_at":
			result = contacts[i].CreatedAt.Before(contacts[j].CreatedAt)
		case "updated_at":
			result = contacts[i].UpdatedAt.Before(contacts[j].UpdatedAt)
		case "phone_number":
			result = contacts[i].PhoneNumber < contacts[j].PhoneNumber
		default:
			result = contacts[i].CreatedAt.Before(contacts[j].CreatedAt)
		}

		if !ascending {
			result = !result
		}
		return result
	})
}

// Transaction support
func (m *MockDatabase) BeginTransaction(ctx context.Context) (interfaces.Transaction, error) {
	if !m.config.EnableTransactions {
		return nil, errors.New("transactions not enabled")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.nextTxID++
	txID := fmt.Sprintf("tx_%d", m.nextTxID)

	tx := &MockTransaction{
		ID:        txID,
		Ctx:       ctx,
		StartTime: time.Now(),
		Changes:   make(map[string]interface{}),
	}

	m.transactions[txID] = tx
	m.stats.TransactionsStarted++

	return tx, nil
}

func (m *MockDatabase) WithTransaction(ctx context.Context, fn func(tx interfaces.Transaction) error) error {
	tx, err := m.BeginTransaction(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if !tx.(*MockTransaction).Committed && !tx.(*MockTransaction).RolledBack {
			tx.Rollback()
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// MockTransaction implementation
func (tx *MockTransaction) Commit() error {
	if tx.Committed {
		return errors.New("transaction already committed")
	}
	if tx.RolledBack {
		return errors.New("transaction already rolled back")
	}

	tx.Committed = true
	// In a real implementation, we'd apply the changes here
	return nil
}

func (tx *MockTransaction) Rollback() error {
	if tx.Committed {
		return errors.New("transaction already committed")
	}
	if tx.RolledBack {
		return errors.New("transaction already rolled back")
	}

	tx.RolledBack = true
	// In a real implementation, we'd revert the changes here
	return nil
}

func (tx *MockTransaction) Context() context.Context {
	return tx.Ctx
}

func (tx *MockTransaction) GetRepository(repoType string) (interface{}, error) {
	// Return mock repositories bound to this transaction
	// In a real implementation, these would operate within the transaction context
	return nil, errors.New("transaction-bound repositories not implemented in mock")
}

// Statistics and utilities
func (m *MockDatabase) GetStats() MockDatabaseStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *MockDatabase) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Clear all data
	m.contacts = make(map[string]*interfaces.Contact)
	m.users = make(map[string]*interfaces.User)
	m.schedules = make(map[string]*interfaces.Schedule)
	m.executions = make(map[string]*interfaces.Execution)
	m.messages = make(map[string]*interfaces.Message)
	m.voiceAgents = make(map[string]*interfaces.VoiceAgent)
	m.configs = make(map[string]*interfaces.Config)

	// Clear indexes
	m.usersByEmail = make(map[string]string)
	m.usersByUsername = make(map[string]string)
	m.usersByPhone = make(map[string]string)
	m.contactsByUser = make(map[string][]string)
	m.contactsByPhone = make(map[string]string)
	m.messagesByUser = make(map[string][]string)
	m.messagesByContact = make(map[string][]string)
	m.schedulesByUser = make(map[string][]string)
	m.executionsBySchedule = make(map[string][]string)
	m.voiceAgentsByUser = make(map[string][]string)
	m.voiceAgentsByContact = make(map[string][]string)

	// Reset statistics
	m.stats = MockDatabaseStats{}
	m.transactions = make(map[string]*MockTransaction)
}