# Coopres MVP - Resource Management System

A comprehensive resource management system built in Go with JWT authentication, role-based access control, and intelligent resource allocation.

## 🚀 Features

- **Resource Management**: CRUD operations for computing resources (CPU, memory, storage, network)
- **Smart Allocation**: Time-based scheduling with conflict detection and priority management
- **Authentication & Authorization**: JWT-based security with role-based access control
- **Rate Limiting**: Token bucket rate limiting with per-role limits
- **API Security**: Comprehensive security with CORS, input validation, and secure password hashing
- **Observability**: Built-in metrics, structured logging, and health checks
- **LLM Integration**: OpenAI-powered system analysis and insights

## 🏗️ Architecture

```
├── cmd/server/          # Application entry point
├── internal/
│   ├── handlers/        # HTTP request handlers
│   ├── services/        # Business logic layer
│   ├── models/          # Data models and validation
│   ├── storage/         # Data access layer
│   ├── middleware/      # HTTP middleware
│   └── config/          # Configuration management
├── pkg/                 # Shared utilities
├── configs/             # Configuration files
└── tests/               # Unit tests and examples
```

## 🚦 Quick Start

### Prerequisites
- Go 1.19 or higher
- Git

### Installation

1. Clone the repository:
```bash
git clone https://github.com/yourorg/coopres-mvp.git
cd coopres-mvp
```

2. Install dependencies:
```bash
go mod download
```

3. Run the server:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:5000`

### Default Admin Account
- Email: `admin@coopres.local`
- Password: `admin123`

## 📚 API Documentation

### Authentication Endpoints

#### Login
```bash
POST /auth/login
Content-Type: application/json

{
  "email": "admin@coopres.local",
  "password": "admin123"
}
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_at": "2025-07-19T17:00:00Z",
  "user": {
    "id": "user-123",
    "email": "admin@coopres.local",
    "role": "admin",
    "active": true
  }
}
```

#### Get Profile
```bash
GET /auth/profile
Authorization: Bearer YOUR_JWT_TOKEN
```

### Resource Management Endpoints

#### List Resources
```bash
GET /api/v1/resources
Authorization: Bearer YOUR_JWT_TOKEN
```

#### Create Resource (Manager+ role required)
```bash
POST /api/v1/resources
Authorization: Bearer YOUR_JWT_TOKEN
Content-Type: application/json

{
  "name": "Production Server",
  "type": "compute",
  "capacity": {
    "cpu": 16,
    "memory": 32768,
    "storage": 1000000,
    "network": 10000
  },
  "location": "datacenter-east-1"
}
```

#### Get Resource
```bash
GET /api/v1/resources/{id}
Authorization: Bearer YOUR_JWT_TOKEN
```

### User Management Endpoints (Admin only)

#### List Users
```bash
GET /api/v1/users
Authorization: Bearer YOUR_JWT_TOKEN
```

#### Create User
```bash
POST /api/v1/users
Authorization: Bearer YOUR_JWT_TOKEN
Content-Type: application/json

{
  "email": "newuser@example.com",
  "password": "securepass123",
  "role": "user",
  "first_name": "John",
  "last_name": "Doe",
  "department": "Engineering"
}
```

## 🔐 User Roles & Permissions

| Role | Permissions |
|------|------------|
| **Admin** | Full system access, user management, all resource operations |
| **Manager** | Create/update resources, view all allocations, manage team resources |
| **User** | Create allocations, view own resources, basic resource operations |
| **ReadOnly** | View resources and allocations only |

## 🛡️ Rate Limiting

The system implements role-based rate limiting:

| Role | Requests/Minute | Burst Size |
|------|----------------|------------|
| Admin | 200 | 40 |
| Manager | 100 | 20 |
| User | 50 | 10 |
| ReadOnly | 25 | 5 |
| Unauthenticated (IP-based) | 60 | 10 |

## 🔧 Configuration

Configuration is managed through YAML files and environment variables:

### Environment Variables
```bash
export PORT=5000
export ENVIRONMENT=production
export JWT_SECRET=your-secure-secret-key
export OPENAI_API_KEY=your-openai-key  # Optional for analysis features
```

### Config File (configs/config.yaml)
```yaml
port: 5000
environment: development
log_level: info

# Authentication
jwt_secret: your-secret-key-change-in-production
access_token_ttl: 15m
refresh_token_ttl: 168h  # 7 days

# Rate limiting
rate_limit_enabled: true
global_requests_per_min: 1000
ip_requests_per_min: 60
```

## 🧪 Testing

Run all tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

Run specific test:
```bash
go test -run TestResourceCreation ./tests
```

## 📊 Monitoring & Health Checks

### Health Endpoints
- `GET /health` - Basic health check
- `GET /health/ready` - Readiness check
- `GET /metrics` - Prometheus metrics

### Metrics
The system exposes Prometheus metrics including:
- HTTP request duration and count
- Authentication success/failure rates
- Rate limiting statistics
- Resource allocation metrics

## 🔄 Development Workflow

### Building
```bash
# Build for current platform
go build -o coopres-mvp cmd/server/main.go

# Cross-compilation for Linux
GOOS=linux GOARCH=amd64 go build -o coopres-mvp-linux cmd/server/main.go
```

### Code Quality
```bash
# Format code
go fmt ./...

# Lint code (requires golangci-lint)
golangci-lint run

# Run security checks (requires gosec)
gosec ./...
```

## 🐳 Docker Deployment

```dockerfile
FROM golang:1.19-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o coopres-mvp cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/coopres-mvp .
COPY --from=builder /app/configs ./configs

CMD ["./coopres-mvp"]
```

Build and run:
```bash
docker build -t coopres-mvp .
docker run -p 5000:5000 coopres-mvp
```

## 🚀 Deployment Options

### Simple Deployment Platforms
1. **Replit Deployments** - One-click deployment
2. **Railway** - `railway up`
3. **Fly.io** - `fly deploy`
4. **Google Cloud Run** - Serverless deployment
5. **Heroku** - `git push heroku main`

See `AdvancedAndWishes.md` for detailed deployment instructions.

## 📖 Documentation

- [`application_description.md`](application_description.md) - API usage guide and frontend development
- [`coops_goals.md`](coops_goals.md) - Architectural decisions and design rationale
- [`golang_learning_pathway.md`](golang_learning_pathway.md) - Go learning guide for Java developers
- [`tests/unit_test_guide.md`](tests/unit_test_guide.md) - Testing guide and examples
- [`AdvancedAndWishes.md`](AdvancedAndWishes.md) - Advanced topics and future enhancements

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Code Style
- Follow Go conventions and use `gofmt`
- Write tests for new functionality
- Update documentation for API changes
- Keep commits small and focused

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- [JWT-Go](https://github.com/golang-jwt/jwt) - JSON Web Token implementation
- [Testify](https://github.com/stretchr/testify) - Testing toolkit
- [Prometheus](https://prometheus.io/) - Monitoring and alerting

## 🆘 Support

If you encounter any issues or have questions:

1. Check the [documentation](docs/) for common solutions
2. Search existing [issues](https://github.com/yourorg/coopres-mvp/issues)
3. Create a new issue with detailed information
4. Join our community discussions

## 🗺️ Roadmap

- [ ] Database persistence (PostgreSQL)
- [ ] WebSocket support for real-time updates
- [ ] Advanced scheduling algorithms
- [ ] Multi-tenant support
- [ ] Resource optimization recommendations
- [ ] Mobile application
- [ ] Integration with cloud providers

---

**Built with ❤️ in Go**

*Coopres MVP - Empowering efficient resource management for modern infrastructure*