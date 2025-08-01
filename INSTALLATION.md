# Installation Guide - Heirloom SMS Abstraction Framework

This comprehensive installation guide covers all supported platforms and deployment methods for the Heirloom SMS Abstraction Framework.

## Table of Contents

- [System Requirements](#system-requirements)
- [Quick Installation](#quick-installation)
- [Platform-Specific Instructions](#platform-specific-instructions)
- [Docker Installation](#docker-installation)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Build from Source](#build-from-source)
- [Package Managers](#package-managers)
- [Verification](#verification)
- [Configuration](#configuration)
- [Troubleshooting](#troubleshooting)

## System Requirements

### Minimum Requirements
- **OS**: Linux (Ubuntu 18.04+), macOS (10.14+), Windows (10+)
- **Architecture**: x86_64 (amd64) or ARM64
- **Memory**: 256MB RAM
- **Disk**: 100MB free space
- **Network**: Internet access for provider APIs

### Recommended Requirements
- **Memory**: 512MB+ RAM
- **Disk**: 500MB+ free space
- **CPU**: 2+ cores for high-volume usage

### Dependencies
- **Go 1.19+** (if building from source)
- **Docker** (for container deployment)
- **Git** (for source installation)

## Quick Installation

### One-Line Installation Script

```bash
# Linux/macOS
curl -fsSL https://install.heirloom-sms.dev | bash

# Windows (PowerShell)
iwr -useb https://install.heirloom-sms.dev/windows | iex
```

This script will:
- Detect your platform and architecture
- Download the appropriate binary
- Install to the correct system location
- Set up PATH configuration
- Create initial configuration

## Platform-Specific Instructions

### Linux

#### Ubuntu/Debian
```bash
# Method 1: Direct binary download
wget https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-amd64
chmod +x heirloom-cli-linux-amd64
sudo mv heirloom-cli-linux-amd64 /usr/local/bin/heirloom-cli

# Method 2: Using APT repository
echo "deb [trusted=yes] https://apt.heirloom-sms.dev/ /" | sudo tee /etc/apt/sources.list.d/heirloom.list
sudo apt update
sudo apt install heirloom-cli
```

#### CentOS/RHEL/Fedora
```bash
# Method 1: Direct binary download
wget https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-amd64
chmod +x heirloom-cli-linux-amd64
sudo mv heirloom-cli-linux-amd64 /usr/local/bin/heirloom-cli

# Method 2: Using YUM/DNF repository
sudo tee /etc/yum.repos.d/heirloom.repo <<EOF
[heirloom]
name=Heirloom SMS Framework
baseurl=https://yum.heirloom-sms.dev/
enabled=1
gpgcheck=0
EOF
sudo yum install heirloom-cli  # or dnf install heirloom-cli
```

#### Alpine Linux
```bash
wget https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-amd64
chmod +x heirloom-cli-linux-amd64
sudo mv heirloom-cli-linux-amd64 /usr/local/bin/heirloom-cli
```

#### ARM64 Linux
```bash
wget https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-arm64
chmod +x heirloom-cli-linux-arm64
sudo mv heirloom-cli-linux-arm64 /usr/local/bin/heirloom-cli
```

### macOS

#### Intel Macs
```bash
# Method 1: Direct download
curl -L https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-darwin-amd64 -o heirloom-cli
chmod +x heirloom-cli
sudo mv heirloom-cli /usr/local/bin/

# Method 2: Homebrew
brew tap heirloom/sms-framework
brew install heirloom-cli
```

#### Apple Silicon Macs (M1/M2)
```bash
# Method 1: Direct download
curl -L https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-darwin-arm64 -o heirloom-cli
chmod +x heirloom-cli
sudo mv heirloom-cli /usr/local/bin/

# Method 2: Homebrew
brew tap heirloom/sms-framework
brew install heirloom-cli
```

### Windows

#### Windows 10/11 (PowerShell)
```powershell
# Method 1: Direct download
Invoke-WebRequest -Uri "https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-windows-amd64.exe" -OutFile "heirloom-cli.exe"
Move-Item "heirloom-cli.exe" "C:\Windows\System32\"

# Method 2: Chocolatey
choco install heirloom-cli

# Method 3: Scoop
scoop bucket add heirloom https://github.com/heirloom/scoop-bucket.git
scoop install heirloom-cli
```

#### Windows Subsystem for Linux (WSL)
```bash
# Use the Linux installation method
wget https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-amd64
chmod +x heirloom-cli-linux-amd64
sudo mv heirloom-cli-linux-amd64 /usr/local/bin/heirloom-cli
```

## Docker Installation

### Official Docker Image
```bash
# Pull the latest image
docker pull heirloom/sms-framework:latest

# Run interactively
docker run -it --rm heirloom/sms-framework:latest heirloom-cli --help

# Run with configuration
docker run -it --rm \
  -v $(pwd)/config:/etc/heirloom \
  -e HEIRLOOM_CONFIG_PATH=/etc/heirloom/config.yaml \
  heirloom/sms-framework:latest \
  heirloom-cli sms send --to "+1234567890" --message "Hello Docker!"
```

### Docker Compose
Create a `docker-compose.yml` file:

```yaml
version: '3.8'

services:
  heirloom-sms:
    image: heirloom/sms-framework:latest
    container_name: heirloom-sms
    volumes:
      - ./config:/etc/heirloom
      - ./data:/var/lib/heirloom
    environment:
      - HEIRLOOM_CONFIG_PATH=/etc/heirloom/config.yaml
      - HEIRLOOM_LOG_LEVEL=info
    ports:
      - "8080:8080"  # If running HTTP API server
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "heirloom-cli", "test", "health"]
      interval: 30s
      timeout: 10s
      retries: 3

  # Optional: Database for persistent storage
  postgres:
    image: postgres:14
    container_name: heirloom-postgres
    environment:
      POSTGRES_DB: heirloom
      POSTGRES_USER: heirloom
      POSTGRES_PASSWORD: secure_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

volumes:
  postgres_data:
```

Run with:
```bash
docker-compose up -d
```

## Kubernetes Deployment

### Quick Deployment
```bash
# Apply the Kubernetes manifests
kubectl apply -f https://raw.githubusercontent.com/heirloom/sms-framework/main/deploy/kubernetes/namespace.yaml
kubectl apply -f https://raw.githubusercontent.com/heirloom/sms-framework/main/deploy/kubernetes/deployment.yaml
kubectl apply -f https://raw.githubusercontent.com/heirloom/sms-framework/main/deploy/kubernetes/service.yaml
```

### Helm Chart
```bash
# Add the Helm repository
helm repo add heirloom https://charts.heirloom-sms.dev
helm repo update

# Install with default values
helm install heirloom-sms heirloom/sms-framework

# Install with custom values
helm install heirloom-sms heirloom/sms-framework \
  --set config.twilio.accountSid="your_account_sid" \
  --set config.twilio.authToken="your_auth_token" \
  --set replicas=3
```

### Custom Kubernetes Manifest
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: heirloom-sms
  namespace: heirloom
spec:
  replicas: 2
  selector:
    matchLabels:
      app: heirloom-sms
  template:
    metadata:
      labels:
        app: heirloom-sms
    spec:
      containers:
      - name: heirloom-sms
        image: heirloom/sms-framework:latest
        ports:
        - containerPort: 8080
        env:
        - name: HEIRLOOM_CONFIG_PATH
          value: "/etc/heirloom/config.yaml"
        volumeMounts:
        - name: config
          mountPath: /etc/heirloom
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          exec:
            command:
            - heirloom-cli
            - test
            - health
          initialDelaySeconds: 30
          periodSeconds: 10
      volumes:
      - name: config
        configMap:
          name: heirloom-config
```

## Build from Source

### Prerequisites
- Go 1.19 or later
- Git
- Make (optional, for using Makefile)

### Clone and Build
```bash
# Clone the repository
git clone https://github.com/heirloom/sms-framework.git
cd sms-framework/backend

# Build using Go
go mod download
go build -o heirloom-cli cmd/cli/main.go

# Or build using Make
make build

# Install to system
sudo mv heirloom-cli /usr/local/bin/
```

### Build Options
```bash
# Build for specific platform
GOOS=linux GOARCH=amd64 go build -o heirloom-cli-linux-amd64 cmd/cli/main.go

# Build with optimizations
go build -ldflags="-s -w" -o heirloom-cli cmd/cli/main.go

# Build all platforms
make build-all
```

### Development Build
```bash
# Build with development features
go build -tags=dev -o heirloom-cli-dev cmd/cli/main.go

# Build with debug symbols
go build -gcflags="all=-N -l" -o heirloom-cli-debug cmd/cli/main.go
```

## Package Managers

### Homebrew (macOS/Linux)
```bash
# Add tap
brew tap heirloom/sms-framework

# Install
brew install heirloom-cli

# Update
brew upgrade heirloom-cli

# Uninstall
brew uninstall heirloom-cli
```

### APT (Ubuntu/Debian)
```bash
# Add repository
echo "deb [trusted=yes] https://apt.heirloom-sms.dev/ /" | sudo tee /etc/apt/sources.list.d/heirloom.list
sudo apt update

# Install
sudo apt install heirloom-cli

# Update
sudo apt upgrade heirloom-cli

# Uninstall
sudo apt remove heirloom-cli
```

### YUM/DNF (CentOS/RHEL/Fedora)
```bash
# Add repository
sudo tee /etc/yum.repos.d/heirloom.repo <<EOF
[heirloom]
name=Heirloom SMS Framework
baseurl=https://yum.heirloom-sms.dev/
enabled=1
gpgcheck=0
EOF

# Install
sudo yum install heirloom-cli  # or dnf install heirloom-cli

# Update
sudo yum update heirloom-cli

# Uninstall
sudo yum remove heirloom-cli
```

### Chocolatey (Windows)
```powershell
# Install Chocolatey if not already installed
Set-ExecutionPolicy Bypass -Scope Process -Force; [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072; iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))

# Install heirloom-cli
choco install heirloom-cli

# Update
choco upgrade heirloom-cli

# Uninstall
choco uninstall heirloom-cli
```

### Scoop (Windows)
```powershell
# Install Scoop if not already installed
iwr -useb get.scoop.sh | iex

# Add bucket
scoop bucket add heirloom https://github.com/heirloom/scoop-bucket.git

# Install
scoop install heirloom-cli

# Update
scoop update heirloom-cli

# Uninstall
scoop uninstall heirloom-cli
```

## Verification

### Test Installation
```bash
# Check version
heirloom-cli --version

# Check help
heirloom-cli --help

# Run health check
heirloom-cli test health --all

# Test with mock provider
heirloom-cli sms send --to "+1234567890" --message "Test message" --provider mock
```

### Validate Installation
```bash
# Comprehensive validation
heirloom-cli config validate
heirloom-cli test providers
heirloom-cli test config
```

## Configuration

### Create Initial Configuration
```bash
# Create configuration directory
mkdir -p ~/.heirloom

# Generate default configuration
heirloom-cli config init

# Set up Twilio (example)
heirloom-cli config set --provider sms --key twilio_account_sid --value "your_sid"
heirloom-cli config set --provider sms --key twilio_auth_token --value "your_token"
heirloom-cli config set --provider sms --key twilio_phone_number --value "+1234567890"

# Verify configuration
heirloom-cli config show
```

### Configuration File Locations

| Platform | Location |
|----------|----------|
| Linux | `~/.heirloom/config.yaml` |
| macOS | `~/.heirloom/config.yaml` |
| Windows | `%USERPROFILE%\.heirloom\config.yaml` |
| Docker | `/etc/heirloom/config.yaml` |

## Troubleshooting

### Common Issues

#### Permission Denied
```bash
# If you get permission denied, use sudo for system installation
sudo mv heirloom-cli /usr/local/bin/

# Or install to user directory
mkdir -p ~/bin
mv heirloom-cli ~/bin/
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

#### Command Not Found
```bash
# Check if binary is in PATH
which heirloom-cli

# Add to PATH manually
export PATH="/usr/local/bin:$PATH"

# Make permanent
echo 'export PATH="/usr/local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

#### SSL/TLS Issues
```bash
# Update certificates
sudo apt update && sudo apt install ca-certificates  # Ubuntu/Debian
brew update && brew install ca-certificates          # macOS

# Set certificate path
export SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
```

#### Network Connectivity
```bash
# Test internet connectivity
curl -I https://api.twilio.com

# Check DNS resolution
nslookup api.twilio.com

# Test with proxy
export HTTP_PROXY=http://proxy.company.com:8080
export HTTPS_PROXY=http://proxy.company.com:8080
```

### Getting Help

```bash
# Built-in help
heirloom-cli --help
heirloom-cli sms --help
heirloom-cli config --help

# Diagnostic information
heirloom-cli debug info
heirloom-cli debug config
heirloom-cli debug providers
```

### Log Files

Default log locations:
- Linux: `~/.heirloom/logs/heirloom.log`
- macOS: `~/.heirloom/logs/heirloom.log`
- Windows: `%USERPROFILE%\.heirloom\logs\heirloom.log`
- Docker: `/var/log/heirloom/heirloom.log`

## Next Steps

After successful installation:

1. **Read the Quick Start**: [GETTING_STARTED.md](GETTING_STARTED.md)
2. **Configure Providers**: [docs/sms/CONFIGURATION.md](docs/sms/CONFIGURATION.md)
3. **Explore CLI Commands**: [docs/sms/CLI_GUIDE.md](docs/sms/CLI_GUIDE.md)
4. **View Examples**: [docs/sms/examples/](docs/sms/examples/)
5. **API Integration**: [docs/sms/API_REFERENCE.md](docs/sms/API_REFERENCE.md)

## Updates and Maintenance

### Automatic Updates
```bash
# Enable automatic updates (where supported)
heirloom-cli config set --key auto_update --value true

# Check for updates
heirloom-cli update check

# Perform update
heirloom-cli update install
```

### Manual Updates
Follow the same installation process to update to newer versions. The configuration and data will be preserved.

---

For more detailed information, visit our [documentation portal](docs/sms/) or run `heirloom-cli --help` for interactive assistance.