# 🚀 Microservice Template - Spring Boot & Go

<div align="center">

![Java](https://img.shields.io/badge/Java-17-orange?style=for-the-badge&logo=java)
![Go](https://img.shields.io/badge/Go-1.21-blue?style=for-the-badge&logo=go)
![Spring Boot](https://img.shields.io/badge/Spring%20Boot-3.2-green?style=for-the-badge&logo=spring)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-blue?style=for-the-badge&logo=postgresql)
![Kafka](https://img.shields.io/badge/Apache%20Kafka-7.5-black?style=for-the-badge&logo=apache-kafka)
![Kubernetes](https://img.shields.io/badge/Kubernetes-1.28-blue?style=for-the-badge&logo=kubernetes)

**A production-ready microservice template combining Spring Boot (Java) and Go with gRPC, Kafka, and Kubernetes support**

[Features](#-features) • [Quick Start](#-quick-start) • [Documentation](#-documentation) • [Contributing](#-contributing) • [License](#-license)

</div>

---

## 📋 Table of Contents

- [Overview](#-overview)
- [Features](#-features)
- [Architecture](#-architecture)
- [Tech Stack](#-tech-stack)
- [Quick Start](#-quick-start)
- [Project Structure](#-project-structure)
- [API Documentation](#-api-documentation)
- [Deployment](#-deployment)
- [Contributing](#-contributing)
- [License](#-license)

## 🎯 Overview

This is a **production-ready microservice template** that demonstrates best practices for building distributed systems using **Spring Boot** and **Go**. It includes everything you need to build scalable, maintainable microservices with modern communication patterns.

### Why This Template?

- ✅ **Production-Ready** - Includes error handling, logging, monitoring, and health checks
- ✅ **Multiple Communication Patterns** - REST, gRPC, and Kafka event streaming
- ✅ **Cloud-Native** - Kubernetes manifests and Docker Compose included
- ✅ **Best Practices** - Follows microservice architecture principles
- ✅ **Well-Documented** - Comprehensive guides and examples
- ✅ **Extensible** - Easy to customize for your needs

## ✨ Features

### Core Features

- 🔄 **Inter-Service Communication**
  - REST APIs (HTTP/JSON)
  - gRPC (High-performance RPC)
  - Kafka (Event-driven messaging)

- 🗄️ **Database Integration**
  - PostgreSQL with Neon DB (serverless)
  - Separate databases per service
  - JPA/Hibernate for Spring Boot
  - Native SQL for Go

- 📡 **API Features**
  - RESTful APIs with validation
  - Swagger/OpenAPI documentation
  - Global exception handling
  - Standardized response formats

- 📊 **Monitoring & Observability**
  - Spring Boot Actuator
  - Health checks
  - Structured logging (Zap for Go)
  - Metrics endpoints

- 🐳 **Deployment**
  - Docker & Docker Compose
  - Kubernetes manifests
  - Health probes
  - Resource management

### Advanced Features

- 🚀 **gRPC** - High-performance inter-service communication
- 📨 **Kafka** - Event-driven architecture with producers/consumers
- ☸️ **Kubernetes** - Production-ready deployment manifests
- 🔒 **Security Ready** - Structure for adding authentication/authorization
- 📝 **API Documentation** - Auto-generated Swagger UI

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Client Applications                   │
└────────────┬───────────────────────────────┬───────────────┘
             │                               │
             │ REST / gRPC                   │
    ┌────────▼────────┐            ┌─────────▼─────────┐
    │  Spring Boot   │            │   Go Service      │
    │  Service       │◄───REST───►│                   │
    │  Port: 8080    │            │  Port: 8081       │
    │  gRPC: 9090    │            │  gRPC: 9091       │
    └────────┬───────┘            └─────────┬─────────┘
             │                              │
             │                              │
    ┌────────▼──────────┐         ┌────────▼──────────┐
    │   Kafka Broker    │         │   Kafka Broker    │
    │   (Events)        │         │   (Events)        │
    └────────┬──────────┘         └────────┬──────────┘
             │                              │
    ┌────────▼──────────┐         ┌────────▼──────────┐
    │   Neon DB         │         │   Neon DB          │
    │   (userdb)        │         │   (productdb)      │
    └───────────────────┘         └───────────────────┘
```

### Communication Patterns

1. **REST (Synchronous)** - Standard HTTP/JSON APIs
2. **gRPC (Synchronous)** - High-performance binary protocol
3. **Kafka (Asynchronous)** - Event-driven messaging

## 🛠️ Tech Stack

### Backend Services

- **Spring Boot 3.2** - Java microservice framework
- **Go 1.21** - Go microservice
- **PostgreSQL** - Relational database (via Neon DB)

### Communication

- **gRPC** - High-performance RPC framework
- **Apache Kafka** - Distributed event streaming platform
- **REST** - HTTP/JSON APIs

### Infrastructure

- **Docker** - Containerization
- **Kubernetes** - Container orchestration
- **Neon DB** - Serverless PostgreSQL

### Tools & Libraries

- **Spring Data JPA** - Database abstraction
- **Swagger/OpenAPI** - API documentation
- **Zap** - Structured logging (Go)
- **Gorilla Mux** - HTTP router (Go)
- **Lombok** - Java boilerplate reduction

## 🚀 Quick Start

### Prerequisites

- Java 17+
- Go 1.21+
- Maven 3.6+
- Docker & Docker Compose
- Neon DB account ([Sign up free](https://neon.tech))

### 1. Clone the Repository

```bash
git clone https://github.com/fluvosoft/microservice-springboot-go.git
cd microservice-springboot-go
```

### 2. Set Up Neon DB

1. Create account at [neon.tech](https://neon.tech)
2. Create two databases: `userdb` and `productdb`
3. Copy connection strings

### 3. Configure Environment

Create `.env` file:

```env
# User Database (Spring Boot)
NEON_USER_DB_URL=postgresql://user:pass@host.neon.tech/userdb?sslmode=require
NEON_USER_DB_USERNAME=your_username
NEON_USER_DB_PASSWORD=your_password

# Product Database (Go)
NEON_PRODUCT_DB_URL=postgresql://user:pass@host.neon.tech/productdb?sslmode=require
```

### 4. Start Services

```bash
# Start all services with Docker Compose
docker-compose up --build
```

Services will be available at:
- **Spring Boot**: http://localhost:8080
- **Go Service**: http://localhost:8081
- **Kafka**: localhost:9092
- **Swagger UI**: http://localhost:8080/swagger-ui.html

### 5. Test the Services

```bash
# Test Spring Boot service
curl http://localhost:8080/api/users

# Test Go service
curl http://localhost:8081/api/products

# Create a user (triggers Kafka event)
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'
```

## 📁 Project Structure

```
microservice-springboot-go/
├── springboot-service/          # Spring Boot microservice
│   ├── src/
│   │   ├── main/
│   │   │   ├── java/com/microservice/
│   │   │   │   ├── config/          # Configuration
│   │   │   │   ├── controller/      # REST controllers
│   │   │   │   ├── dto/             # Data transfer objects
│   │   │   │   ├── entity/          # JPA entities
│   │   │   │   ├── exception/       # Exception handling
│   │   │   │   ├── grpc/            # gRPC services
│   │   │   │   ├── kafka/           # Kafka producers/consumers
│   │   │   │   ├── repository/      # JPA repositories
│   │   │   │   └── service/         # Business logic
│   │   │   └── proto/               # Protocol buffers
│   │   └── resources/
│   │       └── application.properties
│   └── pom.xml
│
├── go-service/                   # Go microservice
│   ├── config/                    # Configuration
│   ├── handlers/                  # HTTP handlers
│   ├── kafka/                     # Kafka integration
│   ├── models/                     # Data models
│   ├── proto/                     # Protocol buffers
│   ├── store/                      # Data store
│   ├── utils/                      # Utilities
│   ├── main.go
│   └── go.mod
│
├── k8s/                          # Kubernetes manifests
│   ├── namespace.yaml
│   ├── configmap.yaml
│   ├── secret.yaml
│   ├── springboot-deployment.yaml
│   ├── go-deployment.yaml
│   └── kafka-deployment.yaml
│
├── docker-compose.yml
├── .env.example
└── README.md
```

## 📚 API Documentation

### Spring Boot Service (Port 8080)

**Swagger UI**: http://localhost:8080/swagger-ui.html

**Endpoints:**
- `GET /api/users` - Get all users
- `GET /api/users/{id}` - Get user by ID
- `POST /api/users` - Create user
- `PUT /api/users/{id}` - Update user
- `DELETE /api/users/{id}` - Delete user
- `GET /api/users/{userId}/with-products` - Get user with products (inter-service call)

**gRPC (Port 9090):**
- `GetUser(GetUserRequest)` - Get user via gRPC
- `CreateUser(CreateUserRequest)` - Create user via gRPC
- `GetAllUsers(GetAllUsersRequest)` - Get all users via gRPC

### Go Service (Port 8081)

**Endpoints:**
- `GET /api/products` - Get all products
- `GET /api/products/{id}` - Get product by ID
- `POST /api/products` - Create product
- `PUT /api/products/{id}` - Update product
- `DELETE /api/products/{id}` - Delete product
- `GET /health` - Health check

## 🚢 Deployment

### Docker Compose

```bash
docker-compose up -d
```

### Kubernetes

```bash
# Update secrets
kubectl apply -f k8s/secret.yaml

# Deploy all services
kubectl apply -f k8s/

# Check status
kubectl get pods -n microservice-ns
```

See [k8s/README.md](k8s/README.md) for detailed Kubernetes deployment guide.

## 📖 Documentation

- **[TEMPLATE_README.md](TEMPLATE_README.md)** - Complete template guide
- **[ADVANCED_FEATURES.md](ADVANCED_FEATURES.md)** - gRPC, Kafka, Kubernetes guide
- **[QUICK_START.md](QUICK_START.md)** - Quick setup guide
- **[NEON_DB_SETUP.md](NEON_DB_SETUP.md)** - Database setup guide
- **[k8s/README.md](k8s/README.md)** - Kubernetes deployment guide

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

### Development Guidelines

- Follow existing code style
- Add tests for new features
- Update documentation
- Ensure all tests pass

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Spring Boot](https://spring.io/projects/spring-boot)
- [Go](https://go.dev/)
- [Apache Kafka](https://kafka.apache.org/)
- [Neon DB](https://neon.tech)
- [gRPC](https://grpc.io/)

## 📊 Project Status

![GitHub stars](https://img.shields.io/github/stars/fluvosoft/microservice-springboot-go?style=social)
![GitHub forks](https://img.shields.io/github/forks/fluvosoft/microservice-springboot-go?style=social)
![GitHub issues](https://img.shields.io/github/issues/fluvosoft/microservice-springboot-go)
![GitHub pull requests](https://img.shields.io/github/issues-pr/fluvosoft/microservice-springboot-go)

## 💬 Support

- 💬 Discussions: [GitHub Discussions](https://github.com/fluvosoft/microservice-springboot-go/discussions)
- 🐛 Issues: [GitHub Issues](https://github.com/fluvosoft/microservice-springboot-go/issues)

## ⭐ Star History

If you find this template useful, please consider giving it a star ⭐!

---

<div align="center">

**Made with ❤️ for the open-source community**

[⬆ Back to Top](#-microservice-template---spring-boot--go)

</div>
