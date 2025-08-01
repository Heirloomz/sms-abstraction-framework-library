# CLI Guide

Complete guide to using the SMS Framework Command-Line Interface (CLI). The CLI provides a powerful and user-friendly way to send SMS messages, manage templates, monitor delivery status, and configure the framework.

## Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Global Options](#global-options)
- [Commands](#commands)
  - [Send Commands](#send-commands)
  - [Status Commands](#status-commands)
  - [Template Commands](#template-commands)
  - [Validation Commands](#validation-commands)
  - [Configuration Commands](#configuration-commands)
  - [Provider Commands](#provider-commands)
- [Interactive Mode](#interactive-mode)
- [Output Formats](#output-formats)
- [Configuration](#configuration)
- [Examples](#examples)
- [Scripting](#scripting)
- [Troubleshooting](#troubleshooting)

## Overview

The SMS CLI provides both interactive and command-line modes for SMS operations:

- **Interactive Mode**: User-friendly menus for guided operations
- **Command Mode**: Direct commands for scripting and automation
- **Batch Mode**: Process multiple operations from files
- **Watch Mode**: Monitor real-time message status

## Installation

See the [Installation Guide](INSTALLATION.md) for detailed instructions.

Quick install:
```bash
# Download binary
curl -L https://github.com/heirloomz/sms-framework/releases/latest/download/sms-cli-$(uname -s)-$(uname -m) -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# Verify installation
sms-cli --version
```

## Global Options

These options are available for all commands:

```bash
sms-cli [global-options] <command> [command-options]
```

### Global Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--config, -c` | Configuration file path | `~/.sms-cli/config.yaml` |
| `--provider, -p` | SMS provider to use | From config |
| `--verbose, -v` | Verbose output | `false` |
| `--debug` | Debug mode | `false` |
| `--quiet, -q` | Quiet mode (minimal output) | `false` |
| `--output, -o` | Output format (table, json, yaml, csv) | `table` |
| `--no-color` | Disable colored output | `false` |
| `--help, -h` | Show help | |
| `--version` | Show version information | |

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SMS_CLI_CONFIG` | Default configuration file |
| `SMS_CLI_PROVIDER` | Default provider |
| `SMS_CLI_OUTPUT` | Default output format |
| `SMS_CLI_NO_COLOR` | Disable colors (true/false) |

## Commands

### Send Commands

#### `send` - Send SMS Message

Send a single SMS message.

```bash
sms-cli send [options]
```

**Options:**
- `--to, -t` - Recipient phone number (required)
- `--message, -m` - Message text (required if no template)
- `--from, -f` - Sender phone number (override default)
- `--template` - Template ID to use
- `--data` - Template data (JSON string)
- `--priority` - Message priority (low, normal, high, urgent)
- `--schedule` - Schedule delivery time (ISO 8601)
- `--provider, -p` - Provider to use
- `--wait` - Wait for delivery confirmation
- `--timeout` - Wait timeout (default: 30s)

**Examples:**

```bash
# Simple message
sms-cli send --to="+19876543210" --message="Hello from CLI!"

# With custom sender
sms-cli send --to="+19876543210" --from="+1234567890" --message="Test message"

# Using template
sms-cli send --to="+19876543210" --template="welcome" --data='{"name":"John"}'

# High priority message
sms-cli send --to="+19876543210" --message="Urgent alert!" --priority=high

# Scheduled message
sms-cli send --to="+19876543210" --message="Meeting reminder" --schedule="2024-01-15T15:00:00Z"

# Wait for delivery
sms-cli send --to="+19876543210" --message="Test" --wait --timeout=60s
```

#### `send-batch` - Send Batch Messages

Send multiple messages from a file or stdin.

```bash
sms-cli send-batch [options] [file]
```

**Options:**
- `--file, -f` - Input file (CSV, JSON, or YAML)
- `--format` - Input format (csv, json, yaml)
- `--template` - Default template for all messages
- `--provider` - Provider to use
- `--parallel, -p` - Number of parallel workers
- `--rate-limit` - Messages per second limit
- `--dry-run` - Validate without sending

**CSV Format:**
```csv
to,message,template,data
+19876543210,"Hello John",welcome,"{""name"":""John""}"
+15551234567,"Hi Sarah",,
```

**JSON Format:**
```json
[
  {
    "to": "+19876543210",
    "message": "Hello John",
    "priority": "normal"
  },
  {
    "to": "+15551234567",
    "template": "welcome",
    "data": {"name": "Sarah"}
  }
]
```

**Examples:**

```bash
# Send from CSV file
sms-cli send-batch --file=messages.csv --format=csv

# Send from JSON with 5 workers
sms-cli send-batch --file=messages.json --parallel=5

# Rate limited sending
sms-cli send-batch --file=messages.csv --rate-limit=2

# Dry run (validate only)
sms-cli send-batch --file=messages.csv --dry-run
```

### Status Commands

#### `status` - Check Message Status

Check delivery status of sent messages.

```bash
sms-cli status [options]
```

**Options:**
- `--message-id, -m` - Message ID to check (required)
- `--provider, -p` - Provider that sent the message
- `--watch, -w` - Watch for status changes
- `--timeout` - Watch timeout
- `--refresh` - Refresh interval for watch mode

**Examples:**

```bash
# Check single message
sms-cli status --message-id="SM1234567890abcdef"

# Watch message status
sms-cli status --message-id="SM1234567890abcdef" --watch --timeout=300s

# Check with specific provider
sms-cli status --message-id="SM1234567890abcdef" --provider=twilio
```

#### `status-batch` - Check Multiple Message Status

Check status of multiple messages.

```bash
sms-cli status-batch [options]
```

**Options:**
- `--file, -f` - File containing message IDs
- `--ids` - Comma-separated message IDs
- `--since` - Check messages since timestamp
- `--status` - Filter by status
- `--export` - Export results to file

**Examples:**

```bash
# Check multiple IDs
sms-cli status-batch --ids="SM123,SM456,SM789"

# Check from file
sms-cli status-batch --file=message_ids.txt

# Check recent messages
sms-cli status-batch --since="2024-01-15T10:00:00Z"

# Filter by status
sms-cli status-batch --since="today" --status=failed
```

### Template Commands

#### `templates list` - List Templates

List all available SMS templates.

```bash
sms-cli templates list [options]
```

**Options:**
- `--category, -c` - Filter by category
- `--active` - Show only active templates
- `--search, -s` - Search templates by name or content

**Examples:**

```bash
# List all templates
sms-cli templates list

# Filter by category
sms-cli templates list --category=marketing

# Search templates
sms-cli templates list --search="welcome"
```

#### `templates show` - Show Template Details

Display detailed information about a specific template.

```bash
sms-cli templates show <template-id> [options]
```

**Examples:**

```bash
# Show template details
sms-cli templates show welcome

# Show with sample data
sms-cli templates show welcome --sample
```

#### `templates create` - Create Template

Create a new SMS template.

```bash
sms-cli templates create [options]
```

**Options:**
- `--id` - Template ID (required)
- `--name` - Template name (required)
- `--body` - Template body (required)
- `--category` - Template category
- `--variables` - Required variables (JSON array)
- `--file, -f` - Load template from file

**Examples:**

```bash
# Create simple template
sms-cli templates create --id="reminder" --name="Reminder" --body="Hi {{.Name}}, your appointment is at {{.Time}}"

# Create from file
sms-cli templates create --file=template.yaml
```

#### `templates update` - Update Template

Update an existing template.

```bash
sms-cli templates update <template-id> [options]
```

**Options:**
- `--name` - New template name
- `--body` - New template body
- `--category` - New category
- `--active` - Set active status (true/false)

**Examples:**

```bash
# Update template body
sms-cli templates update reminder --body="New template body"

# Deactivate template
sms-cli templates update old-template --active=false
```

#### `templates delete` - Delete Template

Delete a template.

```bash
sms-cli templates delete <template-id> [options]
```

**Options:**
- `--force, -f` - Skip confirmation

**Examples:**

```bash
# Delete with confirmation
sms-cli templates delete old-template

# Force delete
sms-cli templates delete old-template --force
```

#### `templates test` - Test Template

Test template rendering with sample data.

```bash
sms-cli templates test <template-id> [options]
```

**Options:**
- `--data` - Test data (JSON string)
- `--file, -f` - Load test data from file

**Examples:**

```bash
# Test with inline data
sms-cli templates test welcome --data='{"name":"John","company":"Acme"}'

# Test with file data
sms-cli templates test welcome --file=test-data.json
```

### Validation Commands

#### `validate number` - Validate Phone Number

Validate phone number format and capabilities.

```bash
sms-cli validate number <phone-number> [options]
```

**Options:**
- `--provider, -p` - Provider to use for validation
- `--detailed` - Show detailed validation info
- `--format` - Check specific format (e164, national, international)

**Examples:**

```bash
# Validate number
sms-cli validate number "+19876543210"

# Detailed validation
sms-cli validate number "+19876543210" --detailed

# Validate with specific provider
sms-cli validate number "+19876543210" --provider=twilio
```

#### `validate template` - Validate Template

Validate template syntax and variables.

```bash
sms-cli validate template <template-id> [options]
```

**Options:**
- `--data` - Test data for validation
- `--strict` - Strict validation mode

**Examples:**

```bash
# Validate template
sms-cli validate template welcome

# Validate with test data
sms-cli validate template welcome --data='{"name":"Test"}'
```

#### `validate config` - Validate Configuration

Validate configuration file and settings.

```bash
sms-cli validate config [options]
```

**Options:**
- `--config, -c` - Configuration file to validate
- `--provider` - Validate specific provider
- `--connection` - Test provider connections

**Examples:**

```bash
# Validate current config
sms-cli validate config

# Validate specific file
sms-cli validate config --config=production.yaml

# Test connections
sms-cli validate config --connection
```

### Configuration Commands

#### `config show` - Show Configuration

Display current configuration.

```bash
sms-cli config show [options]
```

**Options:**
- `--section` - Show specific section
- `--provider` - Show provider configuration
- `--sensitive` - Include sensitive values (masked)

**Examples:**

```bash
# Show all configuration
sms-cli config show

# Show provider config
sms-cli config show --provider=twilio

# Show database section
sms-cli config show --section=database
```

#### `config set` - Set Configuration Value

Set configuration values.

```bash
sms-cli config set <key> <value> [options]
```

**Options:**
- `--global` - Set global configuration
- `--provider` - Set provider-specific value

**Examples:**

```bash
# Set global value
sms-cli config set sms.log_level debug

# Set provider value
sms-cli config set --provider=twilio rate_limit_rps 5
```

#### `config init` - Initialize Configuration

Create initial configuration file.

```bash
sms-cli config init [options]
```

**Options:**
- `--provider` - Default provider
- `--interactive, -i` - Interactive setup
- `--template` - Use configuration template

**Examples:**

```bash
# Interactive setup
sms-cli config init --interactive

# Quick setup for Twilio
sms-cli config init --provider=twilio
```

### Provider Commands

#### `providers list` - List Providers

List available SMS providers.

```bash
sms-cli providers list [options]
```

**Options:**
- `--available` - Show only available providers
- `--configured` - Show only configured providers

**Examples:**

```bash
# List all providers
sms-cli providers list

# List configured providers
sms-cli providers list --configured
```

#### `providers info` - Provider Information

Show detailed provider information.

```bash
sms-cli providers info <provider> [options]
```

**Options:**
- `--capabilities` - Show provider capabilities
- `--limits` - Show rate limits and restrictions

**Examples:**

```bash
# Show provider info
sms-cli providers info twilio

# Show capabilities
sms-cli providers info twilio --capabilities
```

#### `providers test` - Test Provider

Test provider connectivity and configuration.

```bash
sms-cli providers test <provider> [options]
```

**Options:**
- `--dry-run` - Test without sending actual message
- `--to` - Test phone number

**Examples:**

```bash
# Test provider
sms-cli providers test twilio

# Test with actual message
sms-cli providers test twilio --to="+19876543210"
```

## Interactive Mode

Launch interactive mode for guided operations:

```bash
# Start interactive mode
sms-cli

# Or explicitly
sms-cli interactive
```

### Interactive Menu Structure

```
📱 SMS CLI Tool
===============
1. Send SMS
   1.1. Send single message
   1.2. Send batch messages
   1.3. Send templated message
   1.4. Schedule message

2. Check Status
   2.1. Check message status
   2.2. Batch status check
   2.3. Monitor messages

3. Templates
   3.1. List templates
   3.2. Create template
   3.3. Edit template
   3.4. Test template

4. Phone Numbers
   4.1. Validate number
   4.2. Lookup number info
   4.3. Check SMS capability

5. Configuration
   5.1. Show configuration
   5.2. Update settings
   5.3. Test providers
   5.4. Manage credentials

6. Reports
   6.1. Delivery statistics
   6.2. Usage report
   6.3. Error analysis

7. Help & Tools
   7.1. Documentation
   7.2. Troubleshooting
   7.3. System info
```

### Interactive Features

- **Smart Defaults**: Remembers previous inputs
- **Auto-completion**: Tab completion for commands and values
- **Input Validation**: Real-time validation with helpful errors
- **History**: Command history with arrow key navigation
- **Context Help**: Press `?` for contextual help

## Output Formats

The CLI supports multiple output formats:

### Table Format (Default)

```bash
sms-cli send --to="+19876543210" --message="Test"

# Output:
┌────────────────────┬──────────────────────────────────────┐
│ Field              │ Value                                │
├────────────────────┼──────────────────────────────────────┤
│ Message ID         │ SM1234567890abcdef                   │
│ Status             │ sent                                 │
│ To                 │ +19876543210                         │
│ From               │ +1234567890                          │
│ Body               │ Test                                 │
│ Provider           │ twilio                               │
│ Created At         │ 2024-01-15 10:30:45 UTC             │
└────────────────────┴──────────────────────────────────────┘
```

### JSON Format

```bash
sms-cli send --to="+19876543210" --message="Test" --output=json

# Output:
{
  "message_id": "SM1234567890abcdef",
  "status": "sent",
  "to": "+19876543210",
  "from": "+1234567890",
  "body": "Test",
  "provider": "twilio",
  "created_at": "2024-01-15T10:30:45Z",
  "cost": {
    "amount": "0.0075",
    "currency": "USD"
  }
}
```

### YAML Format

```bash
sms-cli send --to="+19876543210" --message="Test" --output=yaml

# Output:
message_id: SM1234567890abcdef
status: sent
to: "+19876543210"
from: "+1234567890"
body: "Test"
provider: twilio
created_at: "2024-01-15T10:30:45Z"
cost:
  amount: "0.0075"
  currency: "USD"
```

### CSV Format

```bash
sms-cli status-batch --since=today --output=csv

# Output:
message_id,status,to,from,created_at,delivered_at
SM123,delivered,+19876543210,+1234567890,2024-01-15T10:30:45Z,2024-01-15T10:30:47Z
SM456,failed,+15551234567,+1234567890,2024-01-15T10:31:00Z,
```

## Configuration

### Configuration File

Create `~/.sms-cli/config.yaml`:

```yaml
# CLI-specific settings
cli:
  default_output: table
  colors: true
  interactive: true
  auto_save_history: true
  
# Default SMS settings
defaults:
  provider: twilio
  from_number: "+1234567890"
  priority: normal
  
# Provider configurations
providers:
  twilio:
    account_sid: ${TWILIO_ACCOUNT_SID}
    auth_token: ${TWILIO_AUTH_TOKEN}
    from_number: "+1234567890"
```

### Environment Variables

```bash
# CLI configuration
export SMS_CLI_PROVIDER=twilio
export SMS_CLI_OUTPUT=json
export SMS_CLI_NO_COLOR=false

# Provider credentials
export TWILIO_ACCOUNT_SID="ACxxxxxxxx"
export TWILIO_AUTH_TOKEN="your_token"
export TWILIO_FROM_NUMBER="+1234567890"
```

## Examples

### Daily Operations

```bash
# Morning message blast
sms-cli send-batch --file=daily_messages.csv --rate-limit=5

# Check yesterday's delivery rates
sms-cli status-batch --since=yesterday --status=all --output=csv > delivery_report.csv

# Validate new phone numbers
sms-cli validate number "+19876543210" --detailed
```

### Template Management

```bash
# Create welcome template
sms-cli templates create \
  --id=welcome \
  --name="Welcome Message" \
  --body="Welcome {{.Name}} to {{.Company}}! Your account is now active."

# Test template
sms-cli templates test welcome --data='{"Name":"John","Company":"Acme Corp"}'

# Send using template
sms-cli send --to="+19876543210" --template=welcome --data='{"Name":"John","Company":"Acme Corp"}'
```

### Monitoring and Debugging

```bash
# Watch message delivery
sms-cli status --message-id=SM123 --watch --timeout=300s

# Debug configuration
sms-cli config show --sensitive | grep -E "(error|warning|missing)"

# Test provider connectivity
sms-cli providers test twilio --dry-run
```

## Scripting

### Bash Scripts

```bash
#!/bin/bash

# Send notification and wait for delivery
MESSAGE_ID=$(sms-cli send \
  --to="$PHONE_NUMBER" \
  --message="$MESSAGE" \
  --output=json | jq -r '.message_id')

# Wait for delivery
while true; do
  STATUS=$(sms-cli status --message-id="$MESSAGE_ID" --output=json | jq -r '.status')
  
  if [[ "$STATUS" == "delivered" ]]; then
    echo "Message delivered successfully"
    break
  elif [[ "$STATUS" == "failed" ]]; then
    echo "Message delivery failed"
    exit 1
  fi
  
  sleep 5
done
```

### Python Integration

```python
import subprocess
import json

def send_sms(to, message):
    """Send SMS using CLI"""
    result = subprocess.run([
        'sms-cli', 'send',
        '--to', to,
        '--message', message,
        '--output', 'json'
    ], capture_output=True, text=True)
    
    if result.returncode == 0:
        return json.loads(result.stdout)
    else:
        raise Exception(f"SMS failed: {result.stderr}")

# Usage
response = send_sms("+19876543210", "Hello from Python!")
print(f"Message ID: {response['message_id']}")
```

### PowerShell Scripts

```powershell
# Send SMS and get response
$response = sms-cli send --to="+19876543210" --message="Test" --output=json | ConvertFrom-Json

Write-Host "Message ID: $($response.message_id)"
Write-Host "Status: $($response.status)"

# Check delivery status
do {
    $status = sms-cli status --message-id=$response.message_id --output=json | ConvertFrom-Json
    Write-Host "Current status: $($status.status)"
    Start-Sleep -Seconds 5
} while ($status.status -notin @("delivered", "failed", "undelivered"))
```

## Troubleshooting

### Common Issues

#### Command not found

```bash
# Check installation
which sms-cli

# Check PATH
echo $PATH

# Reinstall if needed
curl -L https://github.com/heirloomz/sms-framework/releases/latest/download/sms-cli-$(uname -s)-$(uname -m) -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/
```

#### Configuration errors

```bash
# Validate configuration
sms-cli config validate

# Reset configuration
rm ~/.sms-cli/config.yaml
sms-cli config init --interactive

# Test provider connection
sms-cli providers test twilio
```

#### Permission issues

```bash
# Check file permissions
ls -la ~/.sms-cli/config.yaml

# Fix permissions
chmod 600 ~/.sms-cli/config.yaml
```

#### API errors

```bash
# Enable debug mode
sms-cli --debug send --to="+19876543210" --message="Test"

# Check provider status
sms-cli providers info twilio

# Validate credentials
sms-cli validate config --connection
```

### Debug Commands

```bash
# System information
sms-cli --version
sms-cli diagnose

# Configuration debugging
sms-cli config show --sensitive
sms-cli config validate

# Provider debugging
sms-cli providers list --configured
sms-cli providers test twilio --dry-run

# Network debugging
sms-cli --debug send --to="+1234567890" --message="Debug test"
```

### Getting Help

```bash
# General help
sms-cli --help

# Command-specific help
sms-cli send --help
sms-cli templates --help

# Show examples
sms-cli examples

# Show documentation
sms-cli docs
```

For additional support:
- 📖 Documentation: [docs.heirloomz.com](https://docs.heirloomz.com)
- 🐛 Issues: [GitHub Issues](https://github.com/Heirloomz/sms-abstraction-framework-library/issues)
- 💬 Community: [Discord](https://discord.gg/heirloomz)

---

Next: [API Reference](API_REFERENCE.md) - Complete programming interface documentation.