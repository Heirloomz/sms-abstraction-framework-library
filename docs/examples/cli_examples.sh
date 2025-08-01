#!/bin/bash

# SMS Framework CLI Examples
# This script demonstrates various CLI usage patterns and commands

echo "=== SMS Framework CLI Examples ==="
echo

# Set up common environment variables
export SMS_PROVIDER=twilio
export TWILIO_ACCOUNT_SID="ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export TWILIO_AUTH_TOKEN="your_auth_token"
export TWILIO_FROM_NUMBER="+1234567890"

# For demo purposes, we'll use mock provider to avoid actual SMS charges
export SMS_PROVIDER=mock
export SMS_MOCK_ENABLED=true
export SMS_MOCK_FAILURE_RATE=0.1
export SMS_MOCK_DELIVERY_DELAY=2s

echo "1. Basic SMS Sending"
echo "===================="

# Send a simple SMS
echo "Sending basic SMS..."
sms-cli send --to="+19876543210" --message="Hello from SMS Framework CLI!"

echo

# Send SMS with specific provider
echo "Sending SMS with specific provider..."
sms-cli send --provider=mock --to="+19876543210" --message="Test with mock provider"

echo

# Send SMS with custom sender
echo "Sending SMS with custom sender..."
sms-cli send --to="+19876543210" --from="+1234567890" --message="Custom sender test"

echo

echo "2. Message Priority and Scheduling"
echo "=================================="

# Send high priority message
echo "Sending high priority message..."
sms-cli send --to="+19876543210" --message="Urgent notification!" --priority=high

echo

# Send scheduled message (future timestamp)
echo "Sending scheduled message..."
FUTURE_TIME=$(date -u -d "+5 minutes" +"%Y-%m-%dT%H:%M:%SZ")
sms-cli send --to="+19876543210" --message="Scheduled message" --schedule="$FUTURE_TIME"

echo

echo "3. Template-Based Messaging"
echo "============================"

# Create a template
echo "Creating message template..."
sms-cli templates create \
  --id="welcome" \
  --name="Welcome Message" \
  --body="Welcome {{.Name}} to {{.Company}}! Your account is now active."

echo

# List templates
echo "Listing templates..."
sms-cli templates list

echo

# Send message using template
echo "Sending templated message..."
sms-cli send \
  --to="+19876543210" \
  --template="welcome" \
  --data='{"Name":"John Doe","Company":"Acme Corp"}'

echo

echo "4. Phone Number Validation"
echo "==========================="

# Validate phone numbers
echo "Validating phone numbers..."

# Valid numbers
sms-cli validate number "+19876543210"
sms-cli validate number "+441234567890"

echo

# Invalid numbers
sms-cli validate number "9876543210"  # Missing +
sms-cli validate number "+1invalid"  # Invalid format

echo

echo "5. Delivery Status Tracking"
echo "============================"

# Send message and get ID
echo "Sending message for status tracking..."
MESSAGE_ID=$(sms-cli send --to="+19876543210" --message="Status tracking test" --output=json | jq -r '.message_id')

echo "Message ID: $MESSAGE_ID"

# Check status
echo "Checking message status..."
sms-cli status --message-id="$MESSAGE_ID"

echo

# Watch status changes
echo "Watching status changes for 30 seconds..."
timeout 30s sms-cli status --message-id="$MESSAGE_ID" --watch --refresh=5s || echo "Watch timeout"

echo

echo "6. Batch Operations"
echo "==================="

# Create CSV file for batch sending
echo "Creating batch message file..."
cat > batch_messages.csv << EOF
to,message,template,data
+19876543210,"Hello John!","","
+15551234567,"Hi Sarah!","","
+14167890123,"Hey Mike!","",""
EOF

echo "Batch file created:"
cat batch_messages.csv

# Send batch messages
echo "Sending batch messages..."
sms-cli send-batch --file=batch_messages.csv --parallel=2 --rate-limit=1

echo

# Check multiple message statuses
echo "Creating message ID file for batch status check..."
echo "mock_123" > message_ids.txt
echo "mock_456" >> message_ids.txt
echo "mock_789" >> message_ids.txt

echo "Checking batch status..."
sms-cli status-batch --file=message_ids.txt

echo

echo "7. Configuration Management"
echo "============================"

# Show current configuration
echo "Current configuration:"
sms-cli config show

echo

# Validate configuration
echo "Validating configuration..."
sms-cli config validate

echo

# Show provider information
echo "Provider information:"
sms-cli providers info mock

echo

# List available providers
echo "Available providers:"
sms-cli providers list

echo

echo "8. Output Formats"
echo "================="

# JSON output
echo "JSON output:"
sms-cli send --to="+19876543210" --message="JSON test" --output=json

echo

# YAML output
echo "YAML output:"
sms-cli send --to="+19876543210" --message="YAML test" --output=yaml

echo

# Table output (default)
echo "Table output:"
sms-cli send --to="+19876543210" --message="Table test" --output=table

echo

echo "9. Error Handling Examples"
echo "=========================="

# Invalid phone number
echo "Testing invalid phone number..."
sms-cli send --to="invalid-phone" --message="Error test" || echo "Expected error handled"

echo

# Empty message
echo "Testing empty message..."
sms-cli send --to="+19876543210" --message="" || echo "Expected error handled"

echo

# Non-existent template
echo "Testing non-existent template..."
sms-cli send --to="+19876543210" --template="nonexistent" || echo "Expected error handled"

echo

echo "10. Advanced Features"
echo "===================="

# Dry run (validate without sending)
echo "Dry run validation..."
sms-cli send-batch --file=batch_messages.csv --dry-run

echo

# Verbose logging
echo "Verbose output..."
sms-cli --verbose send --to="+19876543210" --message="Verbose test"

echo

# Debug mode
echo "Debug output..."
sms-cli --debug send --to="+19876543210" --message="Debug test"

echo

echo "11. Interactive Mode Demo"
echo "========================="

# Note: Interactive mode requires user input, so we'll just show how to start it
echo "To start interactive mode, run:"
echo "sms-cli"
echo "or"
echo "sms-cli interactive"

echo

echo "12. Provider Testing"
echo "==================="

# Test provider connectivity
echo "Testing provider connectivity..."
sms-cli providers test mock

echo

# Test with dry run
echo "Testing provider with dry run..."
sms-cli providers test mock --dry-run

echo

echo "13. Monitoring and Diagnostics"
echo "=============================="

# System diagnostics
echo "Running system diagnostics..."
sms-cli diagnose

echo

# Provider-specific diagnostics
echo "Provider diagnostics..."
sms-cli diagnose --provider=mock

echo

# Version information
echo "Version information:"
sms-cli --version

echo

echo "14. Webhook Testing"
echo "==================="

# Note: This would require a real webhook endpoint
echo "Webhook testing requires a real endpoint. Example:"
echo "sms-cli send --to='+19876543210' --message='Webhook test' --webhook='https://your-app.com/webhook'"

echo

echo "15. International SMS Examples"
echo "=============================="

# International phone numbers
echo "Validating international numbers..."
sms-cli validate number "+441234567890" --detailed  # UK
sms-cli validate number "+61234567890" --detailed   # Australia
sms-cli validate number "+49123456789" --detailed   # Germany

echo

# Send to international number
echo "Sending to international number..."
sms-cli send --to="+441234567890" --message="International test message"

echo

echo "16. Performance Testing"
echo "======================="

# Time a single message
echo "Timing single message send..."
time sms-cli send --to="+19876543210" --message="Performance test"

echo

# Concurrent sending
echo "Testing concurrent sends..."
for i in {1..5}; do
  sms-cli send --to="+19876543210" --message="Concurrent test $i" &
done
wait

echo

echo "17. Configuration Examples"
echo "=========================="

# Different configuration methods
echo "Using environment variables:"
SMS_PROVIDER=mock sms-cli send --to="+19876543210" --message="Env var config"

echo

echo "Using command line flags:"
sms-cli --provider=mock send --to="+19876543210" --message="CLI flag config"

echo

echo "Using configuration file:"
cat > test_config.yaml << EOF
sms:
  provider: mock
  enable_logging: true

providers:
  mock:
    failure_rate: 0.0
    delivery_delay: "1s"
EOF

sms-cli --config=test_config.yaml send --to="+19876543210" --message="Config file test"

echo

echo "18. Error Recovery Examples"
echo "============================"

# Retry failed messages
echo "Testing retry logic..."
SMS_MOCK_FAILURE_RATE=0.8 sms-cli send --to="+19876543210" --message="Retry test" || echo "Failed as expected"

echo

# Fallback provider (would require multiple providers configured)
echo "Fallback provider example:"
echo "SMS_PROVIDER=twilio SMS_FALLBACK_PROVIDER=mock sms-cli send --to='+19876543210' --message='Fallback test'"

echo

echo "19. Cleanup"
echo "==========="

# Clean up test files
echo "Cleaning up test files..."
rm -f batch_messages.csv message_ids.txt test_config.yaml

echo "Cleanup complete!"

echo

echo "=== CLI Examples Complete ==="
echo
echo "This script demonstrated various CLI usage patterns."
echo "For more information, run: sms-cli --help"
echo "For interactive mode, run: sms-cli"