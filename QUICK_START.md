# Quick Start Guide - Advanced Features

This guide helps you quickly get started with gRPC, Kafka, and Kubernetes features.

## 🚀 Quick Setup

### 1. Start All Services with Docker Compose

```bash
docker-compose up --build
```

This starts:
- ✅ Spring Boot Service (REST: 8080, gRPC: 9090)
- ✅ Go Service (REST: 8081, gRPC: 9091)
- ✅ Kafka (9092)
- ✅ Zookeeper (2181)

### 2. Generate gRPC Code (Go Service)

```bash
cd go-service

# Install protoc dependencies
make install-deps

# Generate gRPC code
make proto
```

### 3. Test REST APIs

```bash
# Spring Boot
curl http://localhost:8080/api/users

# Go Service
curl http://localhost:8081/api/products
```

### 4. Test gRPC (using grpcurl)

```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Test Spring Boot gRPC
grpcurl -plaintext localhost:9090 list
grpcurl -plaintext -d '{"id": 1}' localhost:9090 com.microservice.grpc.UserService/GetUser
```

### 5. Test Kafka Events

```bash
# Create a user (triggers Kafka event)
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","email":"test@example.com"}'

# Watch Kafka events
docker exec -it kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic user-events \
  --from-beginning
```

### 6. Deploy to Kubernetes

```bash
# Update secrets first
kubectl apply -f k8s/secret.yaml

# Deploy everything
kubectl apply -f k8s/

# Check status
kubectl get pods -n microservice-ns
```

## 📚 Documentation

- **ADVANCED_FEATURES.md** - Detailed guide for gRPC, Kafka, Kubernetes
- **TEMPLATE_README.md** - Complete template documentation
- **k8s/README.md** - Kubernetes deployment guide

## 🎯 What's Included

✅ **gRPC** - High-performance RPC communication  
✅ **Kafka** - Event-driven messaging  
✅ **Kubernetes** - Production deployment  
✅ **Docker Compose** - Local development  
✅ **Neon DB** - Serverless PostgreSQL  
✅ **REST APIs** - Standard HTTP APIs  
✅ **Swagger** - API documentation  

## 🔧 Next Steps

1. Customize proto files for your domain
2. Add more Kafka topics/events
3. Configure Kubernetes autoscaling
4. Add monitoring (Prometheus, Grafana)
5. Set up CI/CD pipeline

Happy coding! 🎉
