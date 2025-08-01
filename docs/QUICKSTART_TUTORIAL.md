# Quickstart Tutorial - Send Your First SMS in 5 Minutes

This hands-on tutorial will guide you through sending your first SMS message using the Heirloom SMS Abstraction Framework.

## What You'll Learn

By the end of this tutorial, you'll be able to:
- Install the Heirloom CLI
- Send SMS messages using mock and real providers
- Check message delivery status
- Configure providers for production use

## Prerequisites

- A computer running Linux, macOS, or Windows
- Internet connection
- 5 minutes of your time

## Step 1: Install Heirloom CLI (1 minute)

### Quick Installation

Choose your platform:

#### Linux/macOS
```bash
curl -fsSL https://install.heirloom-sms.dev | bash
```

#### Windows (PowerShell as Administrator)
```powershell
iwr -useb https://install.heirloom-sms.dev/windows | iex
```

#### Manual Installation (Alternative)
```bash
# Download for your platform
curl -L https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-amd64 -o heirloom-cli
chmod +x heirloom-cli
sudo mv heirloom-cli /usr/local/bin/
```

### Verify Installation
```bash
heirloom-cli --version
```

Expected output:
```
Heirloom SMS Framework CLI v1.0.0
```

## Step 2: Send Your First SMS with Mock Provider (1 minute)

The mock provider simulates SMS sending without actually sending messages or requiring API keys.

```bash
heirloom-cli sms send \
  --to "+1234567890" \
  --message "Hello from Heirloom SMS Framework! This is my first message." \
  --provider mock
```

Expected output:
```
✅ SMS sent successfully!
Message ID: mock_msg_001
Provider: Mock
To: +1234567890
Status: sent
Cost: $0.00
```

### Check Message Status
```bash
heirloom-cli sms status --message-id mock_msg_001
```

Expected output:
```
Message Status: delivered
Sent At: 2024-01-15 10:30:45
Delivered At: 2024-01-15 10:30:46
Provider: Mock
Cost: $0.00
```

🎉 **Congratulations!** You've sent your first SMS message!

## Step 3: Try Different Message Types (1 minute)

### Send a High Priority Message
```bash
heirloom-cli sms send \
  --to "+1234567890" \
  --message "URGENT: This is a high priority message!" \
  --provider mock \
  --priority high
```

### Send an OTP Message
```bash
heirloom-cli sms send \
  --to "+1234567890" \
  --message "Your verification code is: 123456" \
  --provider mock \
  --type otp
```

### Send a Message with Custom Metadata
```bash
heirloom-cli sms send \
  --to "+1234567890" \
  --message "Welcome to our service!" \
  --provider mock \
  --metadata '{"campaign":"welcome","user_id":"12345"}'
```

## Step 4: Explore SMS Features (1 minute)

### List Recent Messages
```bash
heirloom-cli sms list --limit 5
```

### Validate a Phone Number
```bash
heirloom-cli sms validate --phone "+1234567890"
```

Expected output:
```
✅ Phone number is valid
Number: +1234567890
Country: US
Carrier: Mock Carrier
Type: mobile
Valid: true
```

### Test Provider Health
```bash
heirloom-cli test health --provider mock
```

Expected output:
```
✅ Mock SMS Provider - Healthy
Response Time: 1ms
Status: operational
Features: SMS, validation, delivery tracking
```

## Step 5: Set Up Twilio for Real SMS (1 minute)

To send real SMS messages, you'll need a Twilio account and API credentials.

### Get Twilio Credentials
1. Sign up at [twilio.com](https://www.twilio.com)
2. Get your Account SID and Auth Token from the dashboard
3. Purchase a phone number

### Configure Twilio
```bash
# Set Twilio credentials (replace with your actual values)
heirloom-cli config set --provider sms --key twilio_account_sid --value "ACxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
heirloom-cli config set --provider sms --key twilio_auth_token --value "your_auth_token_here"
heirloom-cli config set --provider sms --key twilio_phone_number --value "+1234567890"
```

### Send a Real SMS
```bash
heirloom-cli sms send \
  --to "+1234567890" \
  --message "Hello! This is a real SMS from Heirloom Framework." \
  --provider twilio
```

### Verify Configuration
```bash
heirloom-cli config show --provider sms
```

## Step 6: Explore Advanced Features (1 minute)

### Bulk SMS Sending
Create a file called `contacts.csv`:
```csv
phone,name,message
+1234567890,John,Hello John!
+1987654321,Jane,Hello Jane!
```

Send bulk messages:
```bash
heirloom-cli sms bulk --file contacts.csv --provider mock
```

### Interactive Mode
```bash
heirloom-cli sms interactive
```

This opens an interactive SMS console where you can:
- Send messages with tab completion
- View real-time delivery status
- Switch providers dynamically

### Template Messages
```bash
heirloom-cli sms send \
  --to "+1234567890" \
  --template "Hello {{.Name}}, your order #{{.OrderID}} is ready!" \
  --data '{"Name":"John","OrderID":"12345"}' \
  --provider mock
```

## What's Next?

### Learn More
- **[Complete CLI Guide](CLI_GUIDE.md)** - All available commands and options
- **[Configuration Guide](CONFIGURATION.md)** - Detailed provider setup
- **[API Reference](API_REFERENCE.md)** - Integrate with Go applications

### Try Voice Calls
```bash
# Set up VAPI for voice calls
heirloom-cli config set --provider voice --key vapi_api_key --value "your_vapi_key"

# Make a voice call with AI assistant
heirloom-cli voice call --to "+1234567890" --assistant default --provider vapi
```

### Production Deployment
- **[Installation Guide](../../INSTALLATION.md)** - Production deployment options
- **[Docker Guide](../../deploy/docker/)** - Container deployment
- **[Kubernetes Guide](../../deploy/kubernetes/)** - Kubernetes deployment

## Common Commands Reference

### SMS Commands
```bash
# Send SMS
heirloom-cli sms send --to "+1234567890" --message "Hello" --provider mock

# Check status
heirloom-cli sms status --message-id <id>

# List messages
heirloom-cli sms list --limit 10

# Validate phone
heirloom-cli sms validate --phone "+1234567890"

# Bulk send
heirloom-cli sms bulk --file contacts.csv
```

### Configuration Commands
```bash
# Show configuration
heirloom-cli config show

# Set configuration
heirloom-cli config set --key <key> --value <value>

# Validate configuration
heirloom-cli config validate

# Export configuration
heirloom-cli config export --format yaml
```

### Testing Commands
```bash
# Health check
heirloom-cli test health --all

# Test provider
heirloom-cli test provider --name twilio

# Integration test
heirloom-cli test integration --provider mock
```

## Troubleshooting

### Command Not Found
```bash
# Check if heirloom-cli is in PATH
which heirloom-cli

# If not found, add to PATH
export PATH="/usr/local/bin:$PATH"
```

### Permission Denied
```bash
# Install to user directory instead of system
mkdir -p ~/bin
mv heirloom-cli ~/bin/
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

### Configuration Issues
```bash
# Reset configuration
heirloom-cli config reset

# Show configuration location
heirloom-cli config path

# Validate configuration
heirloom-cli config validate
```

### Provider Issues
```bash
# Test provider health
heirloom-cli test health --provider twilio

# Debug provider connection
heirloom-cli debug provider --name twilio

# Check logs
heirloom-cli logs --level debug --provider twilio
```

## Help and Support

### Getting Help
```bash
# General help
heirloom-cli --help

# Command-specific help
heirloom-cli sms --help
heirloom-cli sms send --help

# Interactive help
heirloom-cli help interactive
```

### Documentation
- **Full Documentation**: [docs/sms/](../)
- **Examples**: [examples/](../examples/)
- **API Reference**: [API_REFERENCE.md](API_REFERENCE.md)
- **Troubleshooting**: [TROUBLESHOOTING.md](TROUBLESHOOTING.md)

### Community
- **GitHub Issues**: [github.com/heirloom/sms-framework/issues](https://github.com/heirloom/sms-framework/issues)
- **Discussions**: [github.com/heirloom/sms-framework/discussions](https://github.com/heirloom/sms-framework/discussions)

## Summary

In this tutorial, you:
1. ✅ Installed the Heirloom CLI
2. ✅ Sent SMS messages using the mock provider
3. ✅ Explored different message types and features
4. ✅ Set up Twilio for real SMS sending
5. ✅ Learned about advanced features like bulk sending and templates

You're now ready to integrate SMS functionality into your applications using the Heirloom SMS Abstraction Framework!

---

**Next recommended reading**: [CLI Guide](CLI_GUIDE.md) for comprehensive command reference.