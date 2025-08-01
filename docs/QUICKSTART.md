# Quick Start Guide

Get up and running with the SMS Abstraction Framework in 5 minutes!

## Prerequisites

- Go 1.21 or higher (for building from source)
- A Twilio account with SMS credentials (or use Mock provider for testing)
- macOS, Linux, or Windows operating system

## 1. Installation (30 seconds)

### Option A: Download Pre-built Binary (Recommended)

```bash
# macOS (Apple Silicon)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-darwin-arm64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# Verify installation
sms-cli --version
```

### Option B: Install via Go

```bash
go install github.com/Heirloomz/sms-abstraction-framework-library/tools/sms-cli@latest
```

## 2. Configuration (1 minute)

### For Testing (Mock Provider)

```bash
# Create a test configuration
export SMS_PROVIDER=mock
export SMS_MOCK_ENABLED=true

# Test the CLI
sms-cli send --to="+1234567890" --message="Test message"
```

### For Production (Twilio)

```bash
# Set your Twilio credentials
export SMS_PROVIDER=twilio
export TWILIO_ACCOUNT_SID="ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export TWILIO_AUTH_TOKEN="your_auth_token"
export TWILIO_FROM_NUMBER="+1234567890"

# Verify configuration
sms-cli config validate
```

## 3. Send Your First SMS (30 seconds)

### Using the CLI

```bash
# Send a simple SMS
sms-cli send --to="+19876543210" --message="Hello from SMS Framework!"

# Output:
# ✅ SMS sent successfully!
# Message ID: SM1234567890abcdef
# Status: sent
# To: +19876543210
```

### Using Go Code

Create a file `main.go`:

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

func main() {
    // Create provider from environment
    factory, err := sms.NewProviderFactoryFromEnv()
    if err != nil {
        log.Fatal(err)
    }
    
    provider, err := factory.CreateDefaultProvider()
    if err != nil {
        log.Fatal(err)
    }
    defer provider.Close()
    
    // Send SMS
    resp, err := provider.Send(context.Background(), interfaces.SMSRequest{
        To:   "+19876543210",
        From: "+1234567890", // Your Twilio number
        Body: "Hello from Go!",
    })
    
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("SMS sent! ID: %s\n", resp.MessageID)
}
```

Run it:

```bash
go mod init sms-demo
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces
go run main.go
```

## 4. Interactive CLI Mode (1 minute)

Launch the interactive CLI for a guided experience:

```bash
sms-cli

# You'll see:
📱 SMS CLI Tool
===============
Please select an option:
1. Send SMS
2. Check Delivery Status
3. Validate Phone Number
4. Manage Templates
5. View Provider Info
6. Configuration
7. Exit

Choose an option:
```

## 5. Common Operations

### Check Delivery Status

```bash
# Check status of a sent message
sms-cli status --message-id="SM1234567890abcdef"

# Output:
📱 Delivery Status
Message ID: SM1234567890abcdef
Status: delivered ✅
Delivered At: 2024-01-15 10:30:45
```

### Validate Phone Numbers

```bash
# Validate a phone number before sending
sms-cli validate --number="+19876543210"

# Output:
✅ Valid Phone Number
Number: +19876543210
Type: mobile
Country: United States
Carrier: Verizon Wireless
Can receive SMS: Yes
```

### Use Templates

```bash
# List available templates
sms-cli templates list

# Send using a template
sms-cli send --to="+19876543210" \
  --template="appointment_reminder" \
  --data='{"name":"John","time":"3:00 PM","date":"Tomorrow"}'
```

## 6. Testing Your Integration

### Unit Test Example

```go
func TestSMSSending(t *testing.T) {
    // Use mock provider for testing
    provider := sms.NewMockProvider(sms.MockConfig{
        FailureRate: 0.0, // No failures
    })
    
    resp, err := provider.Send(context.Background(), interfaces.SMSRequest{
        To:   "+19876543210",
        From: "+1234567890",
        Body: "Test message",
    })
    
    assert.NoError(t, err)
    assert.NotEmpty(t, resp.MessageID)
    assert.Equal(t, interfaces.StatusSent, resp.Status)
}
```

### Integration Test

```bash
# Run with mock provider
SMS_PROVIDER=mock go test ./...

# Test with real provider (be careful of costs!)
SMS_PROVIDER=twilio go test -tags=integration ./...
```

## 7. Next Steps

Now that you've sent your first SMS, explore more features:

### 📚 Learn More
- [CLI Guide](CLI_GUIDE.md) - Master the command-line tool
- [API Reference](API_REFERENCE.md) - Detailed API documentation
- [Configuration Guide](CONFIGURATION.md) - Advanced configuration options

### 🚀 Advanced Features
- [Template Engine](API_REFERENCE.md#template-engine) - Create reusable message templates
- [Phone Validation](API_REFERENCE.md#phone-validation) - Validate numbers before sending
- [Delivery Tracking](API_REFERENCE.md#delivery-tracking) - Monitor message delivery
- [Rate Limiting](CONFIGURATION.md#rate-limiting) - Control sending rates

### 🔧 Extend the Framework
- [Provider Development](PROVIDER_DEVELOPMENT.md) - Build custom SMS providers
- [Webhook Integration](API_REFERENCE.md#webhooks) - Handle delivery notifications
- [Database Integration](CONFIGURATION.md#database) - Store message history

## Troubleshooting Quick Fixes

### "SMS provider not configured"

```bash
# Make sure environment variables are set
echo $SMS_PROVIDER
echo $TWILIO_ACCOUNT_SID

# Or use mock provider for testing
export SMS_PROVIDER=mock
export SMS_MOCK_ENABLED=true
```

### "Invalid phone number"

```bash
# Validate the number format first
sms-cli validate --number="+19876543210"

# Numbers must be in E.164 format: +[country][number]
# ✅ Correct: +19876543210
# ❌ Wrong: 9876543210, (987) 654-3210
```

### "Rate limit exceeded"

```bash
# Check current rate limit
sms-cli config show | grep rate_limit

# Adjust rate limit
export TWILIO_RATE_LIMIT_RPS=5  # 5 messages per second
```

## Getting Help

- 📖 Full Documentation: [README.md](README.md)
- 🐛 Report Issues: [GitHub Issues](https://github.com/Heirloomz/sms-abstraction-framework-library/issues)
- 💬 Community: [Discord Server](https://discord.gg/heirloomz)
- 📧 Email: support@heirloomz.com

---

🎉 **Congratulations!** You've successfully set up the SMS Abstraction Framework and sent your first message. Happy messaging!