# SMS Abstraction Framework Library

A comprehensive, provider-agnostic SMS and Voice communication framework built in Go. This library provides a unified interface for multiple SMS/Voice providers, making it easy to switch between services or use multiple providers simultaneously.

## 🚀 Features

- **Provider Agnostic**: Supports multiple SMS providers (Twilio, AWS SNS, etc.) with a unified interface
- **Voice Integration**: Complete voice call functionality with AI assistant support
- **Database Abstraction**: Repository pattern for data persistence with multiple database support
- **Mock Testing**: Comprehensive test framework with mock providers for development
- **CLI Tool**: Professional command-line interface for SMS/Voice operations
- **Monitoring**: Built-in logging, metrics, and error tracking
- **Production Ready**: Comprehensive error handling, rate limiting, and retry logic

## 🏗️ Architecture

This framework uses clean architecture principles with clear separation between:

- **Interfaces**: Core contracts and data models
- **Providers**: Implementation-specific SMS/Voice service integrations  
- **Repository**: Data persistence layer abstraction
- **CLI**: Command-line interface for operations
- **Testing**: Mock implementations for development and testing

## 📦 Quick Start

### Installation

```bash
# Install CLI tool
go install github.com/Heirloomz/sms-abstraction-framework-library/cmd/sms-cli@latest

# Or download binary
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-darwin-arm64 -o sms-cli
chmod +x sms-cli
```

### Basic Usage

```go
package main

import (
    "context"
    "log"
    
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
    "github.com/Heirloomz/sms-abstraction-framework-library/test/mocks"
)

func main() {
    ctx := context.Background()
    
    // Create SMS provider (using mock for demo)
    smsProvider := mocks.NewMockSMSProvider()
    defer smsProvider.Close()
    
    // Send SMS
    request := interfaces.SMSRequest{
        To:   "+1234567890",
        From: "+0987654321", 
        Body: "Hello from SMS Framework!",
        MessageType: interfaces.MessageTypeSMS,
        Priority: interfaces.MessagePriorityNormal,
    }
    
    response, err := smsProvider.Send(ctx, request)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("SMS sent! ID: %s, Status: %s", 
        response.MessageID, response.Status)
}
```

### CLI Usage

```bash
# Test framework functionality
./sms-cli test health
./sms-cli test framework

# Send SMS (with mock provider)  
./sms-cli sms send +1234567890 "Hello World"

# Validate phone number
./sms-cli sms validate +1234567890

# Voice call
./sms-cli voice call +1234567890
```

## 📚 Documentation

- **[Getting Started](GETTING_STARTED.md)** - Quick setup guide
- **[Installation](INSTALLATION.md)** - Detailed installation instructions
- **[API Reference](docs/API_REFERENCE.md)** - Complete API documentation
- **[CLI Guide](docs/CLI_GUIDE.md)** - Command-line interface documentation
- **[Architecture](docs/ARCHITECTURE.md)** - System design and patterns
- **[Provider Development](docs/PROVIDER_DEVELOPMENT.md)** - Creating custom providers

## 🔧 Development

### Prerequisites

- Go 1.21+ 
- Git

### Setup

```bash
# Clone repository
git clone https://github.com/Heirloomz/sms-abstraction-framework-library.git
cd sms-abstraction-framework-library

# Build CLI
go build -o sms-cli ./cmd/sms-cli

# Run tests
go test ./...

# Test framework
./sms-cli test framework
```

### Project Structure

```
├── cmd/sms-cli/           # CLI application
├── pkg/interfaces/        # Core interfaces and contracts
├── test/mocks/           # Mock implementations for testing
├── examples/             # Usage examples
├── docs/                 # Documentation
└── README.md
```

## 🤝 Contributing

We welcome contributions! This library is designed to be:

- **Extensible**: Easy to add new providers
- **Testable**: Comprehensive mock implementations
- **Maintainable**: Clean architecture and good documentation
- **Production Ready**: Robust error handling and monitoring

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

- 🐛 **Issues**: [GitHub Issues](https://github.com/Heirloomz/sms-abstraction-framework-library/issues)
- 📧 **Email**: support@heirloomz.com
- 💬 **Community**: [Discord](https://discord.gg/heirloomz)
- 📖 **Documentation**: [docs.heirloomz.com](https://docs.heirloomz.com)

---

**SMS Abstraction Framework Library** - Making SMS and Voice communication simple and provider-agnostic.