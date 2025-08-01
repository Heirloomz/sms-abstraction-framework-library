// Package utils provides common testing utilities and setup functions for the SMS reminder system tests.
// These helpers reduce boilerplate code and ensure consistent test environments across all test suites.
package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
	"github.com/Heirloomz/sms-abstraction-framework-library/test/mocks"
)

// TestEnvironment provides a complete test environment with all necessary mocks and utilities.
type TestEnvironment struct {
	// Mock providers
	SMSProvider   *mocks.MockSMSProvider
	VoiceProvider *mocks.MockVoiceProvider
	Database      *mocks.MockDatabase

	// Test data
	TestData *TestData

	// Configuration
	Config TestConfig

	// Cleanup functions
	cleanupFuncs []func()
}

// TestData holds structured test data loaded from fixtures.
type TestData struct {
	Users        []interfaces.User          `json:"users"`
	Contacts     []interfaces.Contact       `json:"contacts"`
	Schedules    []interfaces.Schedule      `json:"schedules"`
	VoiceAgents  []interfaces.VoiceAgent    `json:"voice_agents"`
	Messages     []interfaces.Message       `json:"messages"`
	Executions   []interfaces.Execution     `json:"executions"`
	Configs      []interfaces.Config        `json:"configs"`
	TestScenarios TestScenarios             `json:"test_scenarios"`
}

// TestScenarios contains scenario-specific test data.
type TestScenarios struct {
	SMSCompliance    SMSComplianceScenarios    `json:"sms_compliance"`
	VoiceCallScenarios VoiceCallScenarios      `json:"voice_call_scenarios"`
	LoadTesting      LoadTestingScenarios      `json:"load_testing"`
	SecurityTesting  SecurityTestingScenarios  `json:"security_testing"`
}

// SMSComplianceScenarios contains SMS compliance test data.
type SMSComplianceScenarios struct {
	OptOutKeywords   []string                        `json:"opt_out_keywords"`
	OptInKeywords    []string                        `json:"opt_in_keywords"`
	TestPhoneNumbers map[string]SMSTestPhoneNumber   `json:"test_phone_numbers"`
}

// SMSTestPhoneNumber represents a test phone number with specific behavior.
type SMSTestPhoneNumber struct {
	Name          string `json:"name"`
	Behavior      string `json:"behavior"`
	ConsentStatus string `json:"consent_status"`
}

// VoiceCallScenarios contains voice call test data.
type VoiceCallScenarios struct {
	TestPhoneNumbers map[string]VoiceTestPhoneNumber `json:"test_phone_numbers"`
}

// VoiceTestPhoneNumber represents a test phone number for voice calls.
type VoiceTestPhoneNumber struct {
	Name             string `json:"name"`
	Behavior         string `json:"behavior"`
	ExpectedDuration *int   `json:"expected_duration,omitempty"`
}

// LoadTestingScenarios contains load testing configurations.
type LoadTestingScenarios struct {
	SMSLoadProfiles   []LoadProfile `json:"sms_load_profiles"`
	VoiceLoadProfiles []LoadProfile `json:"voice_load_profiles"`
}

// LoadProfile defines a load testing profile.
type LoadProfile struct {
	Name               string `json:"name"`
	MessagesPerMinute  *int   `json:"messages_per_minute,omitempty"`
	CallsPerMinute     *int   `json:"calls_per_minute,omitempty"`
	DurationMinutes    int    `json:"duration_minutes"`
	ConcurrentUsers    *int   `json:"concurrent_users,omitempty"`
	ConcurrentCalls    *int   `json:"concurrent_calls,omitempty"`
}

// SecurityTestingScenarios contains security test data.
type SecurityTestingScenarios struct {
	InjectionTestInputs    []string                    `json:"injection_test_inputs"`
	PhoneNumberTestCases   []PhoneNumberTestCase       `json:"phone_number_test_cases"`
}

// PhoneNumberTestCase represents a phone number validation test case.
type PhoneNumberTestCase struct {
	Input       string `json:"input"`
	Expected    string `json:"expected"`
	Description string `json:"description"`
}

// TestConfig contains configuration for test environment.
type TestConfig struct {
	// Database configuration
	EnableTransactions bool
	EnableConstraints  bool
	
	// SMS provider configuration
	SMSFailureRate      float64
	SMSAutoDelivery     bool
	SMSDeliveryInterval time.Duration
	
	// Voice provider configuration
	VoiceFailureRate      float64
	VoiceAutoProgress     bool
	VoiceProgressInterval time.Duration
	
	// Test execution configuration
	TestTimeout       time.Duration
	SlowTestThreshold time.Duration
	
	// Cleanup configuration
	AutoCleanup bool
}

// DefaultTestConfig returns a default test configuration.
func DefaultTestConfig() TestConfig {
	return TestConfig{
		EnableTransactions:    true,
		EnableConstraints:     true,
		SMSFailureRate:        0.01, // 1% failure rate for testing
		SMSAutoDelivery:       true,
		SMSDeliveryInterval:   1 * time.Second,
		VoiceFailureRate:      0.01,
		VoiceAutoProgress:     true,
		VoiceProgressInterval: 2 * time.Second,
		TestTimeout:           30 * time.Second,
		SlowTestThreshold:     5 * time.Second,
		AutoCleanup:           true,
	}
}

// SetupTestEnvironment creates a complete test environment with mocks and test data.
func SetupTestEnvironment(t *testing.T) *TestEnvironment {
	return SetupTestEnvironmentWithConfig(t, DefaultTestConfig())
}

// SetupTestEnvironmentWithConfig creates a test environment with custom configuration.
func SetupTestEnvironmentWithConfig(t *testing.T, config TestConfig) *TestEnvironment {
	env := &TestEnvironment{
		Config:       config,
		cleanupFuncs: make([]func(), 0),
	}

	// Load test data
	testData, err := LoadTestData()
	if err != nil {
		t.Fatalf("Failed to load test data: %v", err)
	}
	env.TestData = testData

	// Setup mock SMS provider
	smsConfig := mocks.MockSMSConfig{
		ProviderName:     "TestSMS",
		FailureRate:      config.SMSFailureRate,
		DelayRange:       [2]int{1, 3},
		SupportedRegions: []string{"US", "CA", "GB"},
		AutoDelivery:     config.SMSAutoDelivery,
		DeliveryInterval: config.SMSDeliveryInterval,
		TestPhoneNumbers: make(map[string]mocks.MockBehavior),
	}

	// Configure test phone numbers for SMS compliance testing
	for phone, testPhone := range testData.TestScenarios.SMSCompliance.TestPhoneNumbers {
		behavior := mocks.MockBehavior{
			AlwaysFail: testPhone.Behavior == "always_fail",
		}
		smsConfig.TestPhoneNumbers[phone] = behavior
	}

	env.SMSProvider = mocks.NewMockSMSProviderWithConfig(smsConfig)

	// Setup mock voice provider
	voiceConfig := mocks.MockVoiceConfig{
		ProviderName:      "TestVoice",
		FailureRate:       config.VoiceFailureRate,
		CallDurationRange: [2]int{30, 180},
		SupportedRegions:  []string{"US", "CA", "GB"},
		AutoProgress:      config.VoiceAutoProgress,
		ProgressInterval:  config.VoiceProgressInterval,
		RecordingEnabled:  true,
		TranscriptionEnabled: true,
		TestPhoneNumbers:  make(map[string]mocks.MockCallBehavior),
	}

	// Configure test phone numbers for voice call testing
	for phone, testPhone := range testData.TestScenarios.VoiceCallScenarios.TestPhoneNumbers {
		behavior := mocks.MockCallBehavior{
			AlwaysFail: testPhone.Behavior == "always_fail",
			AlwaysBusy: testPhone.Behavior == "busy",
			NoAnswer:   testPhone.Behavior == "no_answer",
		}
		if testPhone.ExpectedDuration != nil {
			duration := time.Duration(*testPhone.ExpectedDuration) * time.Second
			behavior.CustomDuration = &duration
		}
		voiceConfig.TestPhoneNumbers[phone] = behavior
	}

	env.VoiceProvider = mocks.NewMockVoiceProviderWithConfig(voiceConfig)

	// Setup mock database
	dbConfig := mocks.MockDatabaseConfig{
		EnableTransactions: config.EnableTransactions,
		EnableConstraints:  config.EnableConstraints,
		SlowQueryThreshold: config.SlowTestThreshold,
		FailureRate:        0.0, // No random failures in database for tests
		MaxConnections:     10,
	}

	env.Database = mocks.NewMockDatabaseWithConfig(dbConfig)

	// Load test data into database
	if err := env.LoadTestDataIntoDatabase(); err != nil {
		t.Fatalf("Failed to load test data into database: %v", err)
	}

	// Register cleanup function
	if config.AutoCleanup {
		env.RegisterCleanup(func() {
			env.SMSProvider.Close()
			env.VoiceProvider.Close()
			env.Database.Reset()
		})

		t.Cleanup(env.Cleanup)
	}

	return env
}

// LoadTestData loads test data from the fixtures file.
func LoadTestData() (*TestData, error) {
	// Get the project root directory
	projectRoot, err := findProjectRoot()
	if err != nil {
		return nil, fmt.Errorf("failed to find project root: %w", err)
	}

	// Load test data file
	testDataPath := filepath.Join(projectRoot, "test", "fixtures", "test_data.json")
	data, err := ioutil.ReadFile(testDataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read test data file: %w", err)
	}

	var testData TestData
	if err := json.Unmarshal(data, &testData); err != nil {
		return nil, fmt.Errorf("failed to parse test data: %w", err)
	}

	return &testData, nil
}

// LoadTestDataIntoDatabase loads test data into the mock database.
func (env *TestEnvironment) LoadTestDataIntoDatabase() error {
	ctx := context.Background()

	// Load users
	userRepo := env.Database.UserRepository()
	for _, user := range env.TestData.Users {
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()
		_, err := userRepo.Create(ctx, &user)
		if err != nil {
			return fmt.Errorf("failed to create user %s: %w", user.ID, err)
		}
	}

	// Load contacts
	contactRepo := env.Database.ContactRepository()
	for _, contact := range env.TestData.Contacts {
		contact.CreatedAt = time.Now()
		contact.UpdatedAt = time.Now()
		_, err := contactRepo.Create(ctx, &contact)
		if err != nil {
			return fmt.Errorf("failed to create contact %s: %w", contact.ID, err)
		}
	}

	return nil
}

// RegisterCleanup registers a cleanup function to be called when the test ends.
func (env *TestEnvironment) RegisterCleanup(fn func()) {
	env.cleanupFuncs = append(env.cleanupFuncs, fn)
}

// Cleanup executes all registered cleanup functions.
func (env *TestEnvironment) Cleanup() {
	for _, cleanup := range env.cleanupFuncs {
		cleanup()
	}
}

// GetTestUser returns a test user by ID.
func (env *TestEnvironment) GetTestUser(userID string) *interfaces.User {
	for _, user := range env.TestData.Users {
		if user.ID == userID {
			userCopy := user
			return &userCopy
		}
	}
	return nil
}

// GetTestContact returns a test contact by ID.
func (env *TestEnvironment) GetTestContact(contactID string) *interfaces.Contact {
	for _, contact := range env.TestData.Contacts {
		if contact.ID == contactID {
			contactCopy := contact
			return &contactCopy
		}
	}
	return nil
}

// GetTestSchedule returns a test schedule by ID.
func (env *TestEnvironment) GetTestSchedule(scheduleID string) *interfaces.Schedule {
	for _, schedule := range env.TestData.Schedules {
		if schedule.ID == scheduleID {
			scheduleCopy := schedule
			return &scheduleCopy
		}
	}
	return nil
}

// GetTestVoiceAgent returns a test voice agent by ID.
func (env *TestEnvironment) GetTestVoiceAgent(agentID string) *interfaces.VoiceAgent {
	for _, agent := range env.TestData.VoiceAgents {
		if agent.ID == agentID {
			agentCopy := agent
			return &agentCopy
		}
	}
	return nil
}

// CreateTestSMSRequest creates a test SMS request with default values.
func CreateTestSMSRequest(to, from, body string) interfaces.SMSRequest {
	return interfaces.SMSRequest{
		To:          to,
		From:        from,
		Body:        body,
		MessageType: interfaces.MessageTypeSMS,
		Priority:    interfaces.MessagePriorityNormal,
		Metadata: map[string]interface{}{
			"test": true,
		},
	}
}

// CreateTestVoiceCallRequest creates a test voice call request with default values.
func CreateTestVoiceCallRequest(to, from string) interfaces.VoiceCallRequest {
	return interfaces.VoiceCallRequest{
		To:       to,
		From:     from,
		CallType: interfaces.CallTypeOutbound,
		Assistant: &interfaces.VoiceAssistant{
			Name:  "Test Assistant",
			Model: "mock-model",
			Voice: &interfaces.VoiceConfig{
				Provider: "mock",
				VoiceID:  "mock-voice-1",
			},
			SystemPrompt: "You are a test assistant.",
		},
		Record:     true,
		Transcribe: true,
		Metadata: map[string]interface{}{
			"test": true,
		},
	}
}

// WaitForSMSDelivery waits for an SMS to be delivered or failed.
func (env *TestEnvironment) WaitForSMSDelivery(messageID string, timeout time.Duration) (*interfaces.SMSStatus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timeout waiting for SMS delivery")
		case <-ticker.C:
			status, err := env.SMSProvider.GetStatus(ctx, messageID)
			if err != nil {
				return nil, err
			}
			if status.Status.IsTerminal() {
				return status, nil
			}
		}
	}
}

// WaitForCallCompletion waits for a voice call to complete or fail.
func (env *TestEnvironment) WaitForCallCompletion(callID string, timeout time.Duration) (*interfaces.VoiceCallInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timeout waiting for call completion")
		case <-ticker.C:
			callInfo, err := env.VoiceProvider.GetCall(ctx, callID)
			if err != nil {
				return nil, err
			}
			if callInfo.Status.IsTerminal() {
				return callInfo, nil
			}
		}
	}
}

// AssertSMSDelivered asserts that an SMS was delivered successfully.
func (env *TestEnvironment) AssertSMSDelivered(t *testing.T, messageID string) {
	status, err := env.WaitForSMSDelivery(messageID, 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to wait for SMS delivery: %v", err)
	}

	if !status.Status.IsSuccess() {
		t.Errorf("Expected SMS to be delivered, got status: %s", status.Status)
		if status.ErrorMessage != nil {
			t.Errorf("Error message: %s", *status.ErrorMessage)
		}
	}
}

// AssertCallCompleted asserts that a voice call completed successfully.
func (env *TestEnvironment) AssertCallCompleted(t *testing.T, callID string) {
	callInfo, err := env.WaitForCallCompletion(callID, 30*time.Second)
	if err != nil {
		t.Fatalf("Failed to wait for call completion: %v", err)
	}

	if callInfo.Status != interfaces.CallStatusCompleted {
		t.Errorf("Expected call to be completed, got status: %s", callInfo.Status)
	}
}

// AssertSMSFailed asserts that an SMS failed to deliver.
func (env *TestEnvironment) AssertSMSFailed(t *testing.T, messageID string) {
	status, err := env.WaitForSMSDelivery(messageID, 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to wait for SMS delivery: %v", err)
	}

	if !status.Status.IsError() {
		t.Errorf("Expected SMS to fail, got status: %s", status.Status)
	}
}

// AssertCallFailed asserts that a voice call failed.
func (env *TestEnvironment) AssertCallFailed(t *testing.T, callID string) {
	callInfo, err := env.WaitForCallCompletion(callID, 30*time.Second)
	if err != nil {
		t.Fatalf("Failed to wait for call completion: %v", err)
	}

	if callInfo.Status != interfaces.CallStatusFailed {
		t.Errorf("Expected call to fail, got status: %s", callInfo.Status)
	}
}

// GenerateTestPhoneNumber generates a unique test phone number.
func GenerateTestPhoneNumber() string {
	return fmt.Sprintf("+1555%07d", time.Now().UnixNano()%10000000)
}

// GenerateTestEmail generates a unique test email address.
func GenerateTestEmail() string {
	return fmt.Sprintf("test%d@example.com", time.Now().UnixNano())
}

// GenerateTestUsername generates a unique test username.
func GenerateTestUsername() string {
	return fmt.Sprintf("testuser%d", time.Now().UnixNano())
}

// CreateTestContext creates a test context with timeout.
func CreateTestContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

// CreateTestContextWithDeadline creates a test context with deadline.
func CreateTestContextWithDeadline(deadline time.Time) (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), deadline)
}

// findProjectRoot finds the project root directory by looking for go.mod.
func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached the filesystem root
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("could not find project root (go.mod not found)")
}

// Performance testing utilities

// BenchmarkConfig contains configuration for benchmark tests.
type BenchmarkConfig struct {
	// Number of operations to perform
	Operations int
	
	// Number of concurrent workers
	Concurrency int
	
	// Duration to run the benchmark
	Duration time.Duration
	
	// Ramp-up time before starting measurements
	RampUp time.Duration
}

// RunLoadTest runs a load test with the specified configuration.
func (env *TestEnvironment) RunLoadTest(t *testing.T, config BenchmarkConfig, operation func() error) *LoadTestResults {
	results := &LoadTestResults{
		StartTime:    time.Now(),
		Operations:   config.Operations,
		Concurrency:  config.Concurrency,
		Errors:       make([]error, 0),
		Durations:    make([]time.Duration, 0),
	}

	// Channel for coordinating workers
	work := make(chan struct{}, config.Operations)
	done := make(chan LoadTestResult, config.Operations)

	// Fill work channel
	for i := 0; i < config.Operations; i++ {
		work <- struct{}{}
	}
	close(work)

	// Start workers
	for i := 0; i < config.Concurrency; i++ {
		go func() {
			for range work {
				start := time.Now()
				err := operation()
				duration := time.Since(start)
				
				done <- LoadTestResult{
					Duration: duration,
					Error:    err,
				}
			}
		}()
	}

	// Collect results
	for i := 0; i < config.Operations; i++ {
		result := <-done
		results.Durations = append(results.Durations, result.Duration)
		if result.Error != nil {
			results.Errors = append(results.Errors, result.Error)
		}
	}

	results.EndTime = time.Now()
	results.TotalDuration = results.EndTime.Sub(results.StartTime)

	// Calculate statistics
	results.calculateStatistics()

	return results
}

// LoadTestResult represents the result of a single operation in a load test.
type LoadTestResult struct {
	Duration time.Duration
	Error    error
}

// LoadTestResults contains the results of a load test.
type LoadTestResults struct {
	StartTime     time.Time
	EndTime       time.Time
	TotalDuration time.Duration
	Operations    int
	Concurrency   int
	Errors        []error
	Durations     []time.Duration
	
	// Calculated statistics
	SuccessRate     float64
	ErrorRate       float64
	ThroughputPerSec float64
	MinDuration     time.Duration
	MaxDuration     time.Duration
	AvgDuration     time.Duration
	P50Duration     time.Duration
	P95Duration     time.Duration
	P99Duration     time.Duration
}

// calculateStatistics calculates performance statistics from the results.
func (r *LoadTestResults) calculateStatistics() {
	if len(r.Durations) == 0 {
		return
	}

	// Success and error rates
	successCount := r.Operations - len(r.Errors)
	r.SuccessRate = float64(successCount) / float64(r.Operations) * 100
	r.ErrorRate = float64(len(r.Errors)) / float64(r.Operations) * 100

	// Throughput
	r.ThroughputPerSec = float64(r.Operations) / r.TotalDuration.Seconds()

	// Sort durations for percentile calculations
	durations := make([]time.Duration, len(r.Durations))
	copy(durations, r.Durations)
	
	// Simple bubble sort (fine for test data sizes)
	for i := 0; i < len(durations); i++ {
		for j := i + 1; j < len(durations); j++ {
			if durations[i] > durations[j] {
				durations[i], durations[j] = durations[j], durations[i]
			}
		}
	}

	// Min, max, average
	r.MinDuration = durations[0]
	r.MaxDuration = durations[len(durations)-1]
	
	var totalDuration time.Duration
	for _, d := range durations {
		totalDuration += d
	}
	r.AvgDuration = totalDuration / time.Duration(len(durations))

	// Percentiles
	r.P50Duration = durations[len(durations)*50/100]
	r.P95Duration = durations[len(durations)*95/100]
	r.P99Duration = durations[len(durations)*99/100]
}

// String returns a formatted string representation of the load test results.
func (r *LoadTestResults) String() string {
	return fmt.Sprintf(`Load Test Results:
  Operations: %d
  Concurrency: %d
  Duration: %v
  Success Rate: %.2f%%
  Error Rate: %.2f%%
  Throughput: %.2f ops/sec
  Min Duration: %v
  Max Duration: %v
  Avg Duration: %v
  P50 Duration: %v
  P95 Duration: %v
  P99 Duration: %v
  Errors: %d`,
		r.Operations,
		r.Concurrency,
		r.TotalDuration,
		r.SuccessRate,
		r.ErrorRate,
		r.ThroughputPerSec,
		r.MinDuration,
		r.MaxDuration,
		r.AvgDuration,
		r.P50Duration,
		r.P95Duration,
		r.P99Duration,
		len(r.Errors),
	)
}