# SMS Abstraction Framework

A professional, enterprise-ready SMS abstraction framework for Go applications. This framework provides a unified interface for sending SMS/MMS messages across multiple providers with built-in support for Twilio, VAPI Voice, and extensible architecture for custom providers.

## Features

- **Provider Abstraction**: Unified interface for multiple SMS providers
- **Built-in Providers**: Twilio SMS, VAPI Voice-to-SMS, Mock provider for testing
- **Enterprise Features**: Rate limiting, retry logic, delivery tracking, phone number validation
- **Security**: Input sanitization, SQL injection protection, secure credential management
- **Compliance**: A2P messaging compliance, consent management, opt-out handling
- **CLI Tool**: Professional command-line interface for SMS operations
- **Testing Framework**: Comprehensive test coverage with mock providers
- **Monitoring**: Built-in logging, metrics, and error tracking

## Quick Start

```bash
# Install the CLI tool
go install github.com/Heirloomz/sms-abstraction-framework-library/tools/sms-cli@latest

# Send your first SMS
export TWILIO_ACCOUNT_SID="your_account_sid"
export TWILIO_AUTH_TOKEN="your_auth_token"
export TWILIO_FROM_NUMBER="+1234567890"

sms-cli send --to="+19876543210" --message="Hello from SMS Framework!"
```

## Installation

### Binary Installation

Download the latest release from [GitHub Releases](https://github.com/Heirloomz/sms-abstraction-framework-library/releases):

```bash
# macOS (Apple Silicon)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-darwin-arm64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# macOS (Intel)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-darwin-amd64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# Linux (AMD64)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-linux-amd64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/
```

### From Source

```bash
# Clone the repository
git clone https://github.com/Heirloomz/sms-abstraction-framework-library.git
cd backend/tools

# Build the CLI
./build_sms_cli.sh

# Install globally
sudo mv sms-cli /usr/local/bin/
```

### Go Module

```bash
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces
```

## Usage Examples

### Basic SMS Sending

```go
package main

import (
    "context"
    "log"
    
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

func main() {
    // Create provider factory
    factory, err := sms.NewProviderFactoryFromEnv()
    if err != nil {
        log.Fatal(err)
    }
    
    // Create SMS provider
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
    
    log.Printf("SMS sent successfully! Message ID: %s", resp.MessageID)
}
```

### Using the CLI

```bash
# Interactive mode
sms-cli

# Send SMS directly
sms-cli send --to="+19876543210" --message="Test message"

# Check delivery status
sms-cli status --message-id="SM123456789"

# Validate phone number
sms-cli validate --number="+19876543210"

# List templates
sms-cli templates list

# Send templated message
sms-cli send --to="+19876543210" --template="reminder" --data='{"name":"John","time":"3pm"}'
```

## Architecture

The SMS abstraction framework follows a clean architecture pattern with clear separation of concerns:

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   CLI Tool      │     │   Application   │     │   Web API       │
└────────┬────────┘     └────────┬────────┘     └────────┬────────┘
         │                       │                         │
         └───────────────────────┴─────────────────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │   SMS Framework Core    │
                    │  ┌───────────────────┐  │
                    │  │ Provider Factory  │  │
                    │  └───────────────────┘  │
                    │  ┌───────────────────┐  │
                    │  │ Template Engine   │  │
                    │  └───────────────────┘  │
                    │  ┌───────────────────┐  │
                    │  │ Phone Validator   │  │
                    │  └───────────────────┘  │
                    └────────────┬────────────┘
                                 │
         ┌───────────────────────┼───────────────────────┐
         │                       │                       │
┌────────▼────────┐    ┌────────▼────────┐    ┌────────▼────────┐
│ Twilio Provider │    │  VAPI Provider  │    │ Mock Provider   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## Provider Support

### Built-in Providers

| Provider | Type | Features | Status |
|----------|------|----------|--------|
| Twilio | SMS/MMS | Full API support, webhooks, delivery tracking | ✅ Production Ready |
| VAPI | Voice-to-SMS | Voice calls with SMS fallback | ✅ Production Ready |
| Mock | Testing | Configurable responses, error simulation | ✅ Development/Testing |

### Supported Features by Provider

| Feature | Twilio | VAPI | Mock |
|---------|--------|------|------|
| SMS Sending | ✅ | ✅ | ✅ |
| MMS Support | ✅ | ❌ | ✅ |
| Delivery Status | ✅ | ✅ | ✅ |
| Number Validation | ✅ | ❌ | ✅ |
| Rate Limiting | ✅ | ✅ | ✅ |
| Webhooks | ✅ | ✅ | ❌ |

## Configuration

### Environment Variables

```bash
# SMS Provider Selection
SMS_PROVIDER=twilio              # Options: twilio, vapi, mock

# Twilio Configuration
TWILIO_ACCOUNT_SID=your_sid
TWILIO_AUTH_TOKEN=your_token
TWILIO_FROM_NUMBER=+1234567890
TWILIO_RATE_LIMIT_RPS=10
TWILIO_STATUS_CALLBACK_URL=https://your-app.com/webhooks/sms/status

# VAPI Configuration
VAPI_API_KEY=your_api_key
VAPI_PHONE_NUMBER=+1234567890
VAPI_WEBHOOK_URL=https://your-app.com/webhooks/vapi

# Mock Provider Configuration
SMS_MOCK_ENABLED=true
SMS_MOCK_FAILURE_RATE=0.1       # 10% failure rate
SMS_MOCK_DELIVERY_DELAY=2s       # 2 second delay

# Database Configuration
DATABASE_URL=postgres://user:pass@localhost/dbname

# General Configuration
SMS_ENABLE_LOGGING=true
SMS_LOG_LEVEL=info
```

### Configuration File

```yaml
# config.yaml
sms:
  provider: twilio
  rate_limit_rps: 10
  enable_logging: true
  
providers:
  twilio:
    account_sid: ${TWILIO_ACCOUNT_SID}
    auth_token: ${TWILIO_AUTH_TOKEN}
    from_number: ${TWILIO_FROM_NUMBER}
    
  vapi:
    api_key: ${VAPI_API_KEY}
    phone_number: ${VAPI_PHONE_NUMBER}
    
  mock:
    failure_rate: 0.1
    delivery_delay: 2s
```

## Advanced Features

### Template Engine

```go
// Define template
template := &SMSTemplate{
    ID:   "appointment_reminder",
    Name: "Appointment Reminder",
    Body: "Hi {{.Name}}, this is a reminder about your appointment at {{.Time}} on {{.Date}}.",
}

// Send templated message
resp, err := provider.SendTemplated(ctx, interfaces.TemplatedSMSRequest{
    To:         "+19876543210",
    TemplateID: "appointment_reminder",
    Data: map[string]interface{}{
        "Name": "John Doe",
        "Time": "3:00 PM",
        "Date": "Monday, Jan 15",
    },
})
```

### Phone Number Validation

```go
validation, err := provider.ValidateNumber(ctx, "+19876543210")
if err != nil {
    log.Fatal(err)
}

if validation.IsValid && validation.IsMobile {
    fmt.Printf("Valid mobile number in %s\n", validation.Country.Name)
    fmt.Printf("Carrier: %s\n", validation.Carrier.Name)
}
```

### Rate Limiting

```go
// Configure rate limiting
config := &sms.ProviderConfig{
    Type:         sms.ProviderTypeTwilio,
    RateLimitRPS: 10, // 10 requests per second
}

// Rate limiting is automatically enforced
for i := 0; i < 100; i++ {
    // These requests will be rate-limited to 10/second
    go provider.Send(ctx, request)
}
```

### Delivery Tracking

```go
// Send message
resp, err := provider.Send(ctx, request)

// Check delivery status
status, err := provider.GetStatus(ctx, resp.MessageID)
if status.Status.IsSuccess() {
    fmt.Printf("Message delivered at %s\n", status.DeliveredAt)
} else if status.Status.IsError() {
    fmt.Printf("Delivery failed: %s\n", *status.ErrorMessage)
}
```

## Security

The SMS framework implements multiple security layers:

- **Input Validation**: All phone numbers and message content are validated
- **SQL Injection Protection**: Parameterized queries and input sanitization
- **Credential Security**: Environment variables and encrypted storage
- **Rate Limiting**: Prevent abuse and API throttling
- **Audit Logging**: All SMS operations are logged for compliance

## Testing

```bash
# Run unit tests
go test ./pkg/sms/...

# Run integration tests
./scripts/run_sms_tests.sh

# Run with mock provider
SMS_PROVIDER=mock go test ./...

# Test error scenarios
SMS_MOCK_FAILURE_RATE=1.0 go test ./...
```

## Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

### Development Setup

```bash
# Clone repository
git clone https://github.com/Heirloomz/sms-abstraction-framework-library.git
cd backend

# Install dependencies
go mod download

# Run tests
go test ./...

# Build CLI
cd tools
./build_sms_cli.sh
```

## Documentation

- [Quick Start Guide](QUICKSTART.md) - Get started in 5 minutes
- [Installation Guide](INSTALLATION.md) - Detailed installation instructions
- [Configuration Guide](CONFIGURATION.md) - Complete configuration reference
- [API Reference](API_REFERENCE.md) - Full API documentation
- [CLI Guide](CLI_GUIDE.md) - Command-line tool usage
- [Architecture](ARCHITECTURE.md) - System design and architecture
- [Provider Development](PROVIDER_DEVELOPMENT.md) - Build custom providers
- [Deployment Guide](DEPLOYMENT.md) - Production deployment
- [Troubleshooting](TROUBLESHOOTING.md) - Common issues and solutions

## License

This project is licensed under the MIT License - see the [LICENSE](../../LICENSE) file for details.

## Support

- 📧 Email: support@heirloomz.com
- 💬 Discord: [Join our community](https://discord.gg/heirloomz)
- 📖 Documentation: [docs.heirloomz.com](https://docs.heirloomz.com)
- 🐛 Issues: [GitHub Issues](https://github.com/Heirloomz/sms-abstraction-framework-library/issues)