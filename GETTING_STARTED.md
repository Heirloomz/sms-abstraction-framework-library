# Getting Started with Heirloom SMS Abstraction Framework

Welcome to the Heirloom SMS Abstraction Framework! This guide will help you get up and running quickly with sending SMS messages and making voice calls through our unified API.

## Quick Start (5 Minutes)

### 1. Installation

Choose your preferred installation method:

#### Option A: Download Binary (Recommended)
```bash
# Download the latest release for your platform
curl -L https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-amd64 -o heirloom-cli
chmod +x heirloom-cli
sudo mv heirloom-cli /usr/local/bin/
```

#### Option B: Build from Source
```bash
git clone https://github.com/heirloom/sms-framework.git
cd sms-framework/backend
go build -o heirloom-cli cmd/cli/main.go
```

#### Option C: Docker
```bash
docker pull heirloom/sms-framework:latest
docker run -it heirloom/sms-framework:latest heirloom-cli --help
```

### 2. Verify Installation
```bash
heirloom-cli --version
heirloom-cli --help
```

### 3. Send Your First SMS

#### Using Mock Provider (No Setup Required)
```bash
# Send a test SMS using the mock provider
heirloom-cli sms send \
  --to "+1234567890" \
  --message "Hello from Heirloom SMS Framework!" \
  --provider mock

# Check the message status
heirloom-cli sms status --message-id <message-id-from-above>
```

#### Using Twilio (Production Ready)
```bash
# Configure Twilio (one-time setup)
heirloom-cli config set --provider sms --key twilio_account_sid --value "your_account_sid"
heirloom-cli config set --provider sms --key twilio_auth_token --value "your_auth_token"
heirloom-cli config set --provider sms --key twilio_phone_number --value "+1234567890"

# Send a real SMS
heirloom-cli sms send \
  --to "+1234567890" \
  --message "Hello from Heirloom!" \
  --provider twilio
```

### 4. Make Your First Voice Call

```bash
# Configure VAPI for voice calls
heirloom-cli config set --provider voice --key vapi_api_key --value "your_vapi_key"

# Make a voice call with AI assistant
heirloom-cli voice call \
  --to "+1234567890" \
  --assistant default \
  --provider vapi
```

## What's Next?

- [Complete Installation Guide](INSTALLATION.md) - Detailed installation for all platforms
- [Configuration Guide](docs/sms/CONFIGURATION.md) - Configure providers and settings
- [CLI Guide](docs/sms/CLI_GUIDE.md) - Complete CLI reference
- [API Reference](docs/sms/API_REFERENCE.md) - Integration with Go applications

## Common Use Cases

### 1. Marketing Campaigns
```bash
# Send bulk SMS from a CSV file
heirloom-cli sms bulk --file contacts.csv --template "Hello {{.Name}}, special offer for you!"
```

### 2. Customer Support
```bash
# Interactive voice call with AI assistant
heirloom-cli voice call --to "+1234567890" --assistant customer-support --interactive
```

### 3. System Notifications
```bash
# Send system alerts
heirloom-cli sms send --to "+1234567890" --message "Server alert: High CPU usage detected" --priority high
```

### 4. Two-Factor Authentication
```bash
# Send OTP code
heirloom-cli sms send --to "+1234567890" --message "Your verification code is: 123456" --type otp
```

## Provider Comparison

| Feature | Mock Provider | Twilio | VAPI Voice |
|---------|--------------|---------|------------|
| SMS Messages | ✅ (Simulated) | ✅ | ❌ |
| Voice Calls | ✅ (Simulated) | ✅ | ✅ |
| AI Assistants | ✅ (Simulated) | ❌ | ✅ |
| Cost | Free | Pay-per-use | Pay-per-use |
| Setup Required | None | Account + API Keys | Account + API Keys |
| Production Ready | No (Testing only) | Yes | Yes |

## Key Features

- 🔄 **Provider Abstraction**: Switch between SMS/Voice providers without code changes
- 🛡️ **Enterprise Security**: Input validation, rate limiting, compliance features
- 📊 **Monitoring**: Built-in logging, metrics, and health checks
- 🧪 **Testing**: Mock providers for development and testing
- 📱 **Multi-Channel**: SMS, Voice, and AI assistant integration
- 🌐 **Global**: International phone number support
- 📈 **Scalable**: Handle high-volume messaging and calling
- 🔧 **Configurable**: Flexible configuration for different environments

## Support

- **Documentation**: [docs/sms/](docs/sms/)
- **Examples**: [docs/sms/examples/](docs/sms/examples/)
- **CLI Help**: `heirloom-cli --help`
- **API Reference**: [docs/sms/API_REFERENCE.md](docs/sms/API_REFERENCE.md)
- **Troubleshooting**: [docs/sms/TROUBLESHOOTING.md](docs/sms/TROUBLESHOOTING.md)

## Migration from Existing Systems

If you're migrating from an existing SMS system:

- [Heirloom Migration Guide](HEIRLOOM_SMS_MIGRATION_GUIDE.md) - For existing Heirloom users
- [General Migration Guide](docs/sms/MIGRATION.md) - For other systems

Welcome to the Heirloom SMS Abstraction Framework! 🎉