# Installation Guide

This guide provides detailed instructions for installing the SMS Abstraction Framework across different platforms and deployment scenarios.

## Table of Contents

- [System Requirements](#system-requirements)
- [Installation Methods](#installation-methods)
  - [Binary Installation](#binary-installation)
  - [Package Managers](#package-managers)
  - [From Source](#from-source)
  - [Docker Installation](#docker-installation)
  - [Go Module](#go-module)
- [Verification](#verification)
- [Upgrading](#upgrading)
- [Uninstallation](#uninstallation)
- [Troubleshooting](#troubleshooting)

## System Requirements

### Minimum Requirements

- **Operating System**: macOS 10.15+, Linux (kernel 3.10+), Windows 10+
- **Architecture**: AMD64 or ARM64
- **Memory**: 128MB RAM
- **Disk Space**: 50MB for binary and dependencies
- **Network**: Internet connection for SMS provider APIs

### For Building from Source

- **Go**: Version 1.21 or higher
- **Git**: For cloning the repository
- **Make**: Optional, for using Makefiles
- **GCC**: For CGO dependencies (optional)

## Installation Methods

### Binary Installation

Pre-compiled binaries are available for all major platforms. This is the recommended installation method for most users.

#### macOS

```bash
# Apple Silicon (M1/M2/M3)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-darwin-arm64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# Intel Macs
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-darwin-amd64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/
```

#### Linux

```bash
# AMD64 (most common)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-linux-amd64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# ARM64 (Raspberry Pi 4, AWS Graviton)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-linux-arm64 -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# ARM (32-bit, older Raspberry Pi)
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-linux-arm -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/
```

#### Windows

```powershell
# PowerShell (Run as Administrator)
Invoke-WebRequest -Uri "https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-windows-amd64.exe" -OutFile "sms-cli.exe"
Move-Item -Path "sms-cli.exe" -Destination "C:\Windows\System32\"

# Or download manually and add to PATH
```

#### Automated Installation Script

```bash
# Universal installation script
curl -fsSL https://raw.githubusercontent.com/heirloomz/backend/main/install.sh | bash
```

### Package Managers

#### Homebrew (macOS/Linux)

```bash
# Add the tap
brew tap heirloomz/sms-framework

# Install
brew install sms-cli

# Upgrade
brew upgrade sms-cli
```

#### APT (Debian/Ubuntu)

```bash
# Add the repository
curl -fsSL https://packages.heirloomz.com/gpg | sudo apt-key add -
echo "deb https://packages.heirloomz.com/apt stable main" | sudo tee /etc/apt/sources.list.d/heirloomz.list

# Install
sudo apt update
sudo apt install sms-cli
```

#### YUM/DNF (RHEL/Fedora/CentOS)

```bash
# Add the repository
sudo cat > /etc/yum.repos.d/heirloomz.repo << EOF
[heirloomz]
name=Heirloomz Repository
baseurl=https://packages.heirloomz.com/yum/\$basearch
enabled=1
gpgcheck=1
gpgkey=https://packages.heirloomz.com/gpg
EOF

# Install
sudo yum install sms-cli
# or
sudo dnf install sms-cli
```

#### Snap

```bash
# Install from Snap Store
sudo snap install sms-cli

# Classic confinement (full system access)
sudo snap install sms-cli --classic
```

### From Source

Building from source gives you the latest development version and allows customization.

#### Prerequisites

```bash
# Install Go 1.21+
# macOS
brew install go

# Linux (Ubuntu/Debian)
sudo apt install golang-go

# Or download from https://golang.org/dl/
```

#### Build Steps

```bash
# Clone the repository
git clone https://github.com/Heirloomz/sms-abstraction-framework-library.git
cd backend

# Install dependencies
go mod download

# Build the CLI tool
cd tools
./build_sms_cli.sh

# Or build manually
go build -o sms-cli -ldflags="-s -w" ./sms-cli.go

# Install system-wide
sudo mv sms-cli /usr/local/bin/

# Or add to PATH
export PATH=$PATH:$(pwd)
```

#### Build Options

```bash
# Build with specific features
go build -tags "twilio vapi" -o sms-cli ./sms-cli.go

# Cross-compile for different platforms
GOOS=linux GOARCH=amd64 go build -o sms-cli-linux-amd64 ./sms-cli.go
GOOS=darwin GOARCH=arm64 go build -o sms-cli-darwin-arm64 ./sms-cli.go
GOOS=windows GOARCH=amd64 go build -o sms-cli.exe ./sms-cli.go

# Build with version information
VERSION=$(git describe --tags --always --dirty)
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
go build -ldflags="-X main.Version=$VERSION -X main.BuildTime=$BUILD_TIME" -o sms-cli ./sms-cli.go
```

### Docker Installation

Docker provides isolated, reproducible environments.

#### Pull from Docker Hub

```bash
# Pull the latest image
docker pull heirloomz/sms-cli:latest

# Run the CLI
docker run --rm -it \
  -e TWILIO_ACCOUNT_SID="your_sid" \
  -e TWILIO_AUTH_TOKEN="your_token" \
  -e TWILIO_FROM_NUMBER="+1234567890" \
  heirloomz/sms-cli:latest send --to="+19876543210" --message="Hello"

# Create an alias for convenience
alias sms-cli='docker run --rm -it --env-file ~/.sms-cli.env heirloomz/sms-cli:latest'
```

#### Build Docker Image

```bash
# Clone the repository
git clone https://github.com/Heirloomz/sms-abstraction-framework-library.git
cd backend

# Build the image
docker build -t sms-cli .

# Multi-stage build for smaller image
docker build -f Dockerfile.alpine -t sms-cli:alpine .
```

#### Docker Compose

```yaml
# docker-compose.yml
version: '3.8'
services:
  sms-cli:
    image: heirloomz/sms-cli:latest
    environment:
      - SMS_PROVIDER=twilio
      - TWILIO_ACCOUNT_SID=${TWILIO_ACCOUNT_SID}
      - TWILIO_AUTH_TOKEN=${TWILIO_AUTH_TOKEN}
      - TWILIO_FROM_NUMBER=${TWILIO_FROM_NUMBER}
    volumes:
      - ./config:/app/config
      - ./logs:/app/logs
```

### Go Module

For integrating the SMS framework into your Go applications:

#### As a Dependency

```bash
# Initialize your module
go mod init your-app

# Add the SMS framework
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces

# Update dependencies
go mod tidy
```

#### Example Usage

```go
// main.go
package main

import (
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms"
    "github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces"
)

func main() {
    factory, _ := sms.NewProviderFactoryFromEnv()
    provider, _ := factory.CreateDefaultProvider()
    defer provider.Close()
    
    // Use the provider...
}
```

## Verification

After installation, verify everything is working correctly:

### Check Version

```bash
# Display version information
sms-cli --version

# Expected output:
# SMS CLI v1.0.0 (built 2024-01-15T10:30:00Z)
# Go version: go1.21.5
# Platform: darwin/arm64
```

### Run Diagnostics

```bash
# Check system compatibility
sms-cli diagnose

# Expected output:
# ✅ System Check
# OS: macOS 14.0 (supported)
# Architecture: arm64 (supported)
# Go Runtime: 1.21.5
# Available Memory: 16GB
# Network: Connected
# 
# ✅ Configuration Check
# Config File: Found at ~/.sms-cli/config.yaml
# Environment Variables: 3 SMS-related variables set
# 
# ✅ Provider Check
# Available Providers: twilio, mock
# Default Provider: twilio
# Provider Status: Configured
```

### Test Installation

```bash
# Test with mock provider
SMS_PROVIDER=mock sms-cli send --to="+1234567890" --message="Test"

# If successful, you'll see:
# ✅ SMS sent successfully!
# Message ID: mock_1234567890
```

## Upgrading

### Binary Upgrade

```bash
# Backup current version
sudo cp /usr/local/bin/sms-cli /usr/local/bin/sms-cli.backup

# Download and install new version
curl -L https://github.com/Heirloomz/sms-abstraction-framework-library/releases/latest/download/sms-cli-$(uname -s)-$(uname -m) -o sms-cli
chmod +x sms-cli
sudo mv sms-cli /usr/local/bin/

# Verify upgrade
sms-cli --version
```

### Package Manager Upgrade

```bash
# Homebrew
brew upgrade sms-cli

# APT
sudo apt update && sudo apt upgrade sms-cli

# YUM/DNF
sudo yum update sms-cli
# or
sudo dnf update sms-cli

# Snap
sudo snap refresh sms-cli
```

### Go Module Upgrade

```bash
# Update to latest version
go get -u github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms@latest
go get -u github.com/Heirloomz/sms-abstraction-framework-library/pkg/interfaces@latest

# Update to specific version
go get github.com/Heirloomz/sms-abstraction-framework-library/pkg/sms@v1.2.3

# Update all dependencies
go get -u ./...
go mod tidy
```

## Uninstallation

### Binary Uninstallation

```bash
# Remove the binary
sudo rm /usr/local/bin/sms-cli

# Remove configuration and data (optional)
rm -rf ~/.sms-cli
rm -rf ~/.config/sms-cli
```

### Package Manager Uninstallation

```bash
# Homebrew
brew uninstall sms-cli

# APT
sudo apt remove sms-cli
sudo apt purge sms-cli  # Also remove config files

# YUM/DNF
sudo yum remove sms-cli
# or
sudo dnf remove sms-cli

# Snap
sudo snap remove sms-cli
```

### Docker Cleanup

```bash
# Remove container
docker rm sms-cli

# Remove image
docker rmi heirloomz/sms-cli:latest

# Remove all related images
docker images | grep sms-cli | awk '{print $3}' | xargs docker rmi
```

## Troubleshooting

### Common Installation Issues

#### "command not found" after installation

```bash
# Check if binary exists
ls -la /usr/local/bin/sms-cli

# Check PATH
echo $PATH

# Add to PATH if needed
echo 'export PATH=$PATH:/usr/local/bin' >> ~/.bashrc
source ~/.bashrc
```

#### Permission denied

```bash
# Fix permissions
chmod +x sms-cli

# If installing to system directory
sudo mv sms-cli /usr/local/bin/
```

#### "cannot execute binary file"

```bash
# Check architecture
uname -m

# Download correct binary for your architecture
# arm64, amd64, arm, etc.
```

#### SSL/TLS certificate errors

```bash
# Update CA certificates
# macOS
brew install ca-certificates

# Linux
sudo apt update && sudo apt install ca-certificates
# or
sudo yum install ca-certificates
```

### Platform-Specific Issues

#### macOS Gatekeeper

```bash
# If you see "cannot be opened because the developer cannot be verified"
xattr -d com.apple.quarantine sms-cli

# Or allow in System Preferences > Security & Privacy
```

#### Linux SELinux

```bash
# Check SELinux context
ls -Z /usr/local/bin/sms-cli

# Set correct context
sudo restorecon -v /usr/local/bin/sms-cli
```

#### Windows Defender

```powershell
# Add exclusion for false positive
Add-MpPreference -ExclusionPath "C:\Windows\System32\sms-cli.exe"
```

### Getting Help

If you encounter issues not covered here:

1. Check the [Troubleshooting Guide](TROUBLESHOOTING.md)
2. Search [GitHub Issues](https://github.com/Heirloomz/sms-abstraction-framework-library/issues)
3. Join our [Discord Community](https://discord.gg/heirloomz)
4. Email support: support@heirloomz.com

---

Next: [Configuration Guide](CONFIGURATION.md) - Learn how to configure the SMS framework for your needs.