# Advanced Features Guide

This document describes the advanced features added to the microservice template: **gRPC**, **Kafka**, and **Kubernetes**.

## 🚀 gRPC Communication

### Overview
gRPC provides high-performance, language-agnostic RPC communication between services.

### Spring Boot gRPC Server

**Port:** 9090

**Proto File:** `springboot-service/src/main/proto/user_service.proto`

**Service Implementation:** `UserGrpcServiceImpl.java`

**Available Methods:**
- `GetUser(GetUserRequest)` - Get user by ID
- `CreateUser(CreateUserRequest)` - Create new user
- `GetAllUsers(GetAllUsersRequest)` - Get all users

### Go gRPC Server

**Port:** 9091

**Proto File:** `go-service/proto/product_service.proto`

**Available Methods:**
- `GetProduct(GetProductRequest)` - Get product by ID
- `CreateProduct(CreateProductRequest)` - Create new product
- `GetAllProducts(GetAllProductsRequest)` - Get all products

### Testing gRPC

#### Using grpcurl (CLI tool)

```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List services
grpcurl -plaintext localhost:9090 list

# Call GetUser
grpcurl -plaintext -d '{"id": 1}' localhost:9090 com.microservice.grpc.UserService/GetUser
```

#### Using BloomRPC (GUI tool)

1. Download BloomRPC
2. Import proto files
3. Connect to `localhost:9090` (Spring Boot) or `localhost:9091` (Go)
4. Test methods interactively

## 📨 Kafka Event Streaming

### Overview
Kafka enables asynchronous, event-driven communication between services.

### Topics

- **user-events** - User lifecycle events (created, updated, deleted)
- **product-events** - Product lifecycle events (created, updated, deleted)

### Spring Boot Kafka Integration

**Producer:** `KafkaProducerService.java`
- Publishes user events to `user-events` topic

**Consumer:** `KafkaConsumerService.java`
- Consumes product events from `product-events` topic

**Configuration:** `application.properties`
```properties
spring.kafka.bootstrap-servers=localhost:9092
spring.kafka.producer.value-serializer=org.springframework.kafka.support.serializer.JsonSerializer
spring.kafka.consumer.value-deserializer=org.springframework.kafka.support.serializer.JsonDeserializer
```

### Go Kafka Integration

**Producer:** `kafka/producer.go`
- Publishes product events to `product-events` topic

**Consumer:** `kafka/consumer.go`
- Consumes user events from `user-events` topic

### Event Types

**User Events:**
- `USER_CREATED` - When a new user is created
- `USER_UPDATED` - When a user is updated
- `USER_DELETED` - When a user is deleted

**Product Events:**
- `PRODUCT_CREATED` - When a new product is created
- `PRODUCT_UPDATED` - When a product is updated
- `PRODUCT_DELETED` - When a product is deleted

### Testing Kafka

#### Using Kafka CLI

```bash
# List topics
docker exec -it kafka kafka-topics --list --bootstrap-server localhost:9092

# Consume messages
docker exec -it kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic user-events \
  --from-beginning

# Produce test message
docker exec -it kafka kafka-console-producer \
  --bootstrap-server localhost:9092 \
  --topic user-events
```

#### Monitor Events

```bash
# Watch user events
docker exec -it kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic user-events \
  --from-beginning \
  --property print.key=true \
  --property print.value=true
```

## ☸️ Kubernetes Deployment

### Overview
Kubernetes manifests for production-ready deployment with:
- Deployments with replicas
- Services (LoadBalancer)
- ConfigMaps for configuration
- Secrets for sensitive data
- Health checks (liveness/readiness probes)
- Resource limits

### Directory Structure

```
k8s/
├── namespace.yaml           # Namespace definition
├── configmap.yaml          # Configuration
├── secret.yaml             # Database credentials
├── springboot-deployment.yaml
├── go-deployment.yaml
├── kafka-deployment.yaml
└── README.md
```

### Quick Start

```bash
# 1. Create namespace
kubectl apply -f k8s/namespace.yaml

# 2. Update secrets with your credentials
kubectl apply -f k8s/secret.yaml

# 3. Apply config
kubectl apply -f k8s/configmap.yaml

# 4. Deploy Kafka
kubectl apply -f k8s/kafka-deployment.yaml

# 5. Deploy services
kubectl apply -f k8s/go-deployment.yaml
kubectl apply -f k8s/springboot-deployment.yaml
```

### Features

- **Auto-scaling ready** - Easy to add HPA
- **Health checks** - Liveness and readiness probes
- **Resource management** - CPU and memory limits
- **Service discovery** - Internal DNS resolution
- **Load balancing** - Multiple replicas

### Scaling

```bash
# Scale Spring Boot service
kubectl scale deployment springboot-service --replicas=3 -n microservice-ns

# Scale Go service
kubectl scale deployment go-service --replicas=3 -n microservice-ns
```

## 🔄 Communication Patterns

### 1. REST (Synchronous)
- **Use case:** Request/response, real-time queries
- **Example:** `GET /api/users/1`

### 2. gRPC (Synchronous, High Performance)
- **Use case:** Inter-service calls, high throughput
- **Example:** `GetUser(GetUserRequest)`

### 3. Kafka (Asynchronous, Event-Driven)
- **Use case:** Event notifications, decoupled communication
- **Example:** User created → Product service notified

## 📊 Architecture Diagram

```
┌─────────────────┐         ┌─────────────────┐
│  Spring Boot    │────────▶│   Go Service    │
│   Service       │  REST   │                 │
│                 │         │                 │
│  Port: 8080     │         │  Port: 8081     │
│  gRPC: 9090     │         │  gRPC: 9091     │
└────────┬────────┘         └────────┬────────┘
         │                            │
         │                            │
         ▼                            ▼
    ┌─────────────────────────────────────┐
    │           Kafka Cluster              │
    │  Topics: user-events, product-events │
    └─────────────────────────────────────┘
         │                            │
         │                            │
         ▼                            ▼
    ┌────────────┐              ┌────────────┐
    │  Neon DB   │              │  Neon DB   │
    │  (userdb)  │              │ (productdb)│
    └────────────┘              └────────────┘
```

## 🧪 Testing All Features

### 1. Test REST API
```bash
curl http://localhost:8080/api/users
```

### 2. Test gRPC
```bash
grpcurl -plaintext -d '{"id": 1}' \
  localhost:9090 \
  com.microservice.grpc.UserService/GetUser
```

### 3. Test Kafka Events
```bash
# Create a user (triggers Kafka event)
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","email":"test@example.com"}'

# Watch Kafka topic
docker exec -it kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic user-events \
  --from-beginning
```

## 🚀 Production Considerations

### gRPC
- Use TLS for secure communication
- Implement retry logic and circuit breakers
- Monitor latency and error rates

### Kafka
- Configure replication factor > 1 for production
- Set up retention policies
- Monitor consumer lag
- Use schema registry for message validation

### Kubernetes
- Use Ingress for external access
- Implement Horizontal Pod Autoscaler (HPA)
- Set up monitoring (Prometheus, Grafana)
- Configure network policies
- Use persistent volumes for Kafka

## 📚 Additional Resources

- [gRPC Documentation](https://grpc.io/docs/)
- [Apache Kafka Documentation](https://kafka.apache.org/documentation/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)
