# Deployment Guide - Heirloom SMS Abstraction Framework

This comprehensive guide covers deploying the Heirloom SMS Abstraction Framework in various environments, from development to enterprise production deployments.

## Table of Contents

- [Deployment Overview](#deployment-overview)
- [Environment Preparation](#environment-preparation)
- [Standalone Binary Deployment](#standalone-binary-deployment)
- [Docker Deployment](#docker-deployment)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Cloud Provider Deployments](#cloud-provider-deployments)
- [High Availability Setup](#high-availability-setup)
- [Monitoring and Observability](#monitoring-and-observability)
- [Security Considerations](#security-considerations)
- [Performance Tuning](#performance-tuning)
- [Backup and Recovery](#backup-and-recovery)
- [Troubleshooting](#troubleshooting)

## Deployment Overview

### Deployment Options

| Method | Use Case | Complexity | Scalability | Maintenance |
|--------|----------|------------|-------------|-------------|
| Standalone Binary | Development, Small Scale | Low | Limited | Manual |
| Docker | Development, Testing | Medium | Medium | Semi-automated |
| Kubernetes | Production, Enterprise | High | High | Automated |
| Cloud Services | Managed, Serverless | Medium | High | Minimal |

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    Load Balancer                            │
└─────────────────────┬───────────────────────────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
┌───────▼──────┐ ┌────▼────┐ ┌─────▼──────┐
│   Instance   │ │Instance │ │  Instance  │
│      1       │ │    2    │ │     3      │
└──────────────┘ └─────────┘ └────────────┘
        │             │             │
        └─────────────┼─────────────┘
                      │
    ┌─────────────────▼─────────────────┐
    │            Database               │
    │         (PostgreSQL)              │
    └───────────────────────────────────┘
```

## Environment Preparation

### System Requirements

#### Minimum Requirements
- **CPU**: 1 core
- **Memory**: 512MB RAM
- **Storage**: 2GB available space
- **Network**: Internet access for provider APIs
- **OS**: Linux, macOS, or Windows

#### Production Requirements
- **CPU**: 4+ cores
- **Memory**: 4GB+ RAM
- **Storage**: 20GB+ available space
- **Network**: High-speed internet, redundant connections
- **OS**: Linux (Ubuntu 20.04+ or CentOS 8+)

#### Database Requirements
- **PostgreSQL**: 12+ (recommended: 14+)
- **Memory**: 2GB+ dedicated
- **Storage**: SSD with 100GB+ space
- **Connections**: 100+ concurrent connections

### Pre-deployment Checklist

```bash
# System preparation checklist
□ Operating system updated
□ Required ports open (80, 443, 8080)
□ SSL certificates obtained
□ Database server prepared
□ Backup strategy planned
□ Monitoring tools ready
□ DNS records configured
□ Provider accounts setup (Twilio, VAPI)
□ Security policies reviewed
□ Load balancer configured (if needed)
```

## Standalone Binary Deployment

### Single Server Setup

#### Step 1: Server Preparation
```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install required packages
sudo apt install -y curl wget unzip nginx postgresql-client

# Create dedicated user
sudo useradd -m -s /bin/bash heirloom
sudo mkdir -p /opt/heirloom/{bin,config,logs,data}
sudo chown -R heirloom:heirloom /opt/heirloom
```

#### Step 2: Install Heirloom CLI
```bash
# Download and install
sudo -u heirloom bash -c '
cd /opt/heirloom/bin
curl -L https://github.com/heirloom/sms-framework/releases/latest/download/heirloom-cli-linux-amd64 -o heirloom-cli
chmod +x heirloom-cli
'

# Create symlink
sudo ln -sf /opt/heirloom/bin/heirloom-cli /usr/local/bin/heirloom-cli
```

#### Step 3: Configuration
```bash
# Create configuration
sudo -u heirloom bash -c '
cat > /opt/heirloom/config/production.yaml << EOF
environment: production
log_level: info
log_file: /opt/heirloom/logs/heirloom.log

database:
  host: localhost
  port: 5432
  database: heirloom_sms
  username: heirloom_user
  password: "${DB_PASSWORD}"
  ssl_mode: require
  max_connections: 25
  connection_timeout: 30s

providers:
  sms:
    default: twilio
    twilio:
      account_sid: "${TWILIO_ACCOUNT_SID}"
      auth_token: "${TWILIO_AUTH_TOKEN}"
      phone_number: "${TWILIO_PHONE_NUMBER}"
      rate_limit:
        requests_per_second: 10
        burst_limit: 50

  voice:
    default: vapi
    vapi:
      api_key: "${VAPI_API_KEY}"
      phone_number: "${VAPI_PHONE_NUMBER}"
      max_duration: 1800

server:
  host: 0.0.0.0
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 120s

security:
  jwt_secret: "${JWT_SECRET}"
  rate_limiting:
    enabled: true
    requests_per_minute: 100
  
monitoring:
  metrics_enabled: true
  health_check_path: /health
  metrics_path: /metrics
EOF
'
```

#### Step 4: Environment Variables
```bash
# Create environment file
sudo -u heirloom bash -c '
cat > /opt/heirloom/config/.env << EOF
# Database
DB_PASSWORD=secure_database_password

# Twilio
TWILIO_ACCOUNT_SID=ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TWILIO_AUTH_TOKEN=your_twilio_auth_token
TWILIO_PHONE_NUMBER=+1234567890

# VAPI
VAPI_API_KEY=your_vapi_api_key
VAPI_PHONE_NUMBER=+1234567890

# Security
JWT_SECRET=your_jwt_secret_key_here

# Application
HEIRLOOM_CONFIG_PATH=/opt/heirloom/config/production.yaml
HEIRLOOM_ENV=production
EOF
'

# Secure the environment file
sudo chmod 600 /opt/heirloom/config/.env
```

#### Step 5: Systemd Service
```bash
# Create systemd service
sudo tee /etc/systemd/system/heirloom-sms.service << EOF
[Unit]
Description=Heirloom SMS Abstraction Framework
After=network.target postgresql.service
Wants=postgresql.service

[Service]
Type=simple
User=heirloom
Group=heirloom
WorkingDirectory=/opt/heirloom
EnvironmentFile=/opt/heirloom/config/.env
ExecStart=/opt/heirloom/bin/heirloom-cli server start
ExecReload=/bin/kill -HUP \$MAINPID
KillMode=mixed
KillSignal=SIGTERM
TimeoutStopSec=30
Restart=always
RestartSec=10

# Security settings
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=/opt/heirloom/logs /opt/heirloom/data
PrivateTmp=yes

# Resource limits
LimitNOFILE=65536
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
EOF

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable heirloom-sms
sudo systemctl start heirloom-sms
```

#### Step 6: Nginx Reverse Proxy
```bash
# Configure Nginx
sudo tee /etc/nginx/sites-available/heirloom-sms << EOF
server {
    listen 80;
    server_name your-domain.com;
    
    # Redirect HTTP to HTTPS
    return 301 https://\$server_name\$request_uri;
}

server {
    listen 443 ssl http2;
    server_name your-domain.com;
    
    # SSL Configuration
    ssl_certificate /path/to/your/certificate.crt;
    ssl_certificate_key /path/to/your/private.key;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512;
    ssl_prefer_server_ciphers off;
    
    # Security headers
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
    add_header Strict-Transport-Security "max-age=31536000";
    
    # Proxy configuration
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        
        # Timeouts
        proxy_connect_timeout 30s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
        
        # Buffer settings
        proxy_buffering on;
        proxy_buffer_size 4k;
        proxy_buffers 8 4k;
    }
    
    # Health check endpoint
    location /health {
        proxy_pass http://127.0.0.1:8080/health;
        access_log off;
    }
    
    # Metrics endpoint (restrict access)
    location /metrics {
        allow 127.0.0.1;
        allow 10.0.0.0/8;
        deny all;
        proxy_pass http://127.0.0.1:8080/metrics;
    }
}
EOF

# Enable site
sudo ln -sf /etc/nginx/sites-available/heirloom-sms /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

## Docker Deployment

### Single Container Deployment

#### Step 1: Create Dockerfile
```dockerfile
# /opt/heirloom/Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o heirloom-cli cmd/cli/main.go

FROM alpine:3.18
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/heirloom-cli .
COPY --from=builder /app/config/default.yaml ./config/

# Create non-root user
RUN adduser -D -s /bin/sh heirloom
USER heirloom

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD ./heirloom-cli test health --quiet || exit 1

CMD ["./heirloom-cli", "server", "start"]
```

#### Step 2: Build Image
```bash
# Build the image
docker build -t heirloom/sms-framework:latest .

# Tag for registry
docker tag heirloom/sms-framework:latest your-registry.com/heirloom/sms-framework:v1.0.0
```

#### Step 3: Docker Compose Setup
```yaml
# docker-compose.yml
version: '3.8'

services:
  heirloom-sms:
    image: heirloom/sms-framework:latest
    container_name: heirloom-sms
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      - HEIRLOOM_ENV=production
      - DB_HOST=postgres
      - DB_PASSWORD=${DB_PASSWORD}
      - TWILIO_ACCOUNT_SID=${TWILIO_ACCOUNT_SID}
      - TWILIO_AUTH_TOKEN=${TWILIO_AUTH_TOKEN}
      - TWILIO_PHONE_NUMBER=${TWILIO_PHONE_NUMBER}
      - VAPI_API_KEY=${VAPI_API_KEY}
      - JWT_SECRET=${JWT_SECRET}
    volumes:
      - ./config:/app/config:ro
      - heirloom_logs:/app/logs
      - heirloom_data:/app/data
    depends_on:
      postgres:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "/app/heirloom-cli", "test", "health", "--quiet"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s
    deploy:
      resources:
        limits:
          cpus: '2'
          memory: 1G
        reservations:
          cpus: '0.5'
          memory: 512M

  postgres:
    image: postgres:14-alpine
    container_name: heirloom-postgres
    restart: unless-stopped
    environment:
      POSTGRES_DB: heirloom_sms
      POSTGRES_USER: heirloom_user
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d:ro
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U heirloom_user -d heirloom_sms"]
      interval: 30s
      timeout: 10s
      retries: 5
      start_period: 30s

  nginx:
    image: nginx:alpine
    container_name: heirloom-nginx
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
      - ./nginx/ssl:/etc/nginx/ssl:ro
      - nginx_logs:/var/log/nginx
    depends_on:
      - heirloom-sms

  redis:
    image: redis:7-alpine
    container_name: heirloom-redis
    restart: unless-stopped
    command: redis-server --appendonly yes --requirepass ${REDIS_PASSWORD}
    volumes:
      - redis_data:/data
    ports:
      - "6379:6379"

volumes:
  postgres_data:
  redis_data:
  heirloom_logs:
  heirloom_data:
  nginx_logs:

networks:
  default:
    name: heirloom-network
```

#### Step 4: Environment Configuration
```bash
# Create .env file
cat > .env << EOF
# Database
DB_PASSWORD=secure_database_password

# Redis
REDIS_PASSWORD=secure_redis_password

# Twilio
TWILIO_ACCOUNT_SID=ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TWILIO_AUTH_TOKEN=your_twilio_auth_token
TWILIO_PHONE_NUMBER=+1234567890

# VAPI
VAPI_API_KEY=your_vapi_api_key

# Security
JWT_SECRET=your_jwt_secret_key_here
EOF

# Secure the file
chmod 600 .env
```

#### Step 5: Deploy
```bash
# Start services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f heirloom-sms

# Scale services
docker-compose up -d --scale heirloom-sms=3
```

## Kubernetes Deployment

### Namespace Setup
```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: heirloom-sms
  labels:
    name: heirloom-sms
    environment: production
```

### ConfigMap and Secrets
```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: heirloom-config
  namespace: heirloom-sms
data:
  config.yaml: |
    environment: production
    log_level: info
    
    database:
      host: postgres-service
      port: 5432
      database: heirloom_sms
      username: heirloom_user
      ssl_mode: require
      max_connections: 25
    
    server:
      host: 0.0.0.0
      port: 8080
      read_timeout: 30s
      write_timeout: 30s
    
    providers:
      sms:
        default: twilio
        twilio:
          rate_limit:
            requests_per_second: 10
            burst_limit: 50
      
      voice:
        default: vapi
        vapi:
          max_duration: 1800

---
apiVersion: v1
kind: Secret
metadata:
  name: heirloom-secrets
  namespace: heirloom-sms
type: Opaque
stringData:
  db-password: "secure_database_password"
  twilio-account-sid: "ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
  twilio-auth-token: "your_twilio_auth_token"
  twilio-phone-number: "+1234567890"
  vapi-api-key: "your_vapi_api_key"
  jwt-secret: "your_jwt_secret_key_here"
```

### Deployment
```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: heirloom-sms
  namespace: heirloom-sms
  labels:
    app: heirloom-sms
spec:
  replicas: 3
  selector:
    matchLabels:
      app: heirloom-sms
  template:
    metadata:
      labels:
        app: heirloom-sms
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
      containers:
      - name: heirloom-sms
        image: heirloom/sms-framework:v1.0.0
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: HEIRLOOM_CONFIG_PATH
          value: "/app/config/config.yaml"
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: db-password
        - name: TWILIO_ACCOUNT_SID
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: twilio-account-sid
        - name: TWILIO_AUTH_TOKEN
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: twilio-auth-token
        - name: TWILIO_PHONE_NUMBER
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: twilio-phone-number
        - name: VAPI_API_KEY
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: vapi-api-key
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: jwt-secret
        volumeMounts:
        - name: config
          mountPath: /app/config
          readOnly: true
        resources:
          requests:
            memory: "512Mi"
            cpu: "250m"
          limits:
            memory: "1Gi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop:
            - ALL
      volumes:
      - name: config
        configMap:
          name: heirloom-config
      restartPolicy: Always
      terminationGracePeriodSeconds: 30
```

### Service and Ingress
```yaml
# service.yaml
apiVersion: v1
kind: Service
metadata:
  name: heirloom-sms-service
  namespace: heirloom-sms
  labels:
    app: heirloom-sms
spec:
  type: ClusterIP
  ports:
  - port: 80
    targetPort: 8080
    protocol: TCP
    name: http
  selector:
    app: heirloom-sms

---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: heirloom-sms-ingress
  namespace: heirloom-sms
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
spec:
  tls:
  - hosts:
    - api.your-domain.com
    secretName: heirloom-sms-tls
  rules:
  - host: api.your-domain.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: heirloom-sms-service
            port:
              number: 80
```

### PostgreSQL Deployment
```yaml
# postgres.yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: heirloom-sms
spec:
  serviceName: postgres-service
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      containers:
      - name: postgres
        image: postgres:14
        env:
        - name: POSTGRES_DB
          value: heirloom_sms
        - name: POSTGRES_USER
          value: heirloom_user
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: db-password
        ports:
        - containerPort: 5432
          name: postgres
        volumeMounts:
        - name: postgres-storage
          mountPath: /var/lib/postgresql/data
        resources:
          requests:
            memory: "1Gi"
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
  volumeClaimTemplates:
  - metadata:
      name: postgres-storage
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: "fast-ssd"
      resources:
        requests:
          storage: 50Gi

---
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
  namespace: heirloom-sms
spec:
  selector:
    app: postgres
  ports:
  - port: 5432
    targetPort: 5432
  type: ClusterIP
```

### Deployment Commands
```bash
# Create namespace
kubectl apply -f namespace.yaml

# Apply configurations
kubectl apply -f configmap.yaml
kubectl apply -f postgres.yaml
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml

# Check deployment status
kubectl get pods -n heirloom-sms
kubectl get services -n heirloom-sms

# View logs
kubectl logs -f deployment/heirloom-sms -n heirloom-sms

# Scale deployment
kubectl scale deployment heirloom-sms --replicas=5 -n heirloom-sms
```

## Cloud Provider Deployments

### AWS ECS Deployment

#### Task Definition
```json
{
  "family": "heirloom-sms",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
  "executionRoleArn": "arn:aws:iam::account:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::account:role/heirloomTaskRole",
  "containerDefinitions": [
    {
      "name": "heirloom-sms",
      "image": "your-account.dkr.ecr.region.amazonaws.com/heirloom-sms:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "HEIRLOOM_ENV",
          "value": "production"
        }
      ],
      "secrets": [
        {
          "name": "DB_PASSWORD",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:heirloom/db-password"
        },
        {
          "name": "TWILIO_AUTH_TOKEN",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:heirloom/twilio-auth-token"
        }
      ],
      "healthCheck": {
        "command": ["CMD-SHELL", "/app/heirloom-cli test health --quiet || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3,
        "startPeriod": 60
      },
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/heirloom-sms",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      }
    }
  ]
}
```

#### Service Configuration
```json
{
  "serviceName": "heirloom-sms",
  "cluster": "heirloom-cluster",
  "taskDefinition": "heirloom-sms:1",
  "desiredCount": 3,
  "launchType": "FARGATE",
  "networkConfiguration": {
    "awsvpcConfiguration": {
      "subnets": ["subnet-12345", "subnet-67890"],
      "securityGroups": ["sg-heirloom"],
      "assignPublicIp": "DISABLED"
    }
  },
  "loadBalancers": [
    {
      "targetGroupArn": "arn:aws:elasticloadbalancing:region:account:targetgroup/heirloom-tg",
      "containerName": "heirloom-sms",
      "containerPort": 8080
    }
  ],
  "deploymentConfiguration": {
    "maximumPercent": 200,
    "minimumHealthyPercent": 50
  }
}
```

### Google Cloud Run Deployment

```yaml
# cloudrun.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: heirloom-sms
  annotations:
    run.googleapis.com/ingress: all
    run.googleapis.com/execution-environment: gen2
spec:
  template:
    metadata:
      annotations:
        autoscaling.knative.dev/minScale: "1"
        autoscaling.knative.dev/maxScale: "100"
        run.googleapis.com/cpu-throttling: "false"
        run.googleapis.com/memory: "1Gi"
        run.googleapis.com/cpu: "1000m"
    spec:
      containerConcurrency: 100
      timeoutSeconds: 300
      containers:
      - image: gcr.io/project-id/heirloom-sms:latest
        ports:
        - containerPort: 8080
        env:
        - name: HEIRLOOM_ENV
          value: production
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: heirloom-secrets
              key: db-password
        resources:
          limits:
            cpu: 1000m
            memory: 1Gi
        startupProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          timeoutSeconds: 10
          periodSeconds: 10
          failureThreshold: 3
```

### Azure Container Instances

```yaml
# azure-container-instance.yaml
apiVersion: 2021-03-01
location: East US
name: heirloom-sms
properties:
  containers:
  - name: heirloom-sms
    properties:
      image: your-registry.azurecr.io/heirloom-sms:latest
      resources:
        requests:
          cpu: 1
          memoryInGb: 2
      ports:
      - port: 8080
        protocol: TCP
      environmentVariables:
      - name: HEIRLOOM_ENV
        value: production
      - name: DB_PASSWORD
        secureValue: secure_password
  osType: Linux
  restartPolicy: Always
  ipAddress:
    type: Public
    ports:
    - protocol: TCP
      port: 80
    - protocol: TCP
      port: 443
  networkProfile:
    id: /subscriptions/subscription-id/resourceGroups/rg/providers/Microsoft.Network/networkProfiles/aci-networkProfile
tags:
  environment: production
  application: heirloom-sms
```

## High Availability Setup

### Multi-Region Deployment

```yaml
# Global Load Balancer Configuration
global_load_balancer:
  regions:
    - name: us-west-2
      weight: 40
      health_check: https://us-west-2.api.heirloom.com/health
    - name: us-east-1
      weight: 40
      health_check: https://us-east-1.api.heirloom.com/health
    - name: eu-west-1
      weight: 20
      health_check: https://eu-west-1.api.heirloom.com/health
  
  failover:
    enabled: true
    threshold: 2  # Number of failed health checks before failover
    recovery_delay: 300  # Seconds before attempting recovery
```

### Database High Availability

```yaml
# PostgreSQL HA Configuration
database:
  primary:
    host: primary.db.heirloom.com
    port: 5432
  
  replicas:
    - host: replica1.db.heirloom.com
      port: 5432
      lag_threshold: 1000  # Max replication lag in ms
    - host: replica2.db.heirloom.com
      port: 5432
      lag_threshold: 1000
  
  failover:
    enabled: true
    auto_failover: true
    promotion_timeout: 60
```

### Redis High Availability

```yaml
# Redis Sentinel Configuration
redis:
  sentinel:
    enabled: true
    master_name: heirloom-master
    sentinels:
      - host: sentinel1.redis.heirloom.com
        port: 26379
      - host: sentinel2.redis.heirloom.com
        port: 26379
      - host: sentinel3.redis.heirloom.com
        port: 26379
    
    quorum: 2
    down_after_milliseconds: 5000
    failover_timeout: 60000
```

## Monitoring and Observability

### Prometheus Configuration

```yaml
# prometheus.yml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "heirloom_rules.yml"

scrape_configs:
  - job_name: 'heirloom-sms'
    static_configs:
      - targets: ['heirloom-sms:8080']
    metrics_path: /metrics
    scrape_interval: 10s
    
  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres-exporter:9187']
    
  - job_name: 'redis'
    static_configs:
      - targets: ['redis-exporter:9121']

alerting:
  alertmanagers:
    - static_configs:
        - targets:
          - alertmanager:9093
```

### Grafana Dashboard

```json
{
  "dashboard": {
    "title": "Heirloom SMS Framework",
    "panels": [
      {
        "title": "SMS Messages Sent",
        "type": "stat",
        "targets": [
          {
            "expr": "rate(heirloom_sms_messages_sent_total[5m])",
            "legendFormat": "Messages/sec"
          }
        ]
      },
      {
        "title": "Provider Response Time",
        "type": "graph",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, heirloom_provider_response_time_seconds)",
            "legendFormat": "95th percentile"
          }
        ]
      },
      {
        "title": "Error Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(heirloom_errors_total[5m])",
            "legendFormat": "Errors/sec"
          }
        ]
      }
    ]
  }
}
```

### Alert Rules

```yaml
# heirloom_rules.yml
groups:
  - name: heirloom-sms
    rules:
      - alert: HighErrorRate
        expr: rate(heirloom_errors_total[5m]) > 0.1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value }} errors per second"
      
      - alert: ProviderDown
        expr: up{job="heirloom-sms"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Heirloom SMS service is down"
          description: "Service has been down for more than 1 minute"
      
      - alert: DatabaseConnectionFailure
        expr: heirloom_db_connections_failed_total > 5
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Database connection failures"
          description: "{{ $value }} database connections have failed"
```

## Security Considerations

### Network Security

```yaml
# Security Group Rules (AWS example)
security_groups:
  heirloom-sms:
    ingress:
      - from_port: 80
        to_port: 80
        protocol: tcp
        cidr_blocks: [0.0.0.0/0]
      - from_port: 443
        to_port: 443
        protocol: tcp
        cidr_blocks: [0.0.0.0/0]
    egress:
      - from_port: 443
        to_port: 443
        protocol: tcp
        cidr_blocks: [0.0.0.0/0]  # For provider APIs
      - from_port: 5432
        to_port: 5432
        protocol: tcp
        security_groups: [database-sg]
```

### Secrets Management

```bash
# Kubernetes Secrets
kubectl create secret generic heirloom-secrets \
  --from-literal=twilio-auth-token="your_token" \
  --from-literal=db-password="secure_password" \
  --namespace=heirloom-sms

# AWS Secrets Manager
aws secretsmanager create-secret \
  --name "heirloom/twilio-auth-token" \
  --description "Twilio authentication token" \
  --secret-string "your_token"

# Azure Key Vault
az keyvault secret set \
  --vault-name "heirloom-keyvault" \
  --name "twilio-auth-token" \
  --value "your_token"
```

### SSL/TLS Configuration

```yaml
# Kubernetes TLS Secret
apiVersion: v1
kind: Secret
metadata:
  name: heirloom-sms-tls
  namespace: heirloom-sms
type: kubernetes.io/tls
data:
  tls.crt: |
    LS0tLS1CRUdJTi... # Base64 encoded certificate
  tls.key: |
    LS0tLS1CRUdJTi... # Base64 encoded private key
```

## Performance Tuning

### Application Configuration

```yaml
# High-performance configuration
server:
  max_connections: 1000
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 120s
  keep_alive: true

database:
  max_connections: 100
  max_idle_connections: 25
  connection_max_lifetime: 300s
  connection_max_idle_time: 60s

providers:
  sms:
    twilio:
      rate_limit:
        requests_per_second: 100
        burst_limit: 500
      connection_pool:
        max_connections: 50
        max_idle_connections: 10
      timeout: 30s

cache:
  redis:
    max_connections: 100
    max_idle_connections: 20
    connection_timeout: 5s
    read_timeout: 3s
    write_timeout: 3s
```

### Resource Limits

```yaml
# Kubernetes resource limits
resources:
  requests:
    memory: "1Gi"
    cpu: "500m"
  limits:
    memory: "2Gi"
    cpu: "1000m"

# JVM tuning (if applicable)
env:
  - name: JAVA_OPTS
    value: "-Xms1g -Xmx2g -XX:+UseG1GC -XX:MaxGCPauseMillis=200"
```

## Backup and Recovery

### Database Backup

```bash
#!/bin/bash
# backup-database.sh

DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups/database"
DB_NAME="heirloom_sms"
DB_USER="heirloom_user"
DB_HOST="localhost"

# Create backup directory
mkdir -p $BACKUP_DIR

# Perform backup
pg_dump -h $DB_HOST -U $DB_USER -d $DB_NAME \
  --format=custom \
  --compress=9 \
  --verbose \
  --file="$BACKUP_DIR/heirloom_sms_$DATE.backup"

# Verify backup
pg_restore --list "$BACKUP_DIR/heirloom_sms_$DATE.backup" > /dev/null
if [ $? -eq 0 ]; then
  echo "Backup created successfully: heirloom_sms_$DATE.backup"
else
  echo "Backup verification failed!"
  exit 1
fi

# Upload to S3 (optional)
aws s3 cp "$BACKUP_DIR/heirloom_sms_$DATE.backup" \
  "s3://heirloom-backups/database/"

# Cleanup old backups (keep last 7 days)
find $BACKUP_DIR -name "*.backup" -mtime +7 -delete
```

### Application State Backup

```bash
#!/bin/bash
# backup-application.sh

DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups/application"
CONFIG_DIR="/opt/heirloom/config"
DATA_DIR="/opt/heirloom/data"

# Create backup directory
mkdir -p $BACKUP_DIR

# Backup configuration
tar -czf "$BACKUP_DIR/config_$DATE.tar.gz" -C $CONFIG_DIR .

# Backup application data
tar -czf "$BACKUP_DIR/data_$DATE.tar.gz" -C $DATA_DIR .

# Backup logs (last 7 days)
find /opt/heirloom/logs -name "*.log" -mtime -7 | \
  tar -czf "$BACKUP_DIR/logs_$DATE.tar.gz" -T -

echo "Application backup completed: $DATE"
```

### Disaster Recovery Plan

```yaml
# disaster-recovery.yml
recovery_plan:
  rto: 15  # Recovery Time Objective (minutes)
  rpo: 5   # Recovery Point Objective (minutes)
  
  procedures:
    1_assessment:
      - Check service health
      - Assess scope of failure
      - Notify stakeholders
      
    2_database_recovery:
      - Restore from latest backup
      - Apply transaction logs
      - Verify data integrity
      
    3_application_recovery:
      - Deploy to standby environment
      - Update DNS records
      - Verify functionality
      
    4_validation:
      - Run health checks
      - Test critical functions
      - Monitor for issues
      
  contacts:
    primary: oncall@heirloom.com
    secondary: devops@heirloom.com
    escalation: cto@heirloom.com
```

## Troubleshooting

### Common Issues

#### Service Won't Start
```bash
# Check logs
docker logs heirloom-sms
kubectl logs deployment/heirloom-sms -n heirloom-sms

# Check configuration
heirloom-cli config validate

# Test database connection
heirloom-cli test db --verbose
```

#### High Response Times
```bash
# Check resource usage
kubectl top pods -n heirloom-sms

# Analyze slow queries
heirloom-cli debug slow-queries --limit 10

# Check provider status
heirloom-cli test health --all --verbose
```

#### Memory Leaks
```bash
# Monitor memory usage
kubectl get pods -n heirloom-sms -o custom-columns=NAME:.metadata.name,MEMORY:.status.containerStatuses[0].resources.requests.memory

# Analyze heap dump (if applicable)
heirloom-cli debug memory-profile --output heap.dump
```

### Debug Commands

```bash
# General system information
heirloom-cli debug info
heirloom-cli debug system

# Configuration debugging
heirloom-cli debug config
heirloom-cli config validate --verbose

# Provider debugging
heirloom-cli debug providers
heirloom-cli test connectivity --all

# Database debugging
heirloom-cli debug database
heirloom-cli debug slow-queries

# Performance profiling
heirloom-cli debug profile --cpu --duration 30s
heirloom-cli debug profile --memory --output memory.prof
```

### Log Analysis

```bash
# View recent logs
kubectl logs -f deployment/heirloom-sms -n heirloom-sms

# Filter error logs
kubectl logs deployment/heirloom-sms -n heirloom-sms | grep ERROR

# Export logs for analysis
kubectl logs deployment/heirloom-sms -n heirloom-sms > heirloom.log

# Analyze patterns
grep "provider_error" heirloom.log | sort | uniq -c | sort -nr
```

This comprehensive deployment guide covers all aspects of deploying the Heirloom SMS Abstraction Framework from development to enterprise production environments. Choose the deployment method that best fits your infrastructure and requirements.