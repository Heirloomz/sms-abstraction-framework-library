# Provider Setup Guides

This document provides detailed setup instructions for all supported SMS and voice providers in the Heirloom SMS Abstraction Framework.

## Table of Contents

- [Twilio SMS Setup](#twilio-sms-setup)
- [VAPI Voice Setup](#vapi-voice-setup)
- [Mock Provider Setup](#mock-provider-setup)
- [Multi-Provider Configuration](#multi-provider-configuration)
- [Environment-Specific Setup](#environment-specific-setup)
- [Security Best Practices](#security-best-practices)
- [Troubleshooting](#troubleshooting)

## Twilio SMS Setup

Twilio is a leading cloud communications platform that provides SMS, voice, and messaging APIs.

### Prerequisites
- Twilio account ([sign up here](https://www.twilio.com))
- Phone number purchased from Twilio
- Account SID and Auth Token

### Step 1: Get Twilio Credentials

1. **Log in to Twilio Console**
   - Go to [console.twilio.com](https://console.twilio.com)
   - Navigate to Dashboard

2. **Find Your Credentials**
   - Account SID: Found on the main dashboard
   - Auth Token: Click "Show" next to Auth Token on dashboard

3. **Purchase a Phone Number**
   - Go to Phone Numbers → Manage → Buy a number
   - Choose a number that supports SMS
   - Complete the purchase

### Step 2: Configure Using CLI

```bash
# Set Twilio credentials
heirloom-cli config set --provider sms --key twilio_account_sid --value "ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
heirloom-cli config set --provider sms --key twilio_auth_token --value "your_auth_token_here"
heirloom-cli config set --provider sms --key twilio_phone_number --value "+1234567890"

# Optional: Set additional Twilio settings
heirloom-cli config set --provider sms --key twilio_status_callback_url --value "https://your-app.com/webhook"
heirloom-cli config set --provider sms --key twilio_max_price --value "0.05"
heirloom-cli config set --provider sms --key twilio_validity_period --value "14400"
```

### Step 3: Test Configuration

```bash
# Test Twilio connectivity
heirloom-cli test health --provider twilio

# Send a test message
heirloom-cli sms send \
  --to "+1234567890" \
  --message "Test message from Heirloom SMS Framework" \
  --provider twilio

# Validate phone number
heirloom-cli sms validate --phone "+1234567890" --provider twilio
```

### Step 4: Configuration File Setup

Create or update `~/.heirloom/config.yaml`:

```yaml
providers:
  sms:
    default: twilio
    twilio:
      account_sid: "${TWILIO_ACCOUNT_SID}"
      auth_token: "${TWILIO_AUTH_TOKEN}"
      phone_number: "${TWILIO_PHONE_NUMBER}"
      
      # Optional settings
      status_callback_url: "https://your-app.com/sms/webhook"
      max_price: "0.05"
      validity_period: 14400  # 4 hours in seconds
      
      # Rate limiting
      rate_limit:
        requests_per_second: 10
        burst_limit: 50
      
      # Retry settings
      retry:
        max_attempts: 3
        backoff_multiplier: 2
        initial_interval: "1s"
```

### Twilio Advanced Features

#### A2P 10DLC Registration (US Only)
For high-volume SMS in the US, register for A2P 10DLC:

```bash
# Set A2P 10DLC settings
heirloom-cli config set --provider sms --key twilio_messaging_service_sid --value "MGxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
heirloom-cli config set --provider sms --key twilio_use_messaging_service --value "true"
```

#### Short Codes
```bash
# Configure short code
heirloom-cli config set --provider sms --key twilio_short_code --value "12345"
heirloom-cli config set --provider sms --key twilio_use_short_code --value "true"
```

#### International SMS
```bash
# Enable international SMS
heirloom-cli config set --provider sms --key twilio_allow_international --value "true"

# Set country whitelist
heirloom-cli config set --provider sms --key twilio_allowed_countries --value "US,CA,GB,AU"
```

## VAPI Voice Setup

VAPI provides AI-powered voice call capabilities with advanced conversation management.

### Prerequisites
- VAPI account ([sign up here](https://vapi.ai))
- API key from VAPI dashboard
- Phone number (optional, VAPI can provide)

### Step 1: Get VAPI Credentials

1. **Create VAPI Account**
   - Go to [dashboard.vapi.ai](https://dashboard.vapi.ai)
   - Sign up or log in

2. **Generate API Key**
   - Navigate to Settings → API Keys
   - Create a new API key
   - Copy the key securely

3. **Configure Phone Number** (Optional)
   - Go to Phone Numbers
   - Purchase a number or use VAPI's pool

### Step 2: Configure Using CLI

```bash
# Set VAPI credentials
heirloom-cli config set --provider voice --key vapi_api_key --value "your_vapi_api_key_here"
heirloom-cli config set --provider voice --key vapi_phone_number --value "+1234567890"

# Optional: Set webhook URL
heirloom-cli config set --provider voice --key vapi_webhook_url --value "https://your-app.com/voice/webhook"
```

### Step 3: Create Voice Assistant

```bash
# Create a basic assistant configuration
cat > ~/.heirloom/assistants/default.yaml << EOF
name: "Default Assistant"
first_message: "Hello! How can I help you today?"
model:
  provider: "openai"
  model: "gpt-3.5-turbo"
  temperature: 0.7
voice:
  provider: "elevenlabs"
  voice_id: "21m00Tcm4TlvDq8ikWAM"
transcriber:
  provider: "deepgram"
  model: "nova-2"
  language: "en-US"
EOF

# Register the assistant
heirloom-cli voice assistant create --file ~/.heirloom/assistants/default.yaml
```

### Step 4: Test Configuration

```bash
# Test VAPI connectivity
heirloom-cli test health --provider vapi

# Make a test call
heirloom-cli voice call \
  --to "+1234567890" \
  --assistant default \
  --provider vapi

# List call history
heirloom-cli voice list --limit 5
```

### Step 5: Configuration File Setup

Update `~/.heirloom/config.yaml`:

```yaml
providers:
  voice:
    default: vapi
    vapi:
      api_key: "${VAPI_API_KEY}"
      phone_number: "${VAPI_PHONE_NUMBER}"
      webhook_url: "https://your-app.com/voice/webhook"
      
      # Default assistant settings
      default_assistant: "default"
      
      # Call settings
      max_duration: 1800  # 30 minutes
      recording_enabled: true
      transcription_enabled: true
      
      # Rate limiting
      rate_limit:
        calls_per_minute: 30
        concurrent_calls: 10
```

### VAPI Advanced Features

#### Custom Voice Models
```yaml
assistants:
  customer_support:
    name: "Customer Support Assistant"
    model:
      provider: "openai"
      model: "gpt-4"
      system_message: "You are a helpful customer support representative."
    voice:
      provider: "elevenlabs"
      voice_id: "custom_voice_id"
      stability: 0.5
      similarity_boost: 0.8
```

#### Function Calling
```yaml
assistants:
  booking_assistant:
    name: "Booking Assistant"
    functions:
      - name: "book_appointment"
        description: "Book an appointment for the customer"
        parameters:
          type: "object"
          properties:
            date:
              type: "string"
              description: "Appointment date (YYYY-MM-DD)"
            time:
              type: "string"
              description: "Appointment time (HH:MM)"
```

## Mock Provider Setup

The mock provider simulates SMS and voice functionality for testing and development.

### Configuration

```bash
# Set mock provider as default
heirloom-cli config set --provider sms --key default --value mock
heirloom-cli config set --provider voice --key default --value mock

# Configure mock behavior
heirloom-cli config set --provider sms --key mock_simulate_failures --value "false"
heirloom-cli config set --provider sms --key mock_delivery_delay --value "1s"
heirloom-cli config set --provider voice --key mock_call_duration --value "30s"
```

### Configuration File

```yaml
providers:
  sms:
    mock:
      # Simulate different behaviors
      simulate_failures: false
      failure_rate: 0.1  # 10% failure rate
      delivery_delay: "1s"
      cost_per_message: "0.01"
      
      # Simulate different message states
      default_status: "sent"
      delivery_simulation: true
      
  voice:
    mock:
      # Simulate call behaviors
      call_duration: "30s"
      simulate_busy: false
      simulate_no_answer: false
      recording_enabled: true
```

### Mock Provider Features

- **Realistic Simulation**: Mimics real provider behavior
- **Configurable Failures**: Test error handling
- **Cost Simulation**: Track simulated costs
- **Status Progression**: Messages move through realistic states
- **No External Dependencies**: Works offline

## Multi-Provider Configuration

Configure multiple providers for failover and load balancing.

### Failover Configuration

```yaml
providers:
  sms:
    strategy: "failover"  # or "round_robin", "least_cost"
    providers:
      - name: "twilio"
        priority: 1
        weight: 100
      - name: "backup_provider"
        priority: 2
        weight: 50
    
    # Failover settings
    failover:
      retry_attempts: 3
      timeout: "30s"
      health_check_interval: "60s"
```

### Load Balancing

```yaml
providers:
  sms:
    strategy: "round_robin"
    providers:
      - name: "twilio"
        weight: 70
        max_requests_per_second: 10
      - name: "provider2"
        weight: 30
        max_requests_per_second: 5
```

### Cost-Based Routing

```yaml
providers:
  sms:
    strategy: "least_cost"
    providers:
      - name: "twilio"
        cost_per_message: "0.0075"
        supported_countries: ["US", "CA", "GB"]
      - name: "international_provider"
        cost_per_message: "0.05"
        supported_countries: ["*"]  # All countries
```

## Environment-Specific Setup

### Development Environment

```yaml
# ~/.heirloom/config.dev.yaml
environment: "development"
log_level: "debug"

providers:
  sms:
    default: mock
  voice:
    default: mock

# Enable debug features
debug:
  enabled: true
  log_requests: true
  simulate_delays: true
```

### Testing Environment

```yaml
# ~/.heirloom/config.test.yaml
environment: "testing"
log_level: "info"

providers:
  sms:
    default: mock
    mock:
      simulate_failures: true
      failure_rate: 0.2
  voice:
    default: mock
    mock:
      simulate_busy: true
      busy_rate: 0.1
```

### Production Environment

```yaml
# ~/.heirloom/config.prod.yaml
environment: "production"
log_level: "warn"

providers:
  sms:
    default: twilio
    twilio:
      account_sid: "${TWILIO_ACCOUNT_SID}"
      auth_token: "${TWILIO_AUTH_TOKEN}"
      phone_number: "${TWILIO_PHONE_NUMBER}"
      
      # Production settings
      rate_limit:
        requests_per_second: 100
        burst_limit: 500
      
      retry:
        max_attempts: 5
        backoff_multiplier: 2

# Security settings
security:
  encrypt_config: true
  log_sanitization: true
  webhook_signature_validation: true
```

### Environment Loading

```bash
# Load specific environment
export HEIRLOOM_ENV=production
heirloom-cli config load

# Or specify config file
heirloom-cli --config ~/.heirloom/config.prod.yaml sms send --to "+1234567890" --message "Hello"
```

## Security Best Practices

### Credential Management

```bash
# Use environment variables
export TWILIO_ACCOUNT_SID="ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export TWILIO_AUTH_TOKEN="your_auth_token"
export VAPI_API_KEY="your_vapi_key"

# Reference in config
heirloom-cli config set --provider sms --key twilio_account_sid --value "${TWILIO_ACCOUNT_SID}"
```

### Configuration Encryption

```bash
# Encrypt configuration file
heirloom-cli config encrypt --file ~/.heirloom/config.yaml

# Decrypt for use
heirloom-cli config decrypt --file ~/.heirloom/config.yaml.enc
```

### Webhook Security

```yaml
security:
  webhook_signature_validation: true
  webhook_timeout: "30s"
  allowed_webhook_ips:
    - "54.88.0.0/16"    # Twilio IPs
    - "54.94.0.0/16"    # Twilio IPs
```

### Rate Limiting

```yaml
rate_limiting:
  global:
    requests_per_minute: 1000
    burst_limit: 100
  
  per_provider:
    twilio:
      requests_per_second: 10
      daily_limit: 10000
```

## Troubleshooting

### Common Issues

#### Authentication Errors
```bash
# Verify credentials
heirloom-cli config show --provider sms
heirloom-cli test auth --provider twilio

# Reset credentials
heirloom-cli config reset --provider sms --key twilio_auth_token
```

#### Network Connectivity
```bash
# Test connectivity
heirloom-cli test connectivity --provider twilio
heirloom-cli debug network --host api.twilio.com

# Check proxy settings
export HTTP_PROXY=http://proxy.company.com:8080
export HTTPS_PROXY=http://proxy.company.com:8080
```

#### Rate Limiting
```bash
# Check rate limit status
heirloom-cli debug rate-limits --provider twilio

# Adjust rate limits
heirloom-cli config set --provider sms --key twilio_rate_limit_rps --value "5"
```

#### Webhook Issues
```bash
# Test webhook endpoint
heirloom-cli test webhook --url "https://your-app.com/webhook"

# Validate webhook signatures
heirloom-cli debug webhook --provider twilio --signature "signature_here"
```

### Debug Commands

```bash
# General debugging
heirloom-cli debug info
heirloom-cli debug config
heirloom-cli debug providers

# Provider-specific debugging
heirloom-cli debug provider --name twilio
heirloom-cli debug provider --name vapi

# Network debugging
heirloom-cli debug network --provider twilio
heirloom-cli debug logs --provider twilio --level debug
```

### Log Analysis

```bash
# View recent logs
heirloom-cli logs --tail 100

# Filter by provider
heirloom-cli logs --provider twilio --level error

# Export logs
heirloom-cli logs --export --format json --file debug.json
```

## Getting Help

### Documentation
- [Configuration Reference](CONFIGURATION.md)
- [CLI Guide](CLI_GUIDE.md)
- [API Reference](API_REFERENCE.md)
- [Troubleshooting Guide](TROUBLESHOOTING.md)

### Support Commands
```bash
# Interactive help
heirloom-cli help

# Provider-specific help
heirloom-cli sms --help
heirloom-cli voice --help

# Configuration help
heirloom-cli config --help
```

### Community Support
- GitHub Issues: [Report bugs and feature requests](https://github.com/heirloom/sms-framework/issues)
- Discussions: [Community discussions](https://github.com/heirloom/sms-framework/discussions)
- Documentation: [Complete documentation](../)

---

This setup guide should help you configure all supported providers. For additional help, use the built-in help system or refer to the complete documentation.