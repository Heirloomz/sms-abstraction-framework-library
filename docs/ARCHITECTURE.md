# Architecture Guide

Comprehensive guide to the SMS Abstraction Framework architecture, design patterns, and system components. This document explains how the framework is structured and how its components work together to provide a scalable, maintainable SMS/Voice communication system.

## Table of Contents

- [Overview](#overview)
- [Architecture Principles](#architecture-principles)
- [System Architecture](#system-architecture)
- [Core Components](#core-components)
- [Design Patterns](#design-patterns)
- [Provider Architecture](#provider-architecture)
- [Data Flow](#data-flow)
- [Security Architecture](#security-architecture)
- [Scalability and Performance](#scalability-and-performance)
- [Extension Points](#extension-points)
- [Deployment Architecture](#deployment-architecture)

## Overview

The SMS Abstraction Framework follows a layered, plugin-based architecture that separates concerns and enables extensibility. The framework is designed around the principles of clean architecture, dependency inversion, and provider abstraction.

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Application Layer                        │
├─────────────────┬─────────────────┬─────────────────────────────┤
│   CLI Tool      │   Web API       │   Direct Integration        │
│   (Interactive) │   (REST/HTTP)   │   (Library Usage)           │
└─────────────────┴─────────────────┴─────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────────┐
│                       Framework Core                            │
├─────────────────┬─────────────────┬─────────────────────────────┤
│ Provider Factory│ Template Engine │ Phone Validator            │
│ Message Queue   │ Rate Limiter    │ Delivery Tracker           │
│ Config Manager  │ Metrics         │ Event System               │
└─────────────────┴─────────────────┴─────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────────┐
│                      Interface Layer                            │
├─────────────────┬─────────────────┬─────────────────────────────┤
│ SMS Provider    │ Voice Provider  │ Repository                  │
│ Interface       │ Interface       │ Interface                   │
└─────────────────┴─────────────────┴─────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────────┐
│                    Implementation Layer                         │
├─────────────────┬─────────────────┬─────────────────────────────┤
│ Twilio Provider │ VAPI Provider   │ Mock Provider               │
│ PostgreSQL Repo │ SQLite Repo     │ Memory Repo                 │
└─────────────────┴─────────────────┴─────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────────┐
│                      External Services                          │
├─────────────────┬─────────────────┬─────────────────────────────┤
│ Twilio API      │ VAPI API        │ Database Systems            │
│ Voice Services  │ AI Models       │ Webhook Endpoints           │
└─────────────────┴─────────────────┴─────────────────────────────┘
```

## Architecture Principles

### 1. Separation of Concerns

Each component has a single, well-defined responsibility:
- **Providers**: Handle external service communication
- **Core Services**: Implement business logic
- **Interfaces**: Define contracts between layers
- **Repositories**: Manage data persistence

### 2. Dependency Inversion

The framework depends on abstractions, not concrete implementations:
```go
// Good: Depends on interface
type SMSService struct {
    provider interfaces.SMSProvider
    repo     interfaces.Repository
}

// Avoid: Direct dependency on concrete implementation
type SMSService struct {
    twilioClient *twilio.Client
    database     *sql.DB
}
```

### 3. Provider Abstraction

All external services are abstracted behind interfaces:
- Enables easy switching between providers
- Facilitates testing with mock implementations
- Allows provider-specific optimizations
- Supports fallback and redundancy patterns

### 4. Configuration-Driven

System behavior is controlled through configuration:
- Provider selection
- Feature toggles
- Rate limits and timeouts
- Security settings

### 5. Extensibility

New functionality can be added without modifying core components:
- Plugin architecture for providers
- Event system for integrations
- Middleware pattern for request processing
- Template system for message customization

## System Architecture

### Layered Architecture

The framework is organized into distinct layers with clear boundaries:

#### 1. Application Layer
Provides different interfaces for framework usage:

```go
// CLI Application
type CLIApp struct {
    factory    *sms.ProviderFactory
    config     *config.Config
    repository interfaces.Repository
}

// HTTP API Server
type APIServer struct {
    router     *gin.Engine
    smsService *SMSService
    middleware []Middleware
}

// Direct Library Usage
func SendSMS(provider interfaces.SMSProvider, req interfaces.SMSRequest) error {
    return provider.Send(context.Background(), req)
}
```

#### 2. Service Layer
Contains business logic and orchestration:

```go
type SMSService struct {
    factory     *ProviderFactory
    templates   *TemplateEngine
    validator   *PhoneValidator
    rateLimiter *RateLimiter
    tracker     *DeliveryTracker
    repository  interfaces.Repository
}

func (s *SMSService) SendMessage(ctx context.Context, req SendMessageRequest) (*SendMessageResponse, error) {
    // 1. Validate phone number
    // 2. Apply rate limiting
    // 3. Render template if needed
    // 4. Send via provider
    // 5. Store in repository
    // 6. Track delivery
}
```

#### 3. Infrastructure Layer
Handles external integrations and persistence:

```go
// Provider implementations
type TwilioProvider struct {
    client      *twilio.RestClient
    rateLimiter *RateLimiter
    config      TwilioConfig
}

// Repository implementations
type PostgresRepository struct {
    db     *sql.DB
    logger *log.Logger
}
```

### Component Diagram

```mermaid
graph TB
    subgraph "Application Layer"
        CLI[CLI Tool]
        API[HTTP API]
        LIB[Library Usage]
    end
    
    subgraph "Service Layer"
        SMS[SMS Service]
        VOICE[Voice Service]
        TEMPLATE[Template Engine]
        VALIDATOR[Phone Validator]
    end
    
    subgraph "Core Layer"
        FACTORY[Provider Factory]
        QUEUE[Message Queue]
        LIMITER[Rate Limiter]
        TRACKER[Delivery Tracker]
    end
    
    subgraph "Interface Layer"
        ISMSP[SMS Provider Interface]
        IVOICE[Voice Provider Interface]
        IREPO[Repository Interface]
    end
    
    subgraph "Implementation Layer"
        TWILIO[Twilio Provider]
        VAPI[VAPI Provider]
        MOCK[Mock Provider]
        POSTGRES[PostgreSQL Repo]
    end
    
    CLI --> SMS
    API --> SMS
    LIB --> ISMSP
    
    SMS --> FACTORY
    SMS --> TEMPLATE
    SMS --> VALIDATOR
    VOICE --> FACTORY
    
    FACTORY --> ISMSP
    FACTORY --> IVOICE
    SMS --> IREPO
    
    ISMSP --> TWILIO
    ISMSP --> MOCK
    IVOICE --> VAPI
    IREPO --> POSTGRES
```

## Core Components

### 1. Provider Factory

The Provider Factory is responsible for creating and managing provider instances.

```go
type ProviderFactory struct {
    configs         map[ProviderType]*ProviderConfig
    defaultProvider ProviderType
    instances       map[ProviderType]interfaces.SMSProvider
    mutex           sync.RWMutex
}

// Features:
// - Lazy initialization of providers
// - Configuration validation
// - Instance reuse and caching
// - Thread-safe operations
// - Environment-based configuration
```

**Key Responsibilities:**
- Provider registration and discovery
- Configuration management
- Instance lifecycle management
- Error handling and fallbacks

### 2. Template Engine

Handles message template rendering with variable substitution.

```go
type TemplateEngine struct {
    templates   map[string]*Template
    functions   template.FuncMap
    cache       *lru.Cache
    strictMode  bool
}

// Features:
// - Go template syntax support
// - Custom function registration
// - Template caching
// - Validation and error handling
// - Conditional logic support
```

**Template Example:**
```go
template := `Hi {{.Name}}, 
{{if .IsUrgent}}URGENT: {{end}}Your appointment is {{.Date}} at {{.Time}}.
{{if .Location}}Location: {{.Location}}{{end}}
Reply STOP to opt out.`
```

### 3. Phone Validator

Validates phone numbers and provides carrier information.

```go
type PhoneValidator struct {
    provider    interfaces.SMSProvider
    cache       *ValidationCache
    rateLimiter *RateLimiter
}

// Features:
// - E.164 format validation
// - Carrier lookup integration
// - Country code detection
// - Result caching
// - Batch validation support
```

### 4. Rate Limiter

Controls request rates to prevent API throttling.

```go
type RateLimiter struct {
    limiters map[string]*rate.Limiter
    config   RateLimiterConfig
    mutex    sync.RWMutex
}

// Features:
// - Token bucket algorithm
// - Per-provider rate limits
// - Burst capacity handling
// - Automatic cleanup
// - Metrics collection
```

### 5. Delivery Tracker

Monitors message delivery status.

```go
type DeliveryTracker struct {
    provider     interfaces.SMSProvider
    pollInterval time.Duration
    maxRetries   int
    backoff      BackoffStrategy
}

// Features:
// - Automatic status polling
// - Configurable retry logic
// - Event-driven notifications
// - Batch status checking
// - Timeout handling
```

## Design Patterns

### 1. Factory Pattern

Used for creating provider instances:

```go
// Abstract factory
type ProviderFactory interface {
    CreateProvider(providerType ProviderType) (interfaces.SMSProvider, error)
    CreateDefaultProvider() (interfaces.SMSProvider, error)
}

// Concrete factories
func NewTwilioProviderFactory() ProviderFactoryFunc { ... }
func NewMockProviderFactory() ProviderFactoryFunc { ... }
```

### 2. Strategy Pattern

Different providers implement the same interface:

```go
type SMSProvider interface {
    Send(ctx context.Context, req SMSRequest) (*SMSResponse, error)
    GetStatus(ctx context.Context, messageID string) (*SMSStatus, error)
}

// Different strategies
type TwilioProvider struct { ... }
type VAPIProvider struct { ... }
type MockProvider struct { ... }
```

### 3. Decorator Pattern

Add functionality without modifying core components:

```go
// Base provider
type BaseProvider struct {
    provider interfaces.SMSProvider
}

// Rate limiting decorator
type RateLimitedProvider struct {
    BaseProvider
    rateLimiter *RateLimiter
}

func (p *RateLimitedProvider) Send(ctx context.Context, req SMSRequest) (*SMSResponse, error) {
    if err := p.rateLimiter.Wait(ctx); err != nil {
        return nil, err
    }
    return p.provider.Send(ctx, req)
}

// Metrics decorator
type MetricsProvider struct {
    BaseProvider
    metrics *Metrics
}

// Retry decorator
type RetryProvider struct {
    BaseProvider
    maxRetries int
    backoff    BackoffStrategy
}
```

### 4. Observer Pattern

Event system for notifications:

```go
type EventBus struct {
    subscribers map[EventType][]EventHandler
    mutex       sync.RWMutex
}

type EventHandler func(event Event) error

// Usage
eventBus.Subscribe(MessageSentEvent, func(event Event) error {
    log.Printf("Message sent: %v", event.Data)
    return nil
})

eventBus.Publish(MessageSentEvent, Event{
    Type: MessageSentEvent,
    Data: map[string]interface{}{
        "message_id": resp.MessageID,
        "status":     resp.Status,
    },
})
```

### 5. Repository Pattern

Data access abstraction:

```go
type Repository interface {
    SaveMessage(ctx context.Context, message *Message) error
    GetMessage(ctx context.Context, messageID string) (*Message, error)
    ListMessages(ctx context.Context, filter MessageFilter) ([]*Message, error)
}

// Different implementations
type PostgresRepository struct { ... }
type SQLiteRepository struct { ... }
type MemoryRepository struct { ... }
```

### 6. Builder Pattern

Complex configuration construction:

```go
type ConfigBuilder struct {
    config *Config
}

func NewConfigBuilder() *ConfigBuilder {
    return &ConfigBuilder{config: &Config{}}
}

func (b *ConfigBuilder) WithProvider(provider ProviderType) *ConfigBuilder {
    b.config.Provider = provider
    return b
}

func (b *ConfigBuilder) WithTwilio(accountSID, authToken string) *ConfigBuilder {
    b.config.Twilio = &TwilioConfig{
        AccountSID: accountSID,
        AuthToken:  authToken,
    }
    return b
}

func (b *ConfigBuilder) Build() *Config {
    return b.config
}

// Usage
config := NewConfigBuilder().
    WithProvider(ProviderTypeTwilio).
    WithTwilio("ACxxxxx", "token").
    Build()
```

## Provider Architecture

### Provider Interface Design

All providers implement a common interface while maintaining provider-specific optimizations:

```go
type SMSProvider interface {
    // Core operations - required by all providers
    Send(ctx context.Context, req SMSRequest) (*SMSResponse, error)
    GetStatus(ctx context.Context, messageID string) (*SMSStatus, error)
    
    // Optional operations - may return NotImplemented error
    ValidateNumber(ctx context.Context, phoneNumber string) (*NumberValidation, error)
    
    // Metadata and lifecycle
    GetProviderInfo() ProviderInfo
    Close() error
}
```

### Provider Implementation Structure

```go
type TwilioProvider struct {
    // Core client
    client *twilio.RestClient
    
    // Configuration
    config TwilioConfig
    
    // Features
    rateLimiter *RateLimiter
    metrics     *Metrics
    logger      *log.Logger
    
    // State management
    closed bool
    mutex  sync.RWMutex
}

func NewTwilioProvider(config TwilioConfig) (*TwilioProvider, error) {
    // 1. Validate configuration
    // 2. Initialize client
    // 3. Setup rate limiting
    // 4. Configure logging
    // 5. Return provider instance
}
```

### Provider Registration

```go
// Registration system
type ProviderRegistry struct {
    factories map[ProviderType]ProviderFactoryFunc
    mutex     sync.RWMutex
}

func (r *ProviderRegistry) Register(providerType ProviderType, factory ProviderFactoryFunc) {
    r.mutex.Lock()
    defer r.mutex.Unlock()
    r.factories[providerType] = factory
}

// Auto-registration via init functions
func init() {
    DefaultProviderRegistry.Register(ProviderTypeTwilio, NewTwilioProviderFactory())
    DefaultProviderRegistry.Register(ProviderTypeVAPI, NewVAPIProviderFactory())
    DefaultProviderRegistry.Register(ProviderTypeMock, NewMockProviderFactory())
}
```

## Data Flow

### SMS Sending Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant S as SMS Service
    participant V as Validator
    participant T as Template Engine
    participant R as Rate Limiter
    participant P as Provider
    participant D as Database
    participant TR as Tracker
    
    C->>S: SendMessage(request)
    S->>V: ValidateNumber(phone)
    V-->>S: ValidationResult
    S->>T: RenderTemplate(template, data)
    T-->>S: RenderedMessage
    S->>R: CheckRateLimit()
    R-->>S: RateLimitOK
    S->>P: Send(SMSRequest)
    P-->>S: SMSResponse
    S->>D: SaveMessage(message)
    D-->>S: Success
    S->>TR: TrackDelivery(messageID)
    S-->>C: SendMessageResponse
    
    TR->>P: GetStatus(messageID)
    P-->>TR: SMSStatus
    TR->>D: UpdateStatus(messageID, status)
```

### Voice Call Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant V as Voice Service
    participant P as VAPI Provider
    participant A as AI Assistant
    participant W as Webhook Handler
    
    C->>V: CreateCall(request)
    V->>P: CreateCall(VoiceCallRequest)
    P-->>V: VoiceCallResponse
    V-->>C: CallID, Status
    
    P->>A: InitiateCall()
    A-->>P: CallStarted
    P->>W: CallStartedWebhook
    
    A->>A: ConversationLoop
    A-->>P: CallEvents
    P->>W: CallEventWebhooks
    
    A-->>P: CallEnded
    P->>W: CallEndedWebhook
    P->>V: UpdateCallStatus()
```

### Template Rendering Flow

```mermaid
graph LR
    A[Template Request] --> B[Load Template]
    B --> C{Template Cached?}
    C -->|Yes| D[Get from Cache]
    C -->|No| E[Load from Storage]
    E --> F[Parse Template]
    F --> G[Cache Template]
    G --> D
    D --> H[Validate Data]
    H --> I[Execute Template]
    I --> J[Apply Functions]
    J --> K[Return Result]
```

## Security Architecture

### Authentication and Authorization

```go
type AuthenticationMiddleware struct {
    authService AuthService
    config      AuthConfig
}

func (m *AuthenticationMiddleware) Authenticate(req *http.Request) (*AuthContext, error) {
    // 1. Extract credentials
    // 2. Validate credentials
    // 3. Check permissions
    // 4. Return auth context
}

type AuthContext struct {
    UserID      string
    Permissions []Permission
    RateLimit   *RateLimit
}
```

### Data Encryption

```go
type EncryptionService struct {
    algorithm string
    key       []byte
    iv        []byte
}

func (e *EncryptionService) EncryptField(data string) (string, error) {
    // AES-256-GCM encryption
}

func (e *EncryptionService) DecryptField(encryptedData string) (string, error) {
    // AES-256-GCM decryption
}

// Usage in repository
type SecureRepository struct {
    base       Repository
    encryption *EncryptionService
}

func (r *SecureRepository) SaveMessage(ctx context.Context, message *Message) error {
    // Encrypt sensitive fields
    encryptedPhone, _ := r.encryption.EncryptField(message.To)
    encryptedBody, _ := r.encryption.EncryptField(message.Body)
    
    secureMessage := *message
    secureMessage.To = encryptedPhone
    secureMessage.Body = encryptedBody
    
    return r.base.SaveMessage(ctx, &secureMessage)
}
```

### Input Validation and Sanitization

```go
type ValidationRules struct {
    PhoneNumber *PhoneNumberRule
    MessageBody *MessageBodyRule
    Template    *TemplateRule
}

type PhoneNumberRule struct {
    Required      bool
    Format        string // E.164
    AllowedRegions []string
}

type MessageBodyRule struct {
    Required   bool
    MaxLength  int
    AllowHTML  bool
    Sanitize   bool
}

func ValidateRequest(req *SMSRequest, rules *ValidationRules) error {
    // 1. Validate phone number format
    // 2. Check message length
    // 3. Sanitize content
    // 4. Validate against rules
}
```

### Rate Limiting and DDoS Protection

```go
type SecurityMiddleware struct {
    rateLimiter *RateLimiter
    ipWhitelist []string
    blacklist   *Blacklist
}

func (m *SecurityMiddleware) CheckSecurity(req *http.Request) error {
    ip := GetClientIP(req)
    
    // 1. Check IP blacklist
    if m.blacklist.IsBlocked(ip) {
        return ErrIPBlocked
    }
    
    // 2. Check rate limits
    if !m.rateLimiter.Allow(ip) {
        return ErrRateLimitExceeded
    }
    
    // 3. Validate request size
    // 4. Check for malicious patterns
    
    return nil
}
```

## Scalability and Performance

### Horizontal Scaling

The framework is designed for horizontal scaling:

```go
// Stateless service design
type SMSService struct {
    // No instance state - all state in external systems
    factory    *ProviderFactory
    repository interfaces.Repository
    cache      interfaces.Cache
}

// Load balancing support
type LoadBalancer struct {
    providers []interfaces.SMSProvider
    strategy  LoadBalancingStrategy
}

func (lb *LoadBalancer) Send(ctx context.Context, req SMSRequest) (*SMSResponse, error) {
    provider := lb.strategy.SelectProvider(lb.providers)
    return provider.Send(ctx, req)
}
```

### Connection Pooling

```go
type ConnectionPool struct {
    providers []interfaces.SMSProvider
    available chan interfaces.SMSProvider
    maxSize   int
    current   int
    mutex     sync.Mutex
}

func (p *ConnectionPool) Get() interfaces.SMSProvider {
    select {
    case provider := <-p.available:
        return provider
    default:
        if p.current < p.maxSize {
            return p.createProvider()
        }
        return <-p.available // Block until available
    }
}
```

### Caching Strategy

```go
type CacheStrategy struct {
    phoneValidation *Cache // Long TTL (hours)
    templates       *Cache // Medium TTL (minutes)
    providerStatus  *Cache // Short TTL (seconds)
}

// Multi-level caching
type MultiLevelCache struct {
    l1 *MemoryCache  // Fast, small
    l2 *RedisCache   // Shared, medium
    l3 *DatabaseCache // Persistent, slow
}
```

### Asynchronous Processing

```go
type MessageQueue struct {
    queue    chan *QueuedMessage
    workers  int
    handlers map[MessageType]MessageHandler
}

func (mq *MessageQueue) EnqueueMessage(msg *QueuedMessage) error {
    select {
    case mq.queue <- msg:
        return nil
    default:
        return ErrQueueFull
    }
}

func (mq *MessageQueue) StartWorkers() {
    for i := 0; i < mq.workers; i++ {
        go mq.worker()
    }
}

func (mq *MessageQueue) worker() {
    for msg := range mq.queue {
        handler := mq.handlers[msg.Type]
        if err := handler.Handle(msg); err != nil {
            // Retry logic or dead letter queue
        }
    }
}
```

## Extension Points

### Custom Provider Development

```go
type CustomProvider struct {
    config CustomConfig
    client *CustomClient
}

func (p *CustomProvider) Send(ctx context.Context, req SMSRequest) (*SMSResponse, error) {
    // Custom implementation
}

// Register custom provider
func init() {
    sms.RegisterProvider("custom", NewCustomProviderFactory())
}
```

### Middleware System

```go
type Middleware interface {
    Process(ctx context.Context, req *SMSRequest, next MiddlewareFunc) (*SMSResponse, error)
}

type MiddlewareFunc func(ctx context.Context, req *SMSRequest) (*SMSResponse, error)

// Logging middleware
type LoggingMiddleware struct {
    logger *log.Logger
}

func (m *LoggingMiddleware) Process(ctx context.Context, req *SMSRequest, next MiddlewareFunc) (*SMSResponse, error) {
    start := time.Now()
    m.logger.Printf("Sending SMS to %s", req.To)
    
    resp, err := next(ctx, req)
    
    duration := time.Since(start)
    if err != nil {
        m.logger.Printf("SMS failed after %s: %v", duration, err)
    } else {
        m.logger.Printf("SMS sent successfully in %s: %s", duration, resp.MessageID)
    }
    
    return resp, err
}
```

### Plugin Architecture

```go
type Plugin interface {
    Name() string
    Version() string
    Initialize(config map[string]interface{}) error
    Shutdown() error
}

type PluginManager struct {
    plugins map[string]Plugin
    config  *PluginConfig
}

func (pm *PluginManager) LoadPlugin(path string) error {
    // Dynamic loading of plugins
}
```

### Event Hooks

```go
type EventHook interface {
    OnMessageSent(ctx context.Context, event *MessageSentEvent) error
    OnMessageDelivered(ctx context.Context, event *MessageDeliveredEvent) error
    OnMessageFailed(ctx context.Context, event *MessageFailedEvent) error
}

type WebhookHook struct {
    url    string
    client *http.Client
}

func (h *WebhookHook) OnMessageSent(ctx context.Context, event *MessageSentEvent) error {
    return h.sendWebhook("message.sent", event)
}
```

## Deployment Architecture

### Containerized Deployment

```dockerfile
# Multi-stage build
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o sms-cli ./cmd/cli

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/sms-cli .
CMD ["./sms-cli"]
```

### Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: sms-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: sms-service
  template:
    metadata:
      labels:
        app: sms-service
    spec:
      containers:
      - name: sms-service
        image: sms-framework:latest
        env:
        - name: SMS_PROVIDER
          value: "twilio"
        - name: TWILIO_ACCOUNT_SID
          valueFrom:
            secretKeyRef:
              name: sms-secrets
              key: twilio-sid
        ports:
        - containerPort: 8080
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
```

### Service Mesh Integration

```yaml
apiVersion: v1
kind: ServiceMonitor
metadata:
  name: sms-service-metrics
spec:
  selector:
    matchLabels:
      app: sms-service
  endpoints:
  - port: metrics
    interval: 30s
    path: /metrics
```

This architecture guide provides a comprehensive overview of how the SMS Abstraction Framework is designed and structured. The modular, interface-driven architecture enables flexibility, testability, and scalability while maintaining clean separation of concerns.

---

Next: [Provider Development Guide](PROVIDER_DEVELOPMENT.md) - Learn how to build custom SMS and Voice providers.