# Configuration Guide

This guide covers all configuration options for the SMS Abstraction Framework, including environment variables, configuration files, provider-specific settings, and advanced features.

## Table of Contents

- [Configuration Overview](#configuration-overview)
- [Configuration Methods](#configuration-methods)
- [Environment Variables](#environment-variables)
- [Configuration Files](#configuration-files)
- [Provider Configuration](#provider-configuration)
  - [Twilio Configuration](#twilio-configuration)
  - [VAPI Configuration](#vapi-configuration)
  - [Mock Provider Configuration](#mock-provider-configuration)
- [Database Configuration](#database-configuration)
- [Security Configuration](#security-configuration)
- [Advanced Features](#advanced-features)
- [Configuration Validation](#configuration-validation)
- [Best Practices](#best-practices)

## Configuration Overview

The SMS Framework supports multiple configuration methods to suit different deployment scenarios:

1. **Environment Variables** - Ideal for containers and cloud deployments
2. **Configuration Files** - Better for complex configurations and local development
3. **Command-line Flags** - Override any setting at runtime
4. **Code-based Configuration** - Programmatic configuration in your application

Configuration precedence (highest to lowest):
1. Command-line flags
2. Environment variables
3. Configuration files
4. Default values

## Configuration Methods

### Quick Configuration

```bash
# Minimal configuration for Twilio
export SMS_PROVIDER=twilio
export TWILIO_ACCOUNT_SID="ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export TWILIO_AUTH_TOKEN="your_auth_token"
export TWILIO_FROM_NUMBER="+1234567890"

# That's it! You can now send SMS messages
```

### Full Configuration Example

```bash
# Provider Selection
export SMS_PROVIDER=twilio                    # Primary provider
export SMS_FALLBACK_PROVIDER=mock            # Fallback provider

# Twilio Settings
export TWILIO_ACCOUNT_SID="ACxxxxxx"
export TWILIO_AUTH_TOKEN="auth_token"
export TWILIO_FROM_NUMBER="+1234567890"
export TWILIO_STATUS_CALLBACK_URL="https://api.example.com/webhooks/sms/status"
export TWILIO_RATE_LIMIT_RPS=10
export TWILIO_MAX_RETRIES=3
export TWILIO_TIMEOUT=30s

# Database
export DATABASE_URL="postgres://user:pass@localhost:5432/smsdb?sslmode=require"
export DATABASE_MAX_CONNECTIONS=25
export DATABASE_CONNECTION_TIMEOUT=10s

# Logging
export SMS_LOG_LEVEL=info
export SMS_LOG_FORMAT=json
export SMS_LOG_OUTPUT=stdout
export SMS_ENABLE_DEBUG=false

# Security
export SMS_ENCRYPTION_KEY="base64_encoded_32_byte_key"
export SMS_API_KEY="your_api_key_for_webhooks"
export SMS_ALLOWED_IPS="192.168.1.0/24,10.0.0.0/8"

# Features
export SMS_ENABLE_TEMPLATES=true
export SMS_ENABLE_DELIVERY_TRACKING=true
export SMS_ENABLE_PHONE_VALIDATION=true
export SMS_ENABLE_RATE_LIMITING=true
```

## Environment Variables

### Core Settings

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SMS_PROVIDER` | Primary SMS provider (twilio, vapi, mock) | twilio | No |
| `SMS_FALLBACK_PROVIDER` | Fallback provider if primary fails | none | No |
| `SMS_CONFIG_FILE` | Path to configuration file | ~/.sms-cli/config.yaml | No |
| `SMS_ENABLE_LOGGING` | Enable logging | true | No |
| `SMS_LOG_LEVEL` | Log level (debug, info, warn, error) | info | No |
| `SMS_LOG_FORMAT` | Log format (json, text) | text | No |

### Twilio Provider

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `TWILIO_ACCOUNT_SID` | Twilio Account SID | - | Yes |
| `TWILIO_AUTH_TOKEN` | Twilio Auth Token | - | Yes |
| `TWILIO_FROM_NUMBER` | Default sender phone number | - | Yes |
| `TWILIO_MESSAGING_SERVICE_SID` | Messaging Service SID (optional) | - | No |
| `TWILIO_STATUS_CALLBACK_URL` | Webhook URL for delivery status | - | No |
| `TWILIO_RATE_LIMIT_RPS` | Requests per second limit | 10 | No |
| `TWILIO_MAX_RETRIES` | Maximum retry attempts | 3 | No |
| `TWILIO_TIMEOUT` | Request timeout | 30s | No |
| `TWILIO_EDGE` | Twilio Edge location | - | No |
| `TWILIO_REGION` | Twilio Region | - | No |

### VAPI Provider

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `VAPI_API_KEY` | VAPI API Key | - | Yes |
| `VAPI_PHONE_NUMBER` | VAPI phone number for calls | - | Yes |
| `VAPI_WEBHOOK_URL` | Webhook URL for call events | - | No |
| `VAPI_VOICE` | Voice selection | emma | No |
| `VAPI_MODEL` | AI model to use | gpt-4 | No |
| `VAPI_TEMPERATURE` | AI temperature (0.0-1.0) | 0.7 | No |
| `VAPI_MAX_DURATION` | Maximum call duration | 600s | No |
| `VAPI_RATE_LIMIT_RPS` | Requests per second limit | 5 | No |

### Mock Provider

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SMS_MOCK_ENABLED` | Enable mock provider | false | No |
| `SMS_MOCK_FAILURE_RATE` | Simulated failure rate (0.0-1.0) | 0.0 | No |
| `SMS_MOCK_DELIVERY_DELAY` | Simulated delivery delay | 2s | No |
| `SMS_MOCK_RATE_LIMIT_RPS` | Simulated rate limit | 100 | No |
| `SMS_MOCK_SUPPORTED_NUMBERS` | Comma-separated valid numbers | - | No |
| `SMS_MOCK_WEBHOOK_URL` | Mock webhook endpoint | - | No |

### Database Configuration

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DATABASE_URL` | PostgreSQL connection URL | - | No* |
| `DATABASE_HOST` | Database host | localhost | No |
| `DATABASE_PORT` | Database port | 5432 | No |
| `DATABASE_USER` | Database user | postgres | No |
| `DATABASE_PASSWORD` | Database password | - | No |
| `DATABASE_NAME` | Database name | smsdb | No |
| `DATABASE_SSL_MODE` | SSL mode (disable, require, verify-full) | require | No |
| `DATABASE_MAX_CONNECTIONS` | Maximum connections | 25 | No |
| `DATABASE_CONNECTION_TIMEOUT` | Connection timeout | 10s | No |

\* Required if using database features

## Configuration Files

### YAML Configuration

Create `~/.sms-cli/config.yaml`:

```yaml
# SMS Provider Configuration
sms:
  provider: twilio
  fallback_provider: mock
  enable_logging: true
  log_level: info
  log_format: json

# Provider Configurations
providers:
  twilio:
    account_sid: ${TWILIO_ACCOUNT_SID}
    auth_token: ${TWILIO_AUTH_TOKEN}
    from_number: "+1234567890"
    messaging_service_sid: "MGxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    status_callback_url: "https://api.example.com/webhooks/sms/status"
    rate_limit_rps: 10
    max_retries: 3
    timeout: "30s"
    edge: "ashburn"
    region: "us1"
    
  vapi:
    api_key: ${VAPI_API_KEY}
    phone_number: "+1234567890"
    webhook_url: "https://api.example.com/webhooks/vapi"
    voice: "emma"
    model: "gpt-4"
    temperature: 0.7
    max_duration: "600s"
    
  mock:
    enabled: true
    failure_rate: 0.1
    delivery_delay: "2s"
    rate_limit_rps: 100
    supported_numbers:
      - "+1234567890"
      - "+0987654321"

# Database Configuration
database:
  url: ${DATABASE_URL}
  # Or use individual settings
  host: localhost
  port: 5432
  user: postgres
  password: ${DATABASE_PASSWORD}
  name: smsdb
  ssl_mode: require
  max_connections: 25
  connection_timeout: "10s"
  
  # Migration settings
  migrations:
    auto_migrate: true
    migrations_path: "./migrations"

# Security Settings
security:
  encryption_key: ${SMS_ENCRYPTION_KEY}
  api_key: ${SMS_API_KEY}
  allowed_ips:
    - "192.168.1.0/24"
    - "10.0.0.0/8"
  rate_limiting:
    enabled: true
    requests_per_minute: 60
    burst: 10

# Feature Flags
features:
  templates: true
  delivery_tracking: true
  phone_validation: true
  rate_limiting: true
  webhooks: true
  message_queue: true
  analytics: true

# Template Configuration
templates:
  directory: "./templates"
  cache_duration: "1h"
  strict_mode: false
  
  # Predefined templates
  definitions:
    - id: "welcome"
      name: "Welcome Message"
      body: "Welcome {{.Name}}! Your account is now active."
      
    - id: "verification"
      name: "Verification Code"
      body: "Your verification code is: {{.Code}}"
      
    - id: "reminder"
      name: "Appointment Reminder"
      body: "Hi {{.Name}}, this is a reminder about your appointment on {{.Date}} at {{.Time}}."

# Webhook Configuration
webhooks:
  delivery_status:
    endpoint: "/webhooks/sms/status"
    auth_type: "bearer"
    auth_token: ${WEBHOOK_AUTH_TOKEN}
    retry_attempts: 3
    retry_delay: "5s"
    
  inbound_messages:
    endpoint: "/webhooks/sms/inbound"
    process_async: true
    queue_size: 1000

# Performance Tuning
performance:
  worker_pool_size: 10
  queue_buffer_size: 1000
  batch_size: 100
  flush_interval: "5s"
  
# Monitoring
monitoring:
  metrics:
    enabled: true
    endpoint: "/metrics"
    include_provider_metrics: true
    
  health_check:
    enabled: true
    endpoint: "/health"
    include_provider_status: true
```

### JSON Configuration

Alternative `config.json`:

```json
{
  "sms": {
    "provider": "twilio",
    "fallback_provider": "mock",
    "enable_logging": true,
    "log_level": "info"
  },
  "providers": {
    "twilio": {
      "account_sid": "${TWILIO_ACCOUNT_SID}",
      "auth_token": "${TWILIO_AUTH_TOKEN}",
      "from_number": "+1234567890",
      "rate_limit_rps": 10
    }
  },
  "database": {
    "url": "${DATABASE_URL}"
  },
  "features": {
    "templates": true,
    "delivery_tracking": true
  }
}
```

### TOML Configuration

Alternative `config.toml`:

```toml
[sms]
provider = "twilio"
fallback_provider = "mock"
enable_logging = true
log_level = "info"

[providers.twilio]
account_sid = "${TWILIO_ACCOUNT_SID}"
auth_token = "${TWILIO_AUTH_TOKEN}"
from_number = "+1234567890"
rate_limit_rps = 10

[database]
url = "${DATABASE_URL}"

[features]
templates = true
delivery_tracking = true
```

## Provider Configuration

### Twilio Configuration

#### Basic Setup

```bash
# Minimum required
export TWILIO_ACCOUNT_SID="ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export TWILIO_AUTH_TOKEN="your_auth_token"
export TWILIO_FROM_NUMBER="+1234567890"
```

#### Advanced Settings

```yaml
providers:
  twilio:
    # Credentials
    account_sid: ${TWILIO_ACCOUNT_SID}
    auth_token: ${TWILIO_AUTH_TOKEN}
    
    # Sender Configuration
    from_number: "+1234567890"              # Single number
    # OR use Messaging Service for multiple numbers
    messaging_service_sid: "MGxxxxxxxxxx"   # Handles number pool
    
    # Geographic Configuration
    edge: "ashburn"                         # Edge location for lower latency
    region: "us1"                          # Specific region
    
    # Webhook Configuration
    status_callback_url: "https://api.example.com/webhooks/sms/status"
    status_callback_method: "POST"
    
    # Performance
    rate_limit_rps: 10                     # 10 requests per second
    max_retries: 3                         # Retry failed requests
    timeout: "30s"                         # Request timeout
    connection_pool_size: 100              # HTTP connection pool
    
    # Features
    validate_ssl: true                     # Validate SSL certificates
    use_messaging_service: false           # Use Messaging Service API
    smart_encoding: true                   # Optimize message encoding
    
    # Subaccount (optional)
    subaccount_sid: "ACyyyyyyyyyyyyyyyyyy" # Use subaccount
```

### VAPI Configuration

#### Voice-to-SMS Setup

```yaml
providers:
  vapi:
    # Credentials
    api_key: ${VAPI_API_KEY}
    
    # Phone Configuration
    phone_number: "+1234567890"            # Your VAPI number
    caller_id: "Heirloomz"                 # Caller ID name
    
    # AI Configuration
    model: "gpt-4"                         # AI model
    voice: "emma"                          # Voice selection
    language: "en-US"                      # Language code
    temperature: 0.7                       # Response creativity
    
    # Call Settings
    max_duration: "600s"                   # 10 minute max
    first_message: "Hello! This is your automated assistant."
    end_call_message: "Thank you for calling. Goodbye!"
    
    # Webhook Configuration
    webhook_url: "https://api.example.com/webhooks/vapi"
    webhook_events:
      - "call.started"
      - "call.ended"
      - "transcript.ready"
      
    # Advanced Settings
    interruption_threshold: 100            # ms before interruption
    ambient_sound: "office"                # Background sound
    backchannel_frequency: 2000            # ms between "uh-huh"
    
    # SMS Fallback
    sms_fallback_enabled: true
    sms_fallback_provider: "twilio"
```

### Mock Provider Configuration

#### Testing Setup

```yaml
providers:
  mock:
    # Basic Settings
    enabled: true
    failure_rate: 0.1                      # 10% failure rate
    delivery_delay: "2s"                   # 2 second delay
    
    # Behavior Simulation
    simulate_errors: true
    error_codes:
      - code: "21608"                      # Invalid number
        rate: 0.05
      - code: "30003"                      # Network error
        rate: 0.02
      - code: "30008"                      # Rate limit
        rate: 0.03
        
    # Response Simulation
    delivery_patterns:
      immediate: 0.7                       # 70% delivered immediately
      delayed: 0.2                         # 20% delayed delivery
      failed: 0.1                          # 10% failed
      
    # Supported Numbers
    supported_numbers:
      - "+1234567890"
      - "+0987654321"
    invalid_numbers:
      - "+1111111111"
      
    # Cost Simulation
    simulate_costs: true
    cost_per_message: 0.0075               # $0.0075 per message
    
    # Rate Limiting
    rate_limit_rps: 100
    burst_limit: 200
```

## Database Configuration

### PostgreSQL Setup

```yaml
database:
  # Connection URL (preferred)
  url: "postgres://user:pass@localhost:5432/smsdb?sslmode=require&pool_size=25"
  
  # Or individual settings
  host: localhost
  port: 5432
  user: smsuser
  password: ${DATABASE_PASSWORD}
  name: smsdb
  
  # Connection Pool
  max_connections: 25
  min_connections: 5
  connection_timeout: "10s"
  idle_timeout: "900s"
  max_lifetime: "1h"
  
  # SSL/TLS
  ssl_mode: require                        # disable, require, verify-ca, verify-full
  ssl_cert: "/path/to/client-cert.pem"
  ssl_key: "/path/to/client-key.pem"
  ssl_root_cert: "/path/to/ca-cert.pem"
  
  # Performance
  statement_cache_size: 1000
  enable_prepared_statements: true
  
  # Migrations
  migrations:
    auto_migrate: true
    migrations_path: "./migrations"
    migration_table: "schema_migrations"
```

### Table Schema

The framework automatically creates these tables:

```sql
-- SMS Messages
CREATE TABLE sms_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL,
    message_id VARCHAR(255) UNIQUE,
    from_number VARCHAR(50) NOT NULL,
    to_number VARCHAR(50) NOT NULL,
    body TEXT NOT NULL,
    status VARCHAR(50) NOT NULL,
    direction VARCHAR(20) DEFAULT 'outbound',
    cost DECIMAL(10, 4),
    currency VARCHAR(10),
    error_code VARCHAR(50),
    error_message TEXT,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    delivered_at TIMESTAMP WITH TIME ZONE
);

-- SMS Templates
CREATE TABLE sms_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    variables JSONB,
    category VARCHAR(100),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Phone Number Validation Cache
CREATE TABLE phone_validations (
    phone_number VARCHAR(50) PRIMARY KEY,
    is_valid BOOLEAN NOT NULL,
    is_mobile BOOLEAN,
    carrier_name VARCHAR(255),
    carrier_type VARCHAR(50),
    country_code VARCHAR(10),
    country_name VARCHAR(255),
    validated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE
);
```

## Security Configuration

### Encryption

```yaml
security:
  # Data Encryption
  encryption:
    enabled: true
    algorithm: "AES-256-GCM"
    key: ${SMS_ENCRYPTION_KEY}             # Base64 encoded 32-byte key
    encrypt_fields:
      - "phone_number"
      - "message_body"
      - "auth_tokens"
      
  # API Security
  api:
    auth_type: "bearer"                    # bearer, basic, api_key
    api_key: ${SMS_API_KEY}
    api_key_header: "X-API-Key"
    enable_rate_limiting: true
    rate_limit_per_minute: 60
    
  # IP Whitelisting
  ip_whitelist:
    enabled: true
    allowed_ips:
      - "192.168.1.0/24"
      - "10.0.0.0/8"
    allowed_domains:
      - "*.example.com"
      
  # Webhook Security
  webhooks:
    validate_signatures: true
    signature_header: "X-SMS-Signature"
    signature_algorithm: "HMAC-SHA256"
    replay_protection: true
    replay_window: "300s"
```

### Compliance

```yaml
compliance:
  # GDPR Compliance
  gdpr:
    enabled: true
    data_retention_days: 365
    auto_delete_expired: true
    anonymize_on_delete: true
    
  # A2P 10DLC Compliance
  a2p_10dlc:
    enabled: true
    campaign_id: "CXxxxxxxxxxxxx"
    brand_id: "BXxxxxxxxxxxxx"
    use_case: "2FA"
    
  # Opt-out Management
  opt_out:
    enabled: true
    keywords:
      - "STOP"
      - "UNSUBSCRIBE"
      - "CANCEL"
    response_message: "You have been unsubscribed. Reply START to resubscribe."
    
  # Content Filtering
  content_filter:
    enabled: true
    block_urls: true
    block_profanity: true
    custom_blocklist:
      - "spam"
      - "phishing"
```

## Advanced Features

### Rate Limiting

```yaml
rate_limiting:
  # Global Rate Limits
  global:
    enabled: true
    requests_per_second: 100
    burst_size: 200
    
  # Per-Provider Limits
  providers:
    twilio:
      requests_per_second: 10
      daily_limit: 10000
    vapi:
      requests_per_second: 5
      concurrent_calls: 10
      
  # Per-Number Limits
  per_number:
    enabled: true
    messages_per_minute: 1
    messages_per_hour: 10
    messages_per_day: 50
    
  # Per-IP Limits
  per_ip:
    enabled: true
    requests_per_minute: 60
    block_duration: "1h"
```

### Message Queue

```yaml
message_queue:
  # Queue Configuration
  enabled: true
  type: "memory"                           # memory, redis, rabbitmq
  
  # Memory Queue
  memory:
    buffer_size: 10000
    workers: 10
    batch_size: 100
    flush_interval: "5s"
    
  # Redis Queue
  redis:
    url: "redis://localhost:6379/0"
    password: ${REDIS_PASSWORD}
    max_retries: 3
    retry_delay: "1s"
    
  # Processing
  processing:
    max_retries: 3
    retry_backoff: "exponential"
    dead_letter_queue: true
    ttl: "24h"
```

### Monitoring and Metrics

```yaml
monitoring:
  # Metrics Collection
  metrics:
    enabled: true
    provider: "prometheus"                 # prometheus, datadog, newrelic
    endpoint: "/metrics"
    interval: "10s"
    
    # Metric Details
    include:
      - messages_sent_total
      - messages_failed_total
      - delivery_rate
      - response_time_histogram
      - provider_errors
      - rate_limit_hits
      
  # Health Checks
  health:
    enabled: true
    endpoint: "/health"
    check_providers: true
    check_database: true
    timeout: "5s"
    
  # Logging
  logging:
    level: "info"                         # debug, info, warn, error
    format: "json"                        # json, text
    output: "stdout"                      # stdout, file, syslog
    file:
      path: "/var/log/sms-framework.log"
      max_size: "100MB"
      max_age: "30d"
      compress: true
      
  # Tracing
  tracing:
    enabled: true
    provider: "jaeger"                    # jaeger, zipkin, datadog
    endpoint: "http://localhost:14268/api/traces"
    sample_rate: 0.1                      # 10% sampling
```

## Configuration Validation

### CLI Validation

```bash
# Validate configuration
sms-cli config validate

# Test configuration
sms-cli config test

# Show current configuration
sms-cli config show

# Check specific provider
sms-cli config check --provider=twilio
```

### Programmatic Validation

```go
// Validate configuration
config, err := sms.LoadConfig("config.yaml")
if err != nil {
    log.Fatal(err)
}

// Validate provider configuration
if err := config.ValidateProvider("twilio"); err != nil {
    log.Fatal(err)
}

// Test provider connection
provider, err := factory.CreateProvider("twilio")
if err != nil {
    log.Fatal(err)
}

info := provider.GetProviderInfo()
fmt.Printf("Provider: %s (v%s)\n", info.Name, info.Version)
```

## Best Practices

### 1. Security

- **Never commit credentials** - Use environment variables or secret management
- **Rotate API keys regularly** - Set up key rotation schedules
- **Use encryption** - Encrypt sensitive data at rest and in transit
- **Enable IP whitelisting** - Restrict access to known IPs
- **Validate webhooks** - Always verify webhook signatures

### 2. Performance

- **Set appropriate rate limits** - Prevent API throttling
- **Use connection pooling** - Reuse database and HTTP connections
- **Enable message queuing** - Handle burst traffic gracefully
- **Configure timeouts** - Prevent hanging requests
- **Monitor metrics** - Track performance and errors

### 3. Reliability

- **Configure fallback providers** - Ensure message delivery
- **Enable retries** - Handle transient failures
- **Set up monitoring** - Get alerts for issues
- **Use health checks** - Detect problems early
- **Regular backups** - Backup configuration and data

### 4. Development vs Production

Development configuration:
```yaml
sms:
  provider: mock
  log_level: debug
  
providers:
  mock:
    failure_rate: 0.1
    delivery_delay: "100ms"
```

Production configuration:
```yaml
sms:
  provider: twilio
  fallback_provider: vapi
  log_level: info
  
security:
  encryption:
    enabled: true
  ip_whitelist:
    enabled: true
    
monitoring:
  metrics:
    enabled: true
  health:
    enabled: true
```

### 5. Configuration Management

- **Use version control** - Track configuration changes
- **Environment-specific configs** - Separate dev/staging/prod
- **Document changes** - Maintain a changelog
- **Test configuration changes** - Validate before deploying
- **Use configuration templates** - Standardize across environments

---

Next: [API Reference](API_REFERENCE.md) - Complete API documentation for the SMS framework.