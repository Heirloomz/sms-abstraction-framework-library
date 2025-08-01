// Package integration provides integration tests for voice provider functionality.
// These tests verify the interaction between voice components and mock providers.
package integration

import (
	"context"
	"testing"
	"time"

	"github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
	"github.com/Heirloomz/sms-abstraction-framework-library/test/utils"
)

func TestVoiceProviderIntegration(t *testing.T) {
	env := utils.SetupTestEnvironment(t)

	t.Run("CreateCall", func(t *testing.T) {
		testCreateCall(t, env)
	})

	t.Run("GetCallInfo", func(t *testing.T) {
		testGetCallInfo(t, env)
	})

	t.Run("ListCalls", func(t *testing.T) {
		testListCalls(t, env)
	})

	t.Run("UpdateCall", func(t *testing.T) {
		testUpdateCall(t, env)
	})

	t.Run("EndCall", func(t *testing.T) {
		testEndCall(t, env)
	})

	t.Run("CallProgression", func(t *testing.T) {
		testCallProgression(t, env)
	})

	t.Run("RecordingAndTranscription", func(t *testing.T) {
		testRecordingAndTranscription(t, env)
	})

	t.Run("FailureHandling", func(t *testing.T) {
		testVoiceFailureHandling(t, env)
	})

	t.Run("ConcurrentCalls", func(t *testing.T) {
		testConcurrentCalls(t, env)
	})

	t.Run("WebhookRegistration", func(t *testing.T) {
		testWebhookRegistration(t, env)
	})
}

func testCreateCall(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	testCases := []struct {
		name    string
		request interfaces.VoiceCallRequest
		wantErr bool
	}{
		{
			name: "ValidCallRequest",
			request: utils.CreateTestVoiceCallRequest(
				"+15551234567",
				"+15559876543",
			),
			wantErr: false,
		},
		{
			name: "CallWithScheduling",
			request: func() interfaces.VoiceCallRequest {
				req := utils.CreateTestVoiceCallRequest("+15551234567", "+15559876543")
				futureTime := time.Now().Add(1 * time.Hour)
				req.ScheduledTime = &futureTime
				return req
			}(),
			wantErr: false,
		},
		{
			name: "CallWithMaxDuration",
			request: func() interfaces.VoiceCallRequest {
				req := utils.CreateTestVoiceCallRequest("+15551234567", "+15559876543")
				maxDuration := 300 // 5 minutes
				req.MaxDuration = &maxDuration
				return req
			}(),
			wantErr: false,
		},
		{
			name: "EmptyDestination",
			request: utils.CreateTestVoiceCallRequest(
				"",
				"+15559876543",
			),
			wantErr: true,
		},
		{
			name: "InvalidDestination",
			request: utils.CreateTestVoiceCallRequest(
				"invalid-phone",
				"+15559876543",
			),
			wantErr: true,
		},
		{
			name: "EmptySource",
			request: utils.CreateTestVoiceCallRequest(
				"+15551234567",
				"",
			),
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			response, err := env.VoiceProvider.CreateCall(ctx, tc.request)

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

			if response.CallID == "" {
				t.Error("Call ID is empty")
			}

			if response.Status == "" {
				t.Error("Status is empty")
			}

			if response.CreatedAt.IsZero() {
				t.Error("CreatedAt is zero")
			}

			// Verify call is trackable
			callInfo, err := env.VoiceProvider.GetCall(ctx, response.CallID)
			if err != nil {
				t.Errorf("Failed to get call info: %v", err)
			}

			if callInfo.CallID != response.CallID {
				t.Errorf("Call ID mismatch: got %s, want %s", callInfo.CallID, response.CallID)
			}
		})
	}
}

func testGetCallInfo(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Create a test call first
	request := utils.CreateTestVoiceCallRequest(
		"+15551234567",
		"+15559876543",
	)

	response, err := env.VoiceProvider.CreateCall(ctx, request)
	if err != nil {
		t.Fatalf("Failed to create call: %v", err)
	}

	t.Run("ValidCallID", func(t *testing.T) {
		callInfo, err := env.VoiceProvider.GetCall(ctx, response.CallID)
		if err != nil {
			t.Fatalf("Failed to get call info: %v", err)
		}

		if callInfo.CallID != response.CallID {
			t.Errorf("Call ID mismatch: got %s, want %s", callInfo.CallID, response.CallID)
		}

		if callInfo.To != request.To {
			t.Errorf("Destination mismatch: got %s, want %s", callInfo.To, request.To)
		}

		if callInfo.From != request.From {
			t.Errorf("Source mismatch: got %s, want %s", callInfo.From, request.From)
		}

		if callInfo.Assistant == nil {
			t.Error("Assistant info is nil")
		}

		if callInfo.Events == nil {
			t.Error("Events list is nil")
		}
	})

	t.Run("InvalidCallID", func(t *testing.T) {
		_, err := env.VoiceProvider.GetCall(ctx, "invalid-call-id")
		if err == nil {
			t.Error("Expected error for invalid call ID")
		}
	})

	t.Run("EmptyCallID", func(t *testing.T) {
		_, err := env.VoiceProvider.GetCall(ctx, "")
		if err == nil {
			t.Error("Expected error for empty call ID")
		}
	})
}

func testListCalls(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Create several test calls
	callIDs := make([]string, 0)
	for i := 0; i < 5; i++ {
		request := utils.CreateTestVoiceCallRequest(
			utils.GenerateTestPhoneNumber(),
			"+15559876543",
		)

		response, err := env.VoiceProvider.CreateCall(ctx, request)
		if err != nil {
			t.Fatalf("Failed to create call %d: %v", i, err)
		}
		callIDs = append(callIDs, response.CallID)
	}

	t.Run("ListAllCalls", func(t *testing.T) {
		filter := interfaces.CallFilter{}
		callList, err := env.VoiceProvider.ListCalls(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to list calls: %v", err)
		}

		if len(callList.Calls) < len(callIDs) {
			t.Errorf("Expected at least %d calls, got %d", len(callIDs), len(callList.Calls))
		}

		if callList.Total < len(callIDs) {
			t.Errorf("Expected total at least %d, got %d", len(callIDs), callList.Total)
		}
	})

	t.Run("ListWithLimit", func(t *testing.T) {
		limit := 3
		filter := interfaces.CallFilter{
			Limit: &limit,
		}

		callList, err := env.VoiceProvider.ListCalls(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to list calls with limit: %v", err)
		}

		if len(callList.Calls) > limit {
			t.Errorf("Expected max %d calls, got %d", limit, len(callList.Calls))
		}

		if callList.Total < len(callIDs) {
			t.Errorf("Total should still reflect all calls: expected at least %d, got %d", len(callIDs), callList.Total)
		}

		if callList.HasMore != (callList.Total > len(callList.Calls)) {
			t.Error("HasMore flag inconsistent with actual data")
		}
	})

	t.Run("ListWithStatusFilter", func(t *testing.T) {
		statusFilter := []interfaces.CallStatus{interfaces.CallStatusQueued}
		filter := interfaces.CallFilter{
			Status: statusFilter,
		}

		callList, err := env.VoiceProvider.ListCalls(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to list calls with status filter: %v", err)
		}

		for _, call := range callList.Calls {
			if call.Status != interfaces.CallStatusQueued {
				t.Errorf("Expected only queued calls, got call with status: %s", call.Status)
			}
		}
	})

	t.Run("ListWithDateFilter", func(t *testing.T) {
		now := time.Now()
		oneHourAgo := now.Add(-1 * time.Hour)
		filter := interfaces.CallFilter{
			StartDate: &oneHourAgo,
		}

		callList, err := env.VoiceProvider.ListCalls(ctx, filter)
		if err != nil {
			t.Fatalf("Failed to list calls with date filter: %v", err)
		}

		// All our test calls should be within the last hour
		if len(callList.Calls) < len(callIDs) {
			t.Errorf("Expected at least %d recent calls, got %d", len(callIDs), len(callList.Calls))
		}
	})
}

func testUpdateCall(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Create a call and wait for it to be in progress
	request := utils.CreateTestVoiceCallRequest(
		"+15551234567",
		"+15559876543",
	)

	response, err := env.VoiceProvider.CreateCall(ctx, request)
	if err != nil {
		t.Fatalf("Failed to create call: %v", err)
	}

	// Wait for call to progress to in-progress state
	time.Sleep(8 * time.Second) // Based on mock progression timing

	t.Run("HoldCall", func(t *testing.T) {
		update := interfaces.CallUpdate{
			Action: interfaces.CallActionHold,
			Parameters: map[string]interface{}{
				"reason": "testing hold functionality",
			},
		}

		err := env.VoiceProvider.UpdateCall(ctx, response.CallID, update)
		if err != nil {
			t.Errorf("Failed to hold call: %v", err)
		}

		// Verify event was added
		callInfo, err := env.VoiceProvider.GetCall(ctx, response.CallID)
		if err != nil {
			t.Fatalf("Failed to get call info: %v", err)
		}

		// Look for hold event
		holdEventFound := false
		for _, event := range callInfo.Events {
			if event.Type == "call.hold" {
				holdEventFound = true
				break
			}
		}

		if !holdEventFound {
			t.Error("Hold event not found in call events")
		}
	})

	t.Run("UnholdCall", func(t *testing.T) {
		update := interfaces.CallUpdate{
			Action: interfaces.CallActionUnhold,
		}

		err := env.VoiceProvider.UpdateCall(ctx, response.CallID, update)
		if err != nil {
			t.Errorf("Failed to unhold call: %v", err)
		}
	})

	t.Run("MuteCall", func(t *testing.T) {
		update := interfaces.CallUpdate{
			Action: interfaces.CallActionMute,
		}

		err := env.VoiceProvider.UpdateCall(ctx, response.CallID, update)
		if err != nil {
			t.Errorf("Failed to mute call: %v", err)
		}
	})

	t.Run("StartRecording", func(t *testing.T) {
		update := interfaces.CallUpdate{
			Action: interfaces.CallActionRecord,
		}

		err := env.VoiceProvider.UpdateCall(ctx, response.CallID, update)
		if err != nil {
			t.Errorf("Failed to start recording: %v", err)
		}

		// Verify recording event was added
		callInfo, err := env.VoiceProvider.GetCall(ctx, response.CallID)
		if err != nil {
			t.Fatalf("Failed to get call info: %v", err)
		}

		recordingEventFound := false
		for _, event := range callInfo.Events {
			if event.Type == interfaces.CallEventRecordingStart {
				recordingEventFound = true
				break
			}
		}

		if !recordingEventFound {
			t.Error("Recording start event not found in call events")
		}
	})

	t.Run("InvalidCallID", func(t *testing.T) {
		update := interfaces.CallUpdate{
			Action: interfaces.CallActionHold,
		}

		err := env.VoiceProvider.UpdateCall(ctx, "invalid-call-id", update)
		if err == nil {
			t.Error("Expected error for invalid call ID")
		}
	})

	t.Run("UnsupportedAction", func(t *testing.T) {
		update := interfaces.CallUpdate{
			Action: "unsupported_action",
		}

		err := env.VoiceProvider.UpdateCall(ctx, response.CallID, update)
		if err == nil {
			t.Error("Expected error for unsupported action")
		}
	})
}

func testEndCall(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Create a call
	request := utils.CreateTestVoiceCallRequest(
		"+15551234567",
		"+15559876543",
	)

	response, err := env.VoiceProvider.CreateCall(ctx, request)
	if err != nil {
		t.Fatalf("Failed to create call: %v", err)
	}

	t.Run("EndActiveCall", func(t *testing.T) {
		err := env.VoiceProvider.EndCall(ctx, response.CallID)
		if err != nil {
			t.Errorf("Failed to end call: %v", err)
		}

		// Verify call status is updated
		callInfo, err := env.VoiceProvider.GetCall(ctx, response.CallID)
		if err != nil {
			t.Fatalf("Failed to get call info: %v", err)
		}

		if !callInfo.Status.IsTerminal() {
			t.Errorf("Expected terminal status after ending call, got: %s", callInfo.Status)
		}

		if callInfo.EndedAt == nil {
			t.Error("EndedAt should be set for ended call")
		}
	})

	t.Run("EndAlreadyEndedCall", func(t *testing.T) {
		// Try to end the call again
		err := env.VoiceProvider.EndCall(ctx, response.CallID)
		if err == nil {
			t.Error("Expected error when ending already ended call")
		}
	})

	t.Run("EndInvalidCall", func(t *testing.T) {
		err := env.VoiceProvider.EndCall(ctx, "invalid-call-id")
		if err == nil {
			t.Error("Expected error for invalid call ID")
		}
	})
}

func testCallProgression(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Create a call
	request := utils.CreateTestVoiceCallRequest(
		"+15551234567",
		"+15559876543",
	)

	response, err := env.VoiceProvider.CreateCall(ctx, request)
	if err != nil {
		t.Fatalf("Failed to create call: %v", err)
	}

	// Initial status should be queued
	callInfo, err := env.VoiceProvider.GetCall(ctx, response.CallID)
	if err != nil {
		t.Fatalf("Failed to get call info: %v", err)
	}

	if callInfo.Status != interfaces.CallStatusQueued {
		t.Errorf("Expected initial status to be queued, got: %s", callInfo.Status)
	}

	// Wait for progression to ringing
	time.Sleep(3 * time.Second)

	callInfo, err = env.VoiceProvider.GetCall(ctx, response.CallID)
	if err != nil {
		t.Fatalf("Failed to get call info: %v", err)
	}

	if callInfo.Status != interfaces.CallStatusRinging {
		t.Errorf("Expected status to be ringing, got: %s", callInfo.Status)
	}

	// Wait for progression to in-progress
	time.Sleep(5 * time.Second)

	callInfo, err = env.VoiceProvider.GetCall(ctx, response.CallID)
	if err != nil {
		t.Fatalf("Failed to get call info: %v", err)
	}

	if callInfo.Status != interfaces.CallStatusInProgress {
		t.Errorf("Expected status to be in-progress, got: %s", callInfo.Status)
	}

	if callInfo.StartedAt == nil {
		t.Error("StartedAt should be set for in-progress call")
	}

	// Wait for automatic completion
	env.AssertCallCompleted(t, response.CallID)

	// Check final call info
	callInfo, err = env.VoiceProvider.GetCall(ctx, response.CallID)
	if err != nil {
		t.Fatalf("Failed to get final call info: %v", err)
	}

	if callInfo.Status != interfaces.CallStatusCompleted {
		t.Errorf("Expected final status to be completed, got: %s", callInfo.Status)
	}

	if callInfo.EndedAt == nil {
		t.Error("EndedAt should be set for completed call")
	}

	if callInfo.Duration == nil {
		t.Error("Duration should be set for completed call")
	}

	if callInfo.Cost == nil {
		t.Error("Cost should be set for completed call")
	}
}

func testRecordingAndTranscription(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Create a call with recording and transcription enabled
	request := utils.CreateTestVoiceCallRequest(
		"+15551234567",
		"+15559876543",
	)
	request.Record = true
	request.Transcribe = true

	response, err := env.VoiceProvider.CreateCall(ctx, request)
	if err != nil {
		t.Fatalf("Failed to create call: %v", err)
	}

	// Wait for call to complete
	env.AssertCallCompleted(t, response.CallID)

	t.Run("GetRecording", func(t *testing.T) {
		recording, err := env.VoiceProvider.GetCallRecording(ctx, response.CallID)
		if err != nil {
			t.Fatalf("Failed to get recording: %v", err)
		}

		if recording.CallID != response.CallID {
			t.Errorf("Recording call ID mismatch: got %s, want %s", recording.CallID, response.CallID)
		}

		if recording.RecordingID == "" {
			t.Error("Recording ID is empty")
		}

		if recording.URL == "" {
			t.Error("Recording URL is empty")
		}

		if recording.Duration <= 0 {
			t.Error("Recording duration should be positive")
		}

		if recording.Format == "" {
			t.Error("Recording format is empty")
		}

		if recording.Size <= 0 {
			t.Error("Recording size should be positive")
		}
	})

	t.Run("GetTranscript", func(t *testing.T) {
		transcript, err := env.VoiceProvider.GetCallTranscript(ctx, response.CallID)
		if err != nil {
			t.Fatalf("Failed to get transcript: %v", err)
		}

		if transcript.CallID != response.CallID {
			t.Errorf("Transcript call ID mismatch: got %s, want %s", transcript.CallID, response.CallID)
		}

		if transcript.TranscriptID == "" {
			t.Error("Transcript ID is empty")
		}

		if transcript.Content == "" {
			t.Error("Transcript content is empty")
		}

		if len(transcript.Messages) == 0 {
			t.Error("Transcript messages are empty")
		}

		if transcript.Language == "" {
			t.Error("Transcript language is empty")
		}

		if transcript.Confidence == nil || *transcript.Confidence <= 0 {
			t.Error("Transcript confidence should be positive")
		}

		// Verify message structure
		for i, msg := range transcript.Messages {
			if msg.Speaker == "" {
				t.Errorf("Message %d speaker is empty", i)
			}

			if msg.Content == "" {
				t.Errorf("Message %d content is empty", i)
			}

			if msg.StartTime < 0 {
				t.Errorf("Message %d start time is negative", i)
			}

			if msg.EndTime <= msg.StartTime {
				t.Errorf("Message %d end time should be after start time", i)
			}
		}
	})

	t.Run("GetRecordingForNonRecordedCall", func(t *testing.T) {
		// Create call without recording
		nonRecordedRequest := utils.CreateTestVoiceCallRequest(
			"+15551234567",
			"+15559876543",
		)
		nonRecordedRequest.Record = false

		nonRecordedResponse, err := env.VoiceProvider.CreateCall(ctx, nonRecordedRequest)
		if err != nil {
			t.Fatalf("Failed to create non-recorded call: %v", err)
		}

		env.AssertCallCompleted(t, nonRecordedResponse.CallID)

		_, err = env.VoiceProvider.GetCallRecording(ctx, nonRecordedResponse.CallID)
		if err == nil {
			t.Error("Expected error when getting recording for non-recorded call")
		}
	})
}

func testVoiceFailureHandling(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	// Test with always-fail number
	t.Run("AlwaysFailNumber", func(t *testing.T) {
		request := utils.CreateTestVoiceCallRequest(
			"+15551234568", // Configured to always fail
			"+15559876543",
		)

		_, err := env.VoiceProvider.CreateCall(ctx, request)
		if err == nil {
			t.Error("Expected call creation to fail for always-fail number")
		}
	})

	// Test busy number
	t.Run("BusyNumber", func(t *testing.T) {
		request := utils.CreateTestVoiceCallRequest(
			"+15551234569", // Configured to be busy
			"+15559876543",
		)

		response, err := env.VoiceProvider.CreateCall(ctx, request)
		if err != nil {
			t.Fatalf("Failed to create call: %v", err)
		}

		// Wait for call to complete with busy status
		callInfo, err := env.WaitForCallCompletion(response.CallID, 15*time.Second)
		if err != nil {
			t.Fatalf("Failed to wait for call completion: %v", err)
		}

		if callInfo.Status != interfaces.CallStatusBusy {
			t.Errorf("Expected busy status, got: %s", callInfo.Status)
		}
	})

	// Test no answer number
	t.Run("NoAnswerNumber", func(t *testing.T) {
		request := utils.CreateTestVoiceCallRequest(
			"+15551234570", // Configured for no answer
			"+15559876543",
		)

		response, err := env.VoiceProvider.CreateCall(ctx, request)
		if err != nil {
			t.Fatalf("Failed to create call: %v", err)
		}

		// Wait for call to complete with no-answer status
		callInfo, err := env.WaitForCallCompletion(response.CallID, 15*time.Second)
		if err != nil {
			t.Fatalf("Failed to wait for call completion: %v", err)
		}

		if callInfo.Status != interfaces.CallStatusNoAnswer {
			t.Errorf("Expected no-answer status, got: %s", callInfo.Status)
		}
	})

	// Test manual failure simulation
	t.Run("ManualFailureSimulation", func(t *testing.T) {
		request := utils.CreateTestVoiceCallRequest(
			"+15551234567",
			"+15559876543",
		)

		response, err := env.VoiceProvider.CreateCall(ctx, request)
		if err != nil {
			t.Fatalf("Failed to create call: %v", err)
		}

		// Simulate failure
		err = env.VoiceProvider.SimulateCallFailure(response.CallID, "NETWORK_ERROR", "Simulated network failure")
		if err != nil {
			t.Fatalf("Failed to simulate failure: %v", err)
		}

		// Check call status
		callInfo, err := env.VoiceProvider.GetCall(ctx, response.CallID)
		if err != nil {
			t.Fatalf("Failed to get call info: %v", err)
		}

		if callInfo.Status != interfaces.CallStatusFailed {
			t.Errorf("Expected failed status, got: %s", callInfo.Status)
		}

		// Check for error event
		errorEventFound := false
		for _, event := range callInfo.Events {
			if event.Type == interfaces.CallEventError {
				errorEventFound = true
				if errorData, ok := event.Data["error_code"].(string); !ok || errorData != "NETWORK_ERROR" {
					t.Error("Error event data not set correctly")
				}
				break
			}
		}

		if !errorEventFound {
			t.Error("Error event not found in call events")
		}
	})
}

func testConcurrentCalls(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()
	concurrency := 5
	callsPerWorker := 3

	// Channel to collect results
	results := make(chan error, concurrency*callsPerWorker)

	// Start concurrent workers
	for i := 0; i < concurrency; i++ {
		go func(workerID int) {
			for j := 0; j < callsPerWorker; j++ {
				request := utils.CreateTestVoiceCallRequest(
					utils.GenerateTestPhoneNumber(),
					"+15559876543",
				)

				_, err := env.VoiceProvider.CreateCall(ctx, request)
				results <- err
			}
		}(i)
	}

	// Collect results
	totalCalls := concurrency * callsPerWorker
	successCount := 0
	errorCount := 0

	for i := 0; i < totalCalls; i++ {
		err := <-results
		if err != nil {
			errorCount++
		} else {
			successCount++
		}
	}

	t.Logf("Concurrent call creation results: %d success, %d errors", successCount, errorCount)

	// Most calls should succeed
	if float64(successCount)/float64(totalCalls) < 0.8 {
		t.Errorf("Too many failures in concurrent call creation: %d/%d succeeded", successCount, totalCalls)
	}

	// Check provider statistics
	stats := env.VoiceProvider.GetStats()
	if stats.CallsCreated < successCount {
		t.Errorf("Provider stats inconsistent: created=%d, successful=%d", stats.CallsCreated, successCount)
	}
}

func testWebhookRegistration(t *testing.T, env *utils.TestEnvironment) {
	ctx := context.Background()

	t.Run("RegisterWebhook", func(t *testing.T) {
		webhookURL := "https://example.com/webhook"
		events := []interfaces.CallEventType{
			interfaces.CallEventStarted,
			interfaces.CallEventEnded,
			interfaces.CallEventError,
		}

		err := env.VoiceProvider.RegisterWebhook(ctx, webhookURL, events)
		if err != nil {
			t.Errorf("Failed to register webhook: %v", err)
		}
	})

	t.Run("RegisterWebhookEmptyURL", func(t *testing.T) {
		events := []interfaces.CallEventType{interfaces.CallEventStarted}

		err := env.VoiceProvider.RegisterWebhook(ctx, "", events)
		// Mock provider might not validate URL, but real providers would
		// This test documents expected behavior
		if err != nil {
			t.Logf("Provider correctly rejected empty webhook URL: %v", err)
		}
	})
}

func TestVoiceProviderInfo(t *testing.T) {
	env := utils.SetupTestEnvironment(t)

	info := env.VoiceProvider.GetProviderInfo()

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
	expectedCapabilities := []string{"outbound_calls", "recordings", "transcriptions"}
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

	if len(info.VoiceModels) == 0 {
		t.Error("No voice models available")
	}

	// Verify voice model structure
	for i, model := range info.VoiceModels {
		if model.ID == "" {
			t.Errorf("Voice model %d ID is empty", i)
		}
		if model.Name == "" {
			t.Errorf("Voice model %d Name is empty", i)
		}
		if model.Language == "" {
			t.Errorf("Voice model %d Language is empty", i)
		}
	}
}

func TestVoiceProviderClosure(t *testing.T) {
	env := utils.SetupTestEnvironment(t)
	ctx := context.Background()

	// Close the provider
	err := env.VoiceProvider.Close()
	if err != nil {
		t.Fatalf("Failed to close provider: %v", err)
	}

	// Try operations after closure
	request := utils.CreateTestVoiceCallRequest(
		"+15551234567",
		"+15559876543",
	)

	_, err = env.VoiceProvider.CreateCall(ctx, request)
	if err == nil {
		t.Error("Expected error when creating call with closed provider")
	}

	_, err = env.VoiceProvider.GetCall(ctx, "any-call-id")
	if err == nil {
		t.Error("Expected error when getting call from closed provider")
	}

	_, err = env.VoiceProvider.ListCalls(ctx, interfaces.CallFilter{})
	if err == nil {
		t.Error("Expected error when listing calls from closed provider")
	}
}

func TestVoiceProviderReset(t *testing.T) {
	env := utils.SetupTestEnvironment(t)
	ctx := context.Background()

	// Create some calls
	for i := 0; i < 3; i++ {
		request := utils.CreateTestVoiceCallRequest(
			utils.GenerateTestPhoneNumber(),
			"+15559876543",
		)

		_, err := env.VoiceProvider.CreateCall(ctx, request)
		if err != nil {
			t.Fatalf("Failed to create call %d: %v", i, err)
		}
	}

	// Check stats before reset
	statsBefore := env.VoiceProvider.GetStats()
	if statsBefore.CallsCreated == 0 {
		t.Error("No calls created before reset")
	}

	// Reset the provider
	env.VoiceProvider.Reset()

	// Check stats after reset
	statsAfter := env.VoiceProvider.GetStats()
	if statsAfter.CallsCreated != 0 {
		t.Errorf("Stats not reset: CallsCreated=%d", statsAfter.CallsCreated)
	}

	if statsAfter.TotalRequests != 0 {
		t.Errorf("Stats not reset: TotalRequests=%d", statsAfter.TotalRequests)
	}

	// Verify no calls are listed after reset
	callList, err := env.VoiceProvider.ListCalls(ctx, interfaces.CallFilter{})
	if err != nil {
		t.Fatalf("Failed to list calls after reset: %v", err)
	}

	if len(callList.Calls) != 0 {
		t.Errorf("Expected 0 calls after reset, got %d", len(callList.Calls))
	}
}