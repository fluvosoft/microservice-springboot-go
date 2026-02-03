# Microservice Template - Spring Boot + Go

A production-ready, plug-and-play microservice template combining **Spring Boot** (Java) and **Go** services with complete inter-service communication, database integration, and best practices.

## 🚀 Features

### Spring Boot Service
- ✅ **RESTful API** with comprehensive CRUD operations
- ✅ **JPA/Hibernate** for database operations
- ✅ **PostgreSQL** integration (Neon DB ready)
- ✅ **Swagger/OpenAPI** documentation
- ✅ **Global Exception Handling** with proper error responses
- ✅ **Validation** using Bean Validation
- ✅ **Actuator** for health checks and metrics
- ✅ **Lombok** for cleaner code
- ✅ **WebClient** for inter-service communication
- ✅ **Structured logging** and monitoring

### Go Service
- ✅ **RESTful API** with Gorilla Mux
- ✅ **PostgreSQL** integration (Neon DB ready)
- ✅ **Structured logging** with Zap
- ✅ **Configuration management** with environment variables
- ✅ **CORS** support
- ✅ **Graceful shutdown**
- ✅ **Error handling** utilities
- ✅ **Thread-safe** in-memory store with DB persistence

### Infrastructure
- ✅ **Docker Compose** for easy deployment
- ✅ **Neon DB** integration (serverless PostgreSQL)
- ✅ **Separate databases** per service
- ✅ **Inter-service communication** via REST
- ✅ **Health checks** and monitoring

## 📋 Prerequisites

- **Java 17+**
- **Maven 3.6+**
- **Go 1.21+**
- **Docker & Docker Compose** (optional)
- **Neon DB account** (free tier available)

## 🏗️ Project Structure

```
.
├── springboot-service/          # Spring Boot microservice
│   ├── src/
│   │   └── main/
│   │       ├── java/com/microservice/
│   │       │   ├── config/          # Configuration classes
│   │       │   ├── controller/      # REST controllers
│   │       │   ├── dto/             # Data Transfer Objects
│   │       │   ├── entity/          # JPA entities
│   │       │   ├── exception/       # Exception handling
│   │       │   ├── repository/       # JPA repositories
│   │       │   ├── service/         # Business logic
│   │       │   └── SpringBootServiceApplication.java
│   │       └── resources/
│   │           └── application.properties
│   ├── pom.xml
│   └── Dockerfile
│
├── go-service/                   # Go microservice
│   ├── config/                   # Configuration
│   ├── handlers/                 # HTTP handlers
│   ├── models/                   # Data models
│   ├── store/                    # Data store
│   ├── utils/                    # Utilities
│   ├── main.go
│   ├── database.go
│   ├── go.mod
│   └── Dockerfile
│
├── docker-compose.yml
├── .env.example
└── README.md
```

## 🚀 Quick Start

### 1. Clone and Setup

```bash
git clone <your-repo>
cd Microservice-springboot-go
```

### 2. Configure Neon DB

1. Create account at [neon.tech](https://neon.tech)
2. Create two databases:
   - `userdb` for Spring Boot service
   - `productdb` for Go service
3. Copy connection strings from Neon dashboard

### 3. Configure Environment Variables

Create `.env` file from `.env.example`:

```env
# User Database (Spring Boot)
NEON_USER_DB_URL=postgresql://user:pass@host.neon.tech/userdb?sslmode=require
NEON_USER_DB_USERNAME=your_username
NEON_USER_DB_PASSWORD=your_password

# Product Database (Go)
NEON_PRODUCT_DB_URL=postgresql://user:pass@host.neon.tech/productdb?sslmode=require
```

### 4. Run Services

#### Option A: Docker Compose (Recommended)

```bash
docker-compose up --build
```

#### Option B: Run Locally

**Spring Boot:**
```bash
cd springboot-service
mvn clean install
mvn spring-boot:run
```

**Go Service:**
```bash
cd go-service
go mod download
go run .
```

## 📡 API Endpoints

### Spring Boot Service (Port 8080)

#### User Management
- `GET /api/users` - Get all users
- `GET /api/users/{id}` - Get user by ID
- `POST /api/users` - Create user
- `PUT /api/users/{id}` - Update user
- `DELETE /api/users/{id}` - Delete user
- `GET /api/users/email/{email}` - Get user by email

#### Inter-Service Communication
- `GET /api/users/{userId}/with-products` - Get user with products (calls Go service)
- `GET /api/products` - Proxy to Go service
- `GET /api/products/{id}` - Proxy to Go service
- `POST /api/products` - Proxy to Go service

#### Documentation & Health
- `GET /swagger-ui.html` - Swagger UI
- `GET /api-docs` - OpenAPI JSON
- `GET /api/users/health` - Health check
- `GET /api/health/combined` - Combined health check

### Go Service (Port 8081)

#### Product Management
- `GET /api/products` - Get all products
- `GET /api/products/{id}` - Get product by ID
- `POST /api/products` - Create product
- `PUT /api/products/{id}` - Update product
- `DELETE /api/products/{id}` - Delete product
- `GET /health` - Health check

## 🧪 Testing

### Test Spring Boot Service

```bash
# Get all users
curl http://localhost:8080/api/users

# Create a user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'

# Get user with products (inter-service call)
curl http://localhost:8080/api/users/1/with-products
```

### Test Go Service

```bash
# Get all products
curl http://localhost:8081/api/products

# Create a product
curl -X POST http://localhost:8081/api/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Laptop","price":999.99}'
```

## 📚 Key Libraries Included

### Spring Boot
- `spring-boot-starter-web` - Web framework
- `spring-boot-starter-data-jpa` - JPA/Hibernate
- `spring-boot-starter-validation` - Bean validation
- `spring-boot-starter-actuator` - Monitoring
- `spring-boot-starter-webflux` - Reactive HTTP client
- `springdoc-openapi` - API documentation
- `lombok` - Code generation
- `postgresql` - Database driver

### Go
- `github.com/gorilla/mux` - HTTP router
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/joho/godotenv` - Environment variables
- `github.com/rs/cors` - CORS middleware
- `go.uber.org/zap` - Structured logging

## 🔧 Customization Guide

### Adding New Entities (Spring Boot)

1. Create entity in `entity/` package extending `BaseEntity`
2. Create repository in `repository/` package
3. Create service in `service/` package
4. Create controller in `controller/` package

Example:
```java
@Entity
@Table(name = "orders")
public class Order extends BaseEntity {
    // Your fields
}
```

### Adding New Endpoints (Go)

1. Add model in `models/` package
2. Add handler in `handlers/` package
3. Register route in `main.go`

Example:
```go
func NewHandler(w http.ResponseWriter, r *http.Request) {
    utils.SuccessResponse(w, data, "Success", http.StatusOK)
}
```

## 🐳 Docker

### Build Images

```bash
# Spring Boot
docker build -t springboot-service ./springboot-service

# Go Service
docker build -t go-service ./go-service
```

### Run with Docker Compose

```bash
docker-compose up -d
docker-compose logs -f
```

## 📊 Monitoring

### Spring Boot Actuator
- Health: `http://localhost:8080/actuator/health`
- Metrics: `http://localhost:8080/actuator/metrics`
- Info: `http://localhost:8080/actuator/info`

### API Documentation
- Swagger UI: `http://localhost:8080/swagger-ui.html`
- OpenAPI JSON: `http://localhost:8080/api-docs`

## 🔒 Security Notes

- ⚠️ Never commit `.env` file
- ✅ Use environment variables for secrets
- ✅ Enable HTTPS in production
- ✅ Add authentication/authorization as needed
- ✅ Validate all inputs

## 🚀 Production Checklist

- [ ] Update database connection strings
- [ ] Configure proper logging levels
- [ ] Set up monitoring and alerts
- [ ] Add authentication/authorization
- [ ] Enable HTTPS
- [ ] Configure CORS properly
- [ ] Set up CI/CD pipeline
- [ ] Add unit and integration tests
- [ ] Configure backup strategy
- [ ] Set up error tracking (Sentry, etc.)

## 📝 License

This template is provided as-is for educational and development purposes.

## 🤝 Contributing

Feel free to customize this template for your needs. This is a starting point that includes:
- Best practices
- Common patterns
- Production-ready structure
- Complete documentation

## 📞 Support

For issues or questions:
1. Check the documentation
2. Review the code comments
3. Check Neon DB connection strings
4. Verify environment variables

---

**Happy Coding! 🎉**
