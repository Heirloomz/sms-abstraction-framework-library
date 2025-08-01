# SMS Framework Examples

This directory contains practical examples demonstrating how to use the SMS Abstraction Framework in various scenarios. These examples are designed to help you quickly understand and implement SMS functionality in your applications.

## Example Files

### 1. Basic Usage Examples (`basic_usage.go`)

Comprehensive Go examples demonstrating:
- Basic SMS sending
- Template-based messaging  
- Phone number validation
- Delivery status tracking
- Batch SMS operations
- Error handling patterns

**Usage:**
```bash
cd examples
go mod init sms-examples
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces
go run basic_usage.go
```

### 2. Custom Provider Implementation (`custom_provider.go`)

Complete example of building a custom SMS provider:
- Provider interface implementation
- HTTP client integration
- Error handling and mapping
- Configuration management
- Factory function creation

**Key Features Demonstrated:**
- Request/response mapping
- Status code handling
- Retry logic
- Connection management
- Provider registration

### 3. CLI Usage Examples (`cli_examples.sh`)

Executable shell script demonstrating CLI usage:
- Basic commands and options
- Configuration management
- Batch operations
- Template management
- Error handling
- Advanced features

**Usage:**
```bash
chmod +x cli_examples.sh
./cli_examples.sh
```

### 4. Configuration Examples (`config_examples.yaml`)

Complete configuration examples for different environments:
- Development configuration
- Staging environment
- Production deployment
- High-volume scenarios
- Multi-region setup
- Docker/Kubernetes deployment
- Testing configuration

## Quick Start Examples

### Send Your First SMS

```go
package main

import (
    "context"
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
        From: "+1234567890",
        Body: "Hello from SMS Framework!",
    })
    
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("SMS sent: %s", resp.MessageID)
}
```

### CLI Quick Test

```bash
# Set up environment
export SMS_PROVIDER=mock
export SMS_MOCK_ENABLED=true

# Send test SMS
sms-cli send --to="+1234567890" --message="Test message"

# Check status
sms-cli status --message-id="mock_123456"

# Validate phone number
sms-cli validate number "+1234567890"
```

### Configuration Quick Setup

```yaml
# config.yaml
sms:
  provider: twilio
  
providers:
  twilio:
    account_sid: ${TWILIO_ACCOUNT_SID}
    auth_token: ${TWILIO_AUTH_TOKEN}
    from_number: "+1234567890"
    
features:
  templates: true
  delivery_tracking: true
```

## Environment Setup

### For Go Examples

1. **Install dependencies:**
   ```bash
   go mod init sms-examples
   go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms
   go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces
   ```

2. **Set environment variables:**
   ```bash
   # For Twilio
   export SMS_PROVIDER=twilio
   export TWILIO_ACCOUNT_SID="ACxxxxxxxx"
   export TWILIO_AUTH_TOKEN="your_token"
   export TWILIO_FROM_NUMBER="+1234567890"
   
   # For testing with mock provider
   export SMS_PROVIDER=mock
   export SMS_MOCK_ENABLED=true
   ```

3. **Run examples:**
   ```bash
   go run basic_usage.go
   go run custom_provider.go
   ```

### For CLI Examples

1. **Install CLI tool:**
   ```bash
   # Download binary
   curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-$(uname -s)-$(uname -m) -o sms-cli
   chmod +x sms-cli
   sudo mv sms-cli /usr/local/bin/
   ```

2. **Set environment variables:**
   ```bash
   export SMS_PROVIDER=mock
   export SMS_MOCK_ENABLED=true
   ```

3. **Run CLI examples:**
   ```bash
   ./cli_examples.sh
   ```

## Example Scenarios

### 1. Welcome Message Campaign

```go
// Template-based welcome messages
engine := sms.NewTemplateEngine()
template := &sms.Template{
    ID:   "welcome",
    Body: "Welcome {{.Name}} to {{.Service}}! Your account is ready.",
}
engine.RegisterTemplate(template)

// Send to new users
for _, user := range newUsers {
    message, _ := engine.RenderTemplate("welcome", map[string]interface{}{
        "Name":    user.Name,
        "Service": "MyApp",
    })
    
    provider.Send(ctx, interfaces.SMSRequest{
        To:   user.Phone,
        From: "+1234567890",
        Body: message,
    })
}
```

### 2. Two-Factor Authentication

```go
// Generate and send 2FA code
code := generateSecureCode()
resp, err := provider.Send(ctx, interfaces.SMSRequest{
    To:       user.Phone,
    From:     "+1234567890",
    Body:     fmt.Sprintf("Your verification code is: %s", code),
    Priority: interfaces.MessagePriorityHigh,
})

// Store code for verification
storeVerificationCode(user.ID, code, resp.MessageID)
```

### 3. Delivery Notifications

```go
// Send order notification with tracking
resp, err := provider.Send(ctx, interfaces.SMSRequest{
    To:   customer.Phone,
    From: "+1234567890",
    Body: fmt.Sprintf("Your order #%s has shipped! Track: %s", 
                     order.ID, order.TrackingURL),
})

// Monitor delivery status
go trackDeliveryStatus(resp.MessageID, order.ID)
```

### 4. Bulk Marketing Campaign

```bash
# CLI bulk sending with rate limiting
sms-cli send-batch \
  --file=campaign_recipients.csv \
  --template=marketing_promo \
  --parallel=5 \
  --rate-limit=10 \
  --data='{"offer":"20% off","expires":"Dec 31"}'
```

### 5. International Messaging

```go
// Validate international numbers first
validation, err := provider.ValidateNumber(ctx, "+441234567890")
if validation.IsValid && validation.IsMobile {
    // Send with appropriate sender ID for region
    resp, err := provider.Send(ctx, interfaces.SMSRequest{
        To:   "+441234567890",
        From: "+441234567890", // UK sender for UK recipient
        Body: "Hello from the UK!",
    })
}
```

## Testing Examples

### Unit Testing with Mock Provider

```go
func TestSMSSending(t *testing.T) {
    // Use mock provider for testing
    provider := sms.NewMockProvider(sms.MockConfig{
        FailureRate: 0.0,
        DeliveryDelay: time.Millisecond * 100,
    })
    
    resp, err := provider.Send(context.Background(), interfaces.SMSRequest{
        To:   "+1234567890",
        From: "+0987654321",
        Body: "Test message",
    })
    
    assert.NoError(t, err)
    assert.NotEmpty(t, resp.MessageID)
}
```

### Integration Testing

```bash
# Test with real provider (use sparingly)
SMS_PROVIDER=twilio \
TWILIO_ACCOUNT_SID="$TEST_SID" \
TWILIO_AUTH_TOKEN="$TEST_TOKEN" \
go test -tags=integration ./...
```

## Performance Examples

### High-Volume Sending

```go
// Batch sending with connection pooling
factory := sms.NewProviderFactory()
factory.SetConnectionPoolSize(20)

// Concurrent sending with rate limiting
semaphore := make(chan struct{}, 10) // Limit to 10 concurrent
for _, message := range messages {
    go func(msg Message) {
        semaphore <- struct{}{}
        defer func() { <-semaphore }()
        
        provider.Send(ctx, interfaces.SMSRequest{
            To:   msg.Phone,
            From: "+1234567890",
            Body: msg.Text,
        })
    }(message)
}
```

### Memory Optimization

```go
// Process large datasets in chunks
const chunkSize = 1000
for i := 0; i < len(recipients); i += chunkSize {
    end := i + chunkSize
    if end > len(recipients) {
        end = len(recipients)
    }
    
    chunk := recipients[i:end]
    processBatch(chunk)
    
    // Force garbage collection between batches
    runtime.GC()
}
```

## Error Handling Examples

### Retry Logic

```go
func sendWithRetry(provider interfaces.SMSProvider, req interfaces.SMSRequest) error {
    backoff := time.Second
    for attempt := 0; attempt < 3; attempt++ {
        resp, err := provider.Send(ctx, req)
        if err == nil {
            return nil
        }
        
        // Check if error is retryable
        if !isRetryableError(err) {
            return err
        }
        
        time.Sleep(backoff)
        backoff *= 2
    }
    return fmt.Errorf("failed after 3 attempts")
}
```

### Graceful Degradation

```go
// Try primary provider, fall back to secondary
resp, err := primaryProvider.Send(ctx, req)
if err != nil {
    log.Printf("Primary provider failed: %v, trying fallback", err)
    resp, err = fallbackProvider.Send(ctx, req)
}
```

## Monitoring Examples

### Metrics Collection

```go
// Track success/failure rates
type SMSMetrics struct {
    Sent     prometheus.Counter
    Failed   prometheus.Counter
    Duration prometheus.Histogram
}

func (m *SMSMetrics) recordSend(err error, duration time.Duration) {
    m.Duration.Observe(duration.Seconds())
    if err != nil {
        m.Failed.Inc()
    } else {
        m.Sent.Inc()
    }
}
```

### Health Checks

```go
func healthCheck(provider interfaces.SMSProvider) error {
    // Send test message to validate phone
    resp, err := provider.Send(ctx, interfaces.SMSRequest{
        To:   "+15005550006", // Twilio test number
        From: "+1234567890",
        Body: "Health check",
    })
    
    if err != nil {
        return fmt.Errorf("provider health check failed: %w", err)
    }
    
    // Verify we got a message ID
    if resp.MessageID == "" {
        return fmt.Errorf("no message ID returned")
    }
    
    return nil
}
```

## Best Practices

1. **Always validate phone numbers** before sending
2. **Use templates** for consistent messaging
3. **Implement rate limiting** to avoid provider throttling
4. **Monitor delivery status** for important messages
5. **Handle errors gracefully** with retry logic
6. **Test with mock provider** before using real providers
7. **Use environment variables** for sensitive configuration
8. **Log all operations** for debugging and monitoring

## Getting Help

- 📖 **Documentation**: [../README.md](../README.md)
- 🚀 **Quick Start**: [../QUICKSTART.md](../QUICKSTART.md)
- 🔧 **API Reference**: [../API_REFERENCE.md](../API_REFERENCE.md)
- 🏗️ **Architecture**: [../ARCHITECTURE.md](../ARCHITECTURE.md)
- 🐛 **Troubleshooting**: [../TROUBLESHOOTING.md](../TROUBLESHOOTING.md)

For more examples and use cases, check the main documentation or join our community:
- 💬 Discord: [discord.gg/heirloomz](https://discord.gg/heirloomz)
- 📧 Email: support@heirloomz.com