# Backend Challenge - Go REST API

A comprehensive RESTful API built in Go using hexagonal architecture, featuring user management with JWT authentication, MongoDB integration, and comprehensive testing.

## 🚀 Features

- **RESTful API** with CRUD operations for user management
- **JWT Authentication** using HMAC (HS256) with middleware protection
- **MongoDB Integration** with the official Go driver
- **Hexagonal Architecture** (Ports & Adapters) for clean separation of concerns
- **Docker Support** with docker-compose for easy deployment
- **Comprehensive Testing** with mocks and unit tests
- **Graceful Shutdown** with context timeout
- **Background Tasks** (user count monitoring every 10 seconds)
- **Middleware** for logging (method, path, execution time) and CORS
- **Input Validation** for required fields and email format
- **Password Hashing** using bcrypt
- **Pagination Support** for user listing

## 🏗️ Architecture

This project follows **Hexagonal Architecture** (Ports & Adapters) principles:

```
├── cmd/api/                 # Application entry point
├── internal/
│   ├── domain/              # Domain entities and interfaces (ports)
│   ├── application/         # Business logic / use cases
│   ├── infrastructure/      # External concerns (database, auth)
│   └── adapters/           # Interface adapters
│       ├── http/           # HTTP handlers and routing
│       └── repository/     # Data persistence
├── pkg/                    # Shared packages
│   ├── config/             # Configuration management
│   └── middleware/         # HTTP middleware
└── tests/                  # Unit and integration tests
```

## 🛠️ Technology Stack

- **Language:** Go 1.21
- **Web Framework:** Gin
- **Database:** MongoDB
- **Authentication:** JWT with bcrypt
- **Testing:** Go testing with testify
- **Containerization:** Docker & Docker Compose
- **Configuration:** Environment variables with godotenv

## 📋 Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- MongoDB (if running locally without Docker)

## 🚀 Quick Start

### Using Docker Compose (Recommended)

1. **Clone and navigate to the project:**
   ```bash
   cd backend
   ```

2. **Start the services:**
   ```bash
   docker-compose up -d
   ```

3. **The API will be available at:**
   - API: http://localhost:8080
   - Health Check: http://localhost:8080/health

### Manual Setup

1. **Install dependencies:**
   ```bash
   go mod tidy
   ```

2. **Start MongoDB:**
   ```bash
   # Using Docker
   docker run -d -p 27017:27017 --name mongodb \
     -e MONGO_INITDB_ROOT_USERNAME=admin \
     -e MONGO_INITDB_ROOT_PASSWORD=password123 \
     mongo:7.0
   ```

3. **Set environment variables (optional - defaults provided):**
   ```bash
   export MONGODB_URI="mongodb://admin:password123@localhost:27017/userdb?authSource=admin"
   export JWT_SECRET="your-super-secret-jwt-key-change-in-production"
   export PORT="8080"
   ```

4. **Run the application:**
   ```bash
   go run cmd/api/main.go
   ```

## 🔧 Configuration

The application can be configured using environment variables or a `.env` file:

| Variable | Description | Default |
|----------|-------------|---------|
| `MONGODB_URI` | MongoDB connection string | `mongodb://admin:password123@localhost:27017/userdb?authSource=admin` |
| `JWT_SECRET` | Secret key for JWT signing | `your-super-secret-jwt-key-change-in-production` |
| `PORT` | Server port | `8080` |
| `DB_NAME` | Database name | `userdb` |
| `GIN_MODE` | Gin mode (debug/release) | `debug` |

## 📚 API Documentation

### Authentication

All protected endpoints require a JWT token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

### Endpoints

#### Public Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login user |

#### Protected Endpoints (Require JWT)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/users` | Create user |
| GET | `/api/v1/users` | List all users (with pagination) |
| GET | `/api/v1/users/:id` | Get user by ID |
| PUT | `/api/v1/users/:id` | Update user |
| DELETE | `/api/v1/users/:id` | Delete user |

### Request/Response Examples

#### Register User
```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com", 
  "password": "password123"
}
```

**Response:**
```json
{
  "user": {
    "id": "507f1f77bcf86cd799439011",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

#### Login
```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "507f1f77bcf86cd799439011",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

#### Get All Users (with pagination)
```bash
GET /api/v1/users?page=1&limit=10
Authorization: Bearer <token>
```

**Response:**
```json
{
  "users": [
    {
      "id": "507f1f77bcf86cd799439011",
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1
  }
}
```

#### Update User
```bash
PUT /api/v1/users/507f1f77bcf86cd799439011
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "John Smith",
  "email": "johnsmith@example.com"
}
```

## 🧪 Testing

### Run Unit Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test file
go test ./tests/user_service_test.go
```

### Run Integration Tests
```bash
# Start test database
docker-compose -f docker-compose.test.yml up -d

# Run integration tests
go test -tags=integration ./tests/...
```

## 🔨 Development

### Building the Application
```bash
# Build binary
go build -o bin/api ./cmd/api

# Run binary
./bin/api
```

### Using Make Commands
```bash
# Build application
make build

# Run tests
make test

# Run with hot reload
make dev

# Clean build artifacts
make clean
```

## 🐳 Docker Commands

### Development
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f api

# Stop services
docker-compose down

# Rebuild and start
docker-compose up -d --build
```

### Production
```bash
# Build production image
docker build -t backend-challenge:latest .

# Run production container
docker run -p 8080:8080 --env-file .env backend-challenge:latest
```

## 📝 Project Structure

```
backend-challenge/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── domain/
│   │   ├── user.go              # User entity and DTOs
│   │   └── interfaces.go        # Repository and service interfaces
│   ├── application/
│   │   └── user_service.go      # Business logic
│   ├── infrastructure/
│   │   ├── auth/
│   │   │   └── jwt_service.go   # JWT implementation
│   │   └── database/
│   │       └── mongodb.go       # MongoDB connection
│   └── adapters/
│       ├── http/
│       │   ├── user_handler.go  # HTTP handlers
│       │   └── router.go        # Route setup
│       └── repository/
│           └── mongo_user_repository.go # MongoDB repository
├── pkg/
│   ├── config/
│   │   └── config.go            # Configuration management
│   └── middleware/
│       └── middleware.go        # HTTP middleware
├── tests/
│   └── user_service_test.go     # Unit tests
├── docker-compose.yml           # Docker services
├── Dockerfile                   # Container definition
├── .env                         # Environment variables
├── go.mod                       # Go modules
├── go.sum                       # Go modules checksum
└── README.md                    # This file
```

## 🔒 Security Features

- **Password Hashing:** bcrypt with salt
- **JWT Security:** HMAC-SHA256 with configurable secret
- **Input Validation:** Request validation with struct tags
- **CORS Support:** Configurable cross-origin requests
- **Rate Limiting:** Ready for implementation
- **SQL Injection Protection:** Using MongoDB with proper escaping

## 🚦 Health Monitoring

The application includes several monitoring features:

- **Health Check Endpoint:** `/health`
- **Request Logging:** Method, path, and execution time
- **Background Monitoring:** User count logged every 10 seconds
- **Graceful Shutdown:** 30-second timeout for cleanup

## 🔧 Troubleshooting

### Common Issues

1. **MongoDB Connection Failed:**
   ```bash
   # Check if MongoDB is running
   docker ps | grep mongo
   
   # Check logs
   docker-compose logs mongodb
   ```

2. **Port Already in Use:**
   ```bash
   # Find process using port 8080
   lsof -i :8080
   
   # Kill process
   kill -9 <PID>
   ```

3. **JWT Token Issues:**
   - Ensure `JWT_SECRET` is set consistently
   - Check token expiration (24 hours default)
   - Verify `Authorization: Bearer <token>` format

## 📈 Performance Considerations

- **Database Indexing:** Email field indexed for faster lookups
- **Connection Pooling:** MongoDB driver handles connection pooling
- **Pagination:** Implemented to handle large user datasets
- **Graceful Shutdown:** Ensures proper cleanup of resources

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👥 Authors

- **Your Name** - *Initial work* - [YourGitHub](https://github.com/yourusername)

## 🙏 Acknowledgments

- 7-solutions for the backend challenge
- Go community for excellent tooling and libraries
- MongoDB team for the robust Go driver