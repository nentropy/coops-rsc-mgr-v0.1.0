# Coopres MVP Resource Management System

## Overview

The Coopres MVP is a comprehensive resource management system built in Go that provides CRUD operations for computing resources (CPU, memory, storage, network), smart allocation scheduling with conflict detection, and LLM-powered system analysis. The system now includes comprehensive JWT-based authentication with role-based access control and API rate limiting for enterprise-grade security and performance management.

## User Preferences

Preferred communication style: Simple, everyday language.

## Recent Changes (August 2, 2025)

✅ **Comprehensive Documentation Suite**
- Created complete API usage guide with Python frontend examples (`application_description.md`)
- Documented all architectural and design decisions (`coops_goals.md`)
- Built Go learning pathway for Java developers (`golang_learning_pathway.md`)
- Added comprehensive unit testing guide with examples (`tests/unit_test_guide.md`)
- Created educational test files with heavy commenting for novice programmers
- Added advanced questions and deployment suggestions (`AdvancedAndWishes.md`)
- Complete README.md with installation, usage, and deployment instructions
- Beginner's guide to Git version control and Claude 4.0 prompting (`using_git.md`)
- Proper .gitignore for Go projects

✅ **Authentication System Implementation** 
- Added comprehensive JWT-based authentication with access and refresh tokens
- Implemented role-based access control (Admin, Manager, User, ReadOnly roles)
- Created user management system with secure password hashing
- Added API key authentication for programmatic access

✅ **Rate Limiting System**
- Implemented token bucket rate limiting with configurable limits per role
- Added IP-based rate limiting for unauthenticated requests
- Role-based rate limits: Admin (200 req/min), Manager (100 req/min), User (50 req/min), ReadOnly (25 req/min)
- Global rate limiting with burst protection

✅ **Security Enhancements**
- Secure password hashing using bcrypt
- JWT token validation with proper expiration handling
- CORS middleware for cross-origin requests
- Comprehensive error handling with trace IDs

✅ **Educational Focus**
- All documentation written with novice programmers in mind
- Heavy commenting in test files explaining Go concepts
- Comparison with Java concepts throughout documentation
- Step-by-step learning pathway from basics to advanced topics

✅ **Server Status**
- Server successfully running on port 5000
- Default admin user created: admin@coopres.local / admin123
- All authentication endpoints operational
- Rate limiting middleware active and functional

## Recent Changes (2025-07-19)

✓ Fixed Go version compatibility (downgraded from 1.21 to 1.19 for environment support)
✓ Resolved compilation errors in middleware and handlers
✓ Updated server configuration to run on port 5000 (required for Replit)
✓ Successfully deployed and tested complete resource management system
✓ Verified all core functionality: health checks, CRUD operations, allocations, metrics
✓ System is running and responding to all API endpoints correctly

## System Architecture

### Backend Architecture
- **Language**: Go 1.21+
- **Architecture Pattern**: Layered architecture with clear separation of concerns
- **Deployment**: Single binary approach for easy deployment
- **Storage**: In-memory storage for MVP (designed with repository pattern for easy database migration)
- **API**: RESTful HTTP API with OpenAPI specification
- **Observability**: Built-in Prometheus metrics, structured logging, and health checks

### Key Design Decisions
- **Single Binary**: Chosen for MVP simplicity and easy deployment without external dependencies
- **In-Memory Storage**: Provides fast access and simplifies MVP deployment, with repository pattern allowing future database integration
- **Layered Architecture**: Separates HTTP handlers, business logic services, and data storage for maintainability
- **Middleware-Based**: Uses HTTP middleware for cross-cutting concerns like logging, metrics, and error handling

## Key Components

### Core Models (`internal/models/`)
- **Resource Model**: Represents computing resources (CPU, memory, storage, network) with validation
- **Allocation Model**: Handles resource allocation requests with time-based scheduling
- **Validation**: Custom validators for resource constraints and business rules

### HTTP Layer (`internal/handlers/`)
- **Health Handler**: System health checks and readiness endpoints
- **Resources Handler**: CRUD operations for resource management
- **Allocations Handler**: Resource allocation and scheduling endpoints

### Business Logic (`internal/services/`)
- **Allocator Service**: Handles allocation logic, conflict detection, and priority management
- **Analyzer Service**: LLM-powered system analysis using OpenAI API

### Storage Layer (`internal/storage/`)
- **Memory Storage**: In-memory implementation of repository interface
- **Repository Interface**: Abstraction layer for future database integration

### Infrastructure (`internal/middleware/`, `pkg/`)
- **Logging Middleware**: Structured request/response logging
- **Metrics Middleware**: Prometheus metrics collection
- **Error Middleware**: Centralized error handling
- **Logger Package**: Structured logging utilities
- **Metrics Package**: Metrics collection and reporting
- **Errors Package**: Custom error types and handling

## Data Flow

### Resource Management Flow
1. HTTP request received by resource handler
2. Input validation using model validators
3. Business logic processing in services layer
4. Data persistence through repository interface
5. Response formatting and error handling via middleware

### Allocation Scheduling Flow
1. Allocation request received and validated
2. Conflict detection against existing allocations
3. Priority-based scheduling decisions
4. Time window validation (15 minutes to 24 hours duration)
5. State management (Pending → Active → Completed/Canceled)

### LLM Analysis Flow
1. System data collection from storage layer
2. Data formatting for OpenAI API consumption
3. Analysis request to OpenAI service
4. Response processing and report generation
5. Timestamped report storage in analysis directory

## External Dependencies

### Required Dependencies
- **Go Standard Library**: HTTP server, JSON processing, time handling
- **OpenAI API** (Optional): For LLM-powered system analysis features
- **Prometheus Client**: Metrics collection and exposition

### Optional Integrations
- **OpenAI API Key**: Required only for analysis features, system functions without it
- **External Monitoring**: Prometheus-compatible metrics endpoint available

## Deployment Strategy

### MVP Deployment
- **Single Binary**: Compile to single executable for easy deployment
- **Configuration**: YAML-based configuration with local overrides
- **Container Support**: Dockerfile provided for containerized deployment
- **Build Scripts**: Automated build and run scripts for development

### Observability
- **Health Checks**: Built-in health and readiness endpoints
- **Metrics**: Prometheus metrics exposed at `/metrics` endpoint
- **Logging**: Structured JSON logging with trace ID support
- **Error Handling**: Comprehensive error handling with proper HTTP status codes

### Scaling Considerations
- **Repository Pattern**: Enables future migration from in-memory to persistent database
- **Stateless Design**: HTTP handlers are stateless, enabling horizontal scaling
- **Configuration Management**: Environment-based configuration for different deployment environments

The system is designed to be a functional MVP that can handle real resource management scenarios while providing a solid foundation for future enhancements like persistent storage, authentication, and advanced scheduling algorithms.