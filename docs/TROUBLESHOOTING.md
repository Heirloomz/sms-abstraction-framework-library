# Troubleshooting Guide

Comprehensive troubleshooting guide for the SMS Abstraction Framework. This guide covers common issues, error messages, debugging techniques, and solutions for various problems you might encounter.

## Table of Contents

- [Quick Diagnostics](#quick-diagnostics)
- [Installation Issues](#installation-issues)
- [Configuration Problems](#configuration-problems)
- [Provider Issues](#provider-issues)
- [Message Delivery Problems](#message-delivery-problems)
- [Performance Issues](#performance-issues)
- [Security and Authentication](#security-and-authentication)
- [Database Issues](#database-issues)
- [Network and Connectivity](#network-and-connectivity)
- [CLI Tool Issues](#cli-tool-issues)
- [Logging and Debugging](#logging-and-debugging)
- [Common Error Messages](#common-error-messages)
- [Getting Help](#getting-help)

## Quick Diagnostics

### Health Check Command

```bash
# Run comprehensive diagnostics
sms-cli diagnose

# Check specific components
sms-cli diagnose --provider=twilio
sms-cli diagnose --database
sms-cli diagnose --network
```

### System Information

```bash
# Check version and build info
sms-cli --version

# Show current configuration
sms-cli config show

# Test provider connectivity
sms-cli providers test twilio
```

### Quick Test

```bash
# Test with mock provider (no external dependencies)
SMS_PROVIDER=mock sms-cli send --to="+1234567890" --message="Test"

# If this works, the issue is likely with provider configuration
```

## Installation Issues

### Binary Not Found

**Problem**: `command not found: sms-cli`

**Solutions**:

```bash
# Check if binary exists
ls -la /usr/local/bin/sms-cli

# Check PATH
echo $PATH

# Add to PATH if needed
echo 'export PATH=$PATH:/usr/local/bin' >> ~/.bashrc
source ~/.bashrc

# Or install to different location
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-$(uname -s)-$(uname -m) -o ~/bin/sms-cli
chmod +x ~/bin/sms-cli
```

### Permission Denied

**Problem**: `permission denied: ./sms-cli`

**Solutions**:

```bash
# Make executable
chmod +x sms-cli

# Check file permissions
ls -la sms-cli

# If installing system-wide, use sudo
sudo mv sms-cli /usr/local/bin/
```

### Architecture Mismatch

**Problem**: `cannot execute binary file: Exec format error`

**Solutions**:

```bash
# Check your architecture
uname -m

# Download correct binary:
# For Apple Silicon Macs: sms-cli-darwin-arm64
# For Intel Macs: sms-cli-darwin-amd64
# For Linux AMD64: sms-cli-linux-amd64
# For Linux ARM64: sms-cli-linux-arm64

curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-$(uname -s)-$(uname -m) -o sms-cli
```

### macOS Gatekeeper Issues

**Problem**: `"sms-cli" cannot be opened because the developer cannot be verified`

**Solutions**:

```bash
# Remove quarantine attribute
xattr -d com.apple.quarantine sms-cli

# Or allow in System Preferences > Security & Privacy
# Click "Allow Anyway" when prompted
```

### Windows Defender False Positive

**Problem**: Windows Defender blocks the executable

**Solutions**:

```powershell
# Add exclusion
Add-MpPreference -ExclusionPath "C:\path\to\sms-cli.exe"

# Or temporarily disable real-time protection
Set-MpPreference -DisableRealtimeMonitoring $true
# Re-enable after installation
Set-MpPreference -DisableRealtimeMonitoring $false
```

## Configuration Problems

### Provider Not Configured

**Problem**: `SMS provider not configured`

**Error Messages**:
- `provider not configured`
- `missing required configuration`
- `invalid provider configuration`

**Solutions**:

```bash
# Check current configuration
sms-cli config show

# For Twilio, ensure these are set:
export TWILIO_ACCOUNT_SID="ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export TWILIO_AUTH_TOKEN="your_auth_token"
export TWILIO_FROM_NUMBER="+1234567890"

# Validate configuration
sms-cli config validate

# Test provider connection
sms-cli providers test twilio
```

### Invalid Configuration Format

**Problem**: Configuration file parsing errors

**Error Messages**:
- `yaml: unmarshal errors`
- `json: invalid character`
- `unknown field in config`

**Solutions**:

```bash
# Validate YAML syntax
python -c "import yaml; yaml.safe_load(open('config.yaml'))"

# Validate JSON syntax
python -c "import json; json.load(open('config.json'))"

# Check for common issues:
# - Incorrect indentation in YAML
# - Missing quotes around strings
# - Trailing commas in JSON
# - Invalid field names

# Reset to default configuration
sms-cli config init --interactive
```

### Environment Variable Issues

**Problem**: Environment variables not being read

**Error Messages**:
- `environment variable not set`
- `empty configuration value`

**Solutions**:

```bash
# Check if variables are set
env | grep -E "(TWILIO|SMS|VAPI)"

# Check variable spelling (case-sensitive)
echo $TWILIO_ACCOUNT_SID
echo $TWILIO_AUTH_TOKEN

# Set variables correctly
export TWILIO_ACCOUNT_SID="ACxxxxxxxx"  # Not AC-xxxxxxxx
export TWILIO_AUTH_TOKEN="your_token"   # Not "Bearer your_token"

# Make persistent (add to ~/.bashrc or ~/.zshrc)
echo 'export TWILIO_ACCOUNT_SID="ACxxxxxxxx"' >> ~/.bashrc
```

## Provider Issues

### Twilio Provider Problems

**Problem**: Twilio API errors

**Common Error Messages**:
- `HTTP 401: Authenticate`
- `HTTP 403: Forbidden`
- `HTTP 404: The requested resource was not found`
- `HTTP 429: Too Many Requests`

**Solutions**:

```bash
# Verify credentials
curl -X GET "https://api.twilio.com/2010-04-01/Accounts.json" \
  -u "$TWILIO_ACCOUNT_SID:$TWILIO_AUTH_TOKEN"

# Check account status in Twilio Console
# Verify phone number ownership
# Check account balance

# For rate limiting (429):
export TWILIO_RATE_LIMIT_RPS=5  # Reduce rate

# For authentication issues:
# - Verify Account SID starts with "AC"
# - Verify Auth Token is correct
# - Check if using subaccount credentials
```

**Specific Twilio Error Codes**:

| Code | Meaning | Solution |
|------|---------|----------|
| 21608 | Invalid phone number | Use E.164 format: +1234567890 |
| 21614 | Invalid to phone number | Verify recipient number |
| 21622 | Invalid from phone number | Use verified Twilio number |
| 30003 | Message failed to send | Check network, retry |
| 30008 | Message queued but expired | Provider issue, retry |

### VAPI Provider Problems

**Problem**: VAPI API errors

**Common Issues**:
- Invalid API key
- Voice model not available
- Call creation failures

**Solutions**:

```bash
# Verify VAPI credentials
export VAPI_API_KEY="your_vapi_key"
export VAPI_PHONE_NUMBER="+1234567890"

# Test VAPI connection
curl -X GET "https://api.vapi.ai/call" \
  -H "Authorization: Bearer $VAPI_API_KEY"

# Check voice model availability
sms-cli providers info vapi --capabilities

# Common issues:
# - API key format (should not include "Bearer ")
# - Phone number not registered with VAPI
# - Voice model not supported in region
```

### Mock Provider Issues

**Problem**: Mock provider behaving unexpectedly

**Solutions**:

```bash
# Enable mock provider
export SMS_PROVIDER=mock
export SMS_MOCK_ENABLED=true

# Adjust failure rate for testing
export SMS_MOCK_FAILURE_RATE=0.0  # 0% failures
export SMS_MOCK_DELIVERY_DELAY=1s  # 1 second delay

# Check supported test numbers
export SMS_MOCK_SUPPORTED_NUMBERS="+1234567890,+0987654321"
```

## Message Delivery Problems

### Messages Not Sending

**Problem**: SMS messages fail to send

**Debugging Steps**:

```bash
# Enable debug logging
sms-cli --debug send --to="+1234567890" --message="Test"

# Check provider status
sms-cli providers info twilio

# Validate phone number
sms-cli validate number "+1234567890"

# Test with mock provider
SMS_PROVIDER=mock sms-cli send --to="+1234567890" --message="Test"
```

**Common Causes**:
1. **Invalid phone number format**
   ```bash
   # Wrong: 1234567890, (123) 456-7890
   # Correct: +1234567890
   ```

2. **Unverified sender number**
   ```bash
   # Check if sender number is verified in provider console
   sms-cli validate number "+1234567890" --detailed
   ```

3. **Account balance/limits**
   ```bash
   # Check account balance in provider console
   # Verify monthly spending limits
   ```

### Messages Stuck in Queue

**Problem**: Messages show "queued" status but never send

**Solutions**:

```bash
# Check message status
sms-cli status --message-id="SM1234567890abcdef"

# Check for rate limiting
sms-cli config show | grep rate_limit

# Reduce rate limit
export TWILIO_RATE_LIMIT_RPS=1

# Check provider service status
curl -s https://status.twilio.com/api/v2/status.json | jq .
```

### Delivery Status Not Updating

**Problem**: Messages stuck in "sent" status

**Solutions**:

```bash
# Check if status callbacks are configured
sms-cli config show | grep callback

# Set up webhook URL
export TWILIO_STATUS_CALLBACK_URL="https://your-app.com/webhooks/sms/status"

# Manual status check
sms-cli status --message-id="SM1234567890abcdef" --provider=twilio

# Enable status polling
sms-cli status --message-id="SM1234567890abcdef" --watch --timeout=300s
```

### International SMS Issues

**Problem**: International messages failing

**Solutions**:

```bash
# Check if international SMS is enabled
# Verify country code format
sms-cli validate number "+441234567890" --detailed

# Check provider international support
sms-cli providers info twilio | grep regions

# Enable international SMS in provider console
# Check regulatory compliance requirements
```

## Performance Issues

### Slow Message Sending

**Problem**: Messages taking too long to send

**Debugging**:

```bash
# Time message sending
time sms-cli send --to="+1234567890" --message="Performance test"

# Check network latency
ping api.twilio.com

# Enable performance logging
export SMS_LOG_LEVEL=debug
sms-cli send --to="+1234567890" --message="Debug test"
```

**Solutions**:

```bash
# Increase timeout
export TWILIO_TIMEOUT=60s

# Use connection pooling
export TWILIO_CONNECTION_POOL_SIZE=10

# Optimize rate limiting
export TWILIO_RATE_LIMIT_RPS=10
```

### High Memory Usage

**Problem**: Application consuming too much memory

**Solutions**:

```bash
# Check memory usage
ps aux | grep sms-cli

# Reduce connection pool size
export TWILIO_CONNECTION_POOL_SIZE=5

# Enable garbage collection
export GOGC=100

# Use streaming for large operations
sms-cli send-batch --file=large.csv --parallel=5 --rate-limit=5
```

### Rate Limit Exceeded

**Problem**: Getting rate limit errors

**Error Messages**:
- `HTTP 429: Too Many Requests`
- `Rate limit exceeded`

**Solutions**:

```bash
# Check current rate limits
sms-cli providers info twilio | grep rate_limits

# Reduce sending rate
export TWILIO_RATE_LIMIT_RPS=5

# Implement backoff
export TWILIO_MAX_RETRIES=5

# Spread load over time
sms-cli send-batch --file=messages.csv --rate-limit=2 --parallel=1
```

## Security and Authentication

### Authentication Failures

**Problem**: API authentication failing

**Error Messages**:
- `HTTP 401: Unauthorized`
- `Invalid API key`
- `Authentication failed`

**Solutions**:

```bash
# Verify credentials format
echo "Account SID: $TWILIO_ACCOUNT_SID"
echo "Auth Token: $TWILIO_AUTH_TOKEN"

# Test authentication
curl -u "$TWILIO_ACCOUNT_SID:$TWILIO_AUTH_TOKEN" \
  "https://api.twilio.com/2010-04-01/Accounts/$TWILIO_ACCOUNT_SID.json"

# Check for special characters that need escaping
# Regenerate API credentials if necessary
```

### SSL/TLS Issues

**Problem**: Certificate verification errors

**Error Messages**:
- `certificate verify failed`
- `x509: certificate signed by unknown authority`

**Solutions**:

```bash
# Update CA certificates
# macOS
brew install ca-certificates

# Linux
sudo apt update && sudo apt install ca-certificates
# or
sudo yum install ca-certificates

# Check system time (certificates are time-sensitive)
date
sudo ntpdate -s time.nist.gov  # Linux
sudo sntp -sS time.apple.com    # macOS

# Test SSL connection
openssl s_client -connect api.twilio.com:443 -servername api.twilio.com
```

### Webhook Security

**Problem**: Webhook signature validation failing

**Solutions**:

```bash
# Verify webhook URL is accessible
curl -X POST https://your-app.com/webhooks/sms/status \
  -H "Content-Type: application/json" \
  -d '{"test": "data"}'

# Check webhook signature validation
export TWILIO_WEBHOOK_SECRET="your_webhook_secret"

# Ensure webhook URL uses HTTPS
# Verify webhook endpoint returns 200 OK
```

## Database Issues

### Connection Problems

**Problem**: Database connection failures

**Error Messages**:
- `connection refused`
- `database does not exist`
- `authentication failed`

**Solutions**:

```bash
# Test database connection
pg_isready -h localhost -p 5432 -U postgres

# Check connection string
echo $DATABASE_URL

# Test connection with psql
psql "$DATABASE_URL" -c "SELECT version();"

# Common fixes:
export DATABASE_URL="postgres://user:pass@localhost:5432/smsdb?sslmode=require"
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export DATABASE_SSL_MODE=disable  # For local development
```

### Migration Issues

**Problem**: Database migration failures

**Solutions**:

```bash
# Check current schema version
sms-cli database version

# Run migrations manually
sms-cli database migrate

# Reset database (development only!)
sms-cli database reset --confirm

# Check migration status
sms-cli database status
```

### Performance Issues

**Problem**: Slow database queries

**Solutions**:

```bash
# Check connection pool settings
export DATABASE_MAX_CONNECTIONS=25
export DATABASE_CONNECTION_TIMEOUT=10s

# Enable query logging
export DATABASE_LOG_QUERIES=true

# Check database performance
EXPLAIN ANALYZE SELECT * FROM sms_messages WHERE created_at > NOW() - INTERVAL '1 day';
```

## Network and Connectivity

### DNS Resolution Issues

**Problem**: Cannot resolve provider hostnames

**Solutions**:

```bash
# Test DNS resolution
nslookup api.twilio.com
dig api.twilio.com

# Try different DNS servers
export DNS_SERVER=8.8.8.8

# Check /etc/hosts for conflicts
cat /etc/hosts | grep twilio
```

### Firewall/Proxy Issues

**Problem**: Network requests blocked

**Solutions**:

```bash
# Test direct connection
curl -v https://api.twilio.com

# Configure proxy
export HTTP_PROXY=http://proxy.company.com:8080
export HTTPS_PROXY=http://proxy.company.com:8080

# Bypass proxy for testing
unset HTTP_PROXY HTTPS_PROXY

# Check firewall rules
# Allow outbound HTTPS (port 443) to provider domains
```

### IPv6 Issues

**Problem**: IPv6 connectivity problems

**Solutions**:

```bash
# Force IPv4
export GODEBUG=netdns=go+1

# Test IPv4/IPv6 connectivity
curl -4 https://api.twilio.com  # IPv4 only
curl -6 https://api.twilio.com  # IPv6 only

# Disable IPv6 if needed
sysctl -w net.ipv6.conf.all.disable_ipv6=1
```

## CLI Tool Issues

### Command Not Working

**Problem**: CLI commands fail or behave unexpectedly

**Solutions**:

```bash
# Check command syntax
sms-cli --help
sms-cli send --help

# Use full command paths
/usr/local/bin/sms-cli send --to="+1234567890" --message="Test"

# Clear any aliases
unalias sms-cli

# Check for multiple installations
which -a sms-cli
```

### Configuration File Issues

**Problem**: Configuration file not found or invalid

**Solutions**:

```bash
# Check config file location
sms-cli config show --config=/path/to/config.yaml

# Create default config
sms-cli config init

# Validate config file
sms-cli config validate

# Use different config file
sms-cli --config=/path/to/other/config.yaml send --to="+1234567890" --message="Test"
```

### Output Format Issues

**Problem**: Unexpected output format

**Solutions**:

```bash
# Specify output format
sms-cli send --to="+1234567890" --message="Test" --output=json

# Disable colors
sms-cli --no-color send --to="+1234567890" --message="Test"

# Quiet mode
sms-cli --quiet send --to="+1234567890" --message="Test"

# Debug mode
sms-cli --debug send --to="+1234567890" --message="Test"
```

## Logging and Debugging

### Enable Debug Logging

```bash
# CLI debug mode
sms-cli --debug send --to="+1234567890" --message="Debug test"

# Environment variable
export SMS_LOG_LEVEL=debug
sms-cli send --to="+1234567890" --message="Debug test"

# Verbose output
sms-cli --verbose send --to="+1234567890" --message="Verbose test"
```

### Log File Analysis

```bash
# Default log locations
tail -f ~/.sms-cli/sms-cli.log
tail -f /var/log/sms-framework.log

# Custom log file
export SMS_LOG_FILE=/tmp/sms-debug.log
sms-cli send --to="+1234567890" --message="Test"
cat /tmp/sms-debug.log
```

### HTTP Request Debugging

```bash
# Enable HTTP request/response logging
export SMS_DEBUG_HTTP=true

# Use external tools
# Proxy through Charles, Burp Suite, or mitmproxy
export HTTP_PROXY=http://localhost:8080
export HTTPS_PROXY=http://localhost:8080

# Use curl for direct API testing
curl -X POST "https://api.twilio.com/2010-04-01/Accounts/$TWILIO_ACCOUNT_SID/Messages.json" \
  -u "$TWILIO_ACCOUNT_SID:$TWILIO_AUTH_TOKEN" \
  -d "From=$TWILIO_FROM_NUMBER" \
  -d "To=+1234567890" \
  -d "Body=Direct API test"
```

## Common Error Messages

### Provider Errors

| Error Message | Cause | Solution |
|---------------|-------|----------|
| `provider not configured` | Missing or invalid provider config | Set required environment variables |
| `invalid api key` | Wrong API credentials | Verify credentials in provider console |
| `rate limit exceeded` | Too many requests | Reduce rate limit or wait |
| `insufficient balance` | Account out of credits | Add credits to provider account |
| `invalid phone number` | Wrong number format | Use E.164 format (+1234567890) |
| `message too long` | Message exceeds limits | Reduce message length or use MMS |
| `service unavailable` | Provider API down | Check provider status page |

### Network Errors

| Error Message | Cause | Solution |
|---------------|-------|----------|
| `connection refused` | Service not running or firewall block | Check service status, firewall rules |
| `timeout` | Request taking too long | Increase timeout, check network |
| `no such host` | DNS resolution failure | Check DNS settings, internet connection |
| `certificate verify failed` | SSL/TLS certificate issues | Update CA certificates, check system time |

### Configuration Errors

| Error Message | Cause | Solution |
|---------------|-------|----------|
| `required field missing` | Configuration incomplete | Add missing required fields |
| `invalid yaml syntax` | YAML format error | Fix indentation and syntax |
| `unknown configuration key` | Typo in config | Check spelling, refer to docs |
| `environment variable not set` | Missing env var | Set required environment variables |

### Database Errors

| Error Message | Cause | Solution |
|---------------|-------|----------|
| `database connection failed` | Cannot connect to DB | Check connection string, DB status |
| `table does not exist` | Missing migrations | Run database migrations |
| `duplicate key error` | Constraint violation | Check for existing records |
| `transaction rollback` | Database error during operation | Check logs, retry operation |

## Performance Optimization

### Message Sending Optimization

```bash
# Batch sending with optimal settings
sms-cli send-batch \
  --file=messages.csv \
  --parallel=5 \
  --rate-limit=10 \
  --batch-size=100

# Use connection pooling
export TWILIO_CONNECTION_POOL_SIZE=10
export TWILIO_KEEP_ALIVE=true

# Optimize timeouts
export TWILIO_TIMEOUT=30s
export TWILIO_DIAL_TIMEOUT=10s
```

### Memory Optimization

```bash
# Reduce memory usage
export GOGC=50  # More aggressive garbage collection
export TWILIO_CONNECTION_POOL_SIZE=5

# Process large files in chunks
split -l 1000 large_messages.csv chunk_
for chunk in chunk_*; do
  sms-cli send-batch --file="$chunk" --parallel=3
done
```

### Database Optimization

```bash
# Optimize connection pool
export DATABASE_MAX_CONNECTIONS=10
export DATABASE_MAX_IDLE=5
export DATABASE_CONN_MAX_LIFETIME=1h

# Enable prepared statements
export DATABASE_ENABLE_PREPARED_STATEMENTS=true

# Add database indexes for common queries
psql "$DATABASE_URL" -c "CREATE INDEX IF NOT EXISTS idx_messages_created_at ON sms_messages(created_at);"
```

## Getting Help

### Self-Service Resources

```bash
# Built-in help
sms-cli --help
sms-cli send --help
sms-cli config --help

# System diagnostics
sms-cli diagnose

# Provider information
sms-cli providers list
sms-cli providers info twilio

# Configuration validation
sms-cli config validate
sms-cli config show
```

### Documentation

- 📖 **Full Documentation**: [README.md](README.md)
- 🚀 **Quick Start**: [QUICKSTART.md](QUICKSTART.md)
- ⚙️ **Configuration**: [CONFIGURATION.md](CONFIGURATION.md)
- 🔧 **API Reference**: [API_REFERENCE.md](API_REFERENCE.md)
- 🏗️ **Architecture**: [ARCHITECTURE.md](ARCHITECTURE.md)

### Community Support

- 💬 **Discord Community**: [Join our Discord](https://discord.gg/heirloomz)
- 📧 **Email Support**: support@heirloomz.com
- 🐛 **Issue Tracker**: [GitHub Issues](https://github.com/Heirloomz/sms-abstraction-framework-library/issues)
- 📚 **Knowledge Base**: [docs.heirloomz.com](https://docs.heirloomz.com)

### When Reporting Issues

Please include the following information:

```bash
# System information
sms-cli --version
uname -a
go version

# Configuration (sanitized)
sms-cli config show | sed 's/[A-Za-z0-9+/=]\{32,\}/***REDACTED***/g'

# Error logs
sms-cli --debug your-failing-command 2>&1 | tail -50

# Provider test results
sms-cli providers test twilio

# Network test
curl -v https://api.twilio.com
```

### Creating Reproducible Test Cases

```bash
# Minimal test case with mock provider
SMS_PROVIDER=mock SMS_MOCK_ENABLED=true \
  sms-cli send --to="+1234567890" --message="Test case"

# Include exact command that fails
sms-cli --debug send \
  --to="+1234567890" \
  --from="+0987654321" \
  --message="Exact test case" \
  --output=json
```

Remember: When reporting issues involving API keys or sensitive data, always redact credentials before sharing logs or configuration files.

---

This troubleshooting guide covers the most common issues you're likely to encounter with the SMS Abstraction Framework. If you can't find a solution here, please check our [documentation](README.md) or reach out to the community for help.