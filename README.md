# Golang Fiber Clean Architecture - Production Ready

Production-ready REST API menggunakan **Golang**, **Fiber Framework**, **PostgreSQL**, dan **Raw SQL** dengan **Clean Architecture pattern** (Handler-Service-Repository-Model).

## 🏗️ Architecture

Project ini menggunakan **Clean Architecture** dengan layer separation:

```
┌─────────────────────────────────────────┐
│  HANDLER (HTTP Layer)                   │
│  - Handle HTTP requests/responses       │
│  - Input validation                     │
│  - Call services                        │
└─────────────────────────────────────────┘
              ↓
┌─────────────────────────────────────────┐
│  SERVICE (Business Logic Layer)         │
│  - Business rules & workflows           │
│  - Data transformation                  │
│  - Orchestrate repositories             │
└─────────────────────────────────────────┘
              ↓
┌─────────────────────────────────────────┐
│  REPOSITORY (Data Access Layer)         │
│  - Raw SQL queries                      │
│  - Database operations                  │
│  - Data mapping                         │
└─────────────────────────────────────────┘
              ↓
┌─────────────────────────────────────────┐
│  MODEL (Domain Layer)                   │
│  - Entities & DTOs                      │
│  - Domain objects                       │
└─────────────────────────────────────────┘
```

## 🚀 Features

- ✅ **Clean Architecture** - Proper separation of concerns
- ✅ **Handler-Service-Repository Pattern** - Industry standard
- ✅ **Raw SQL with pgx** - No ORM, full SQL control
- ✅ **PostgreSQL** - Production-grade database
- ✅ **JWT Authentication** - Secure token-based auth
- ✅ **UUID Primary Keys** - Better scalability
- ✅ **Connection Pooling** - Optimized database connections
- ✅ **SQL Migrations** - Versioned database schema
- ✅ **Input Validation** - Request validation with custom errors
- ✅ **Role-Based Access Control** - Admin & user roles
- ✅ **Soft Delete** - Data preservation
- ✅ **Pagination** - Configurable page size
- ✅ **Dependency Injection** - Testable & maintainable
- ✅ **Graceful Shutdown** - Clean server shutdown
- ✅ **Docker Support** - Containerized deployment

## 📁 Project Structure

```
golang-fiber-clean/
├── config/
│   └── config.go              # App configuration
├── database/
│   ├── database.go            # PostgreSQL connection (pgx)
│   ├── migrations.go          # Migration runner
│   └── migrations/
│       ├── 001_create_users_table.sql
│       └── 002_create_products_table.sql
├── models/
│   ├── user.go                # User entity & DTOs
│   └── product.go             # Product entity & DTOs
├── repository/
│   ├── user_repository.go     # User data access (raw SQL)
│   └── product_repository.go  # Product data access (raw SQL)
├── service/
│   ├── auth_service.go        # Auth business logic
│   └── product_service.go     # Product business logic
├── handler/
│   ├── auth_handler.go        # Auth HTTP handlers
│   └── product_handler.go     # Product HTTP handlers
├── middleware/
│   ├── auth.go                # JWT authentication
│   └── logger.go              # Request logging
├── routes/
│   └── routes.go              # Route definitions
├── utils/
│   ├── auth.go                # JWT & password utilities
│   ├── response.go            # Standard API responses
│   └── validator.go           # Input validation
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── main.go                    # Application entry point
├── Makefile
└── README.md
```

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| **Framework** | [Fiber v2](https://gofiber.io/) - Fast HTTP framework |
| **Database** | PostgreSQL 15+ |
| **Driver** | [pgx/v5](https://github.com/jackc/pgx) - PostgreSQL driver with connection pooling |
| **Auth** | JWT (golang-jwt/jwt) |
| **Validation** | go-playground/validator |
| **Password** | bcrypt |
| **UUID** | google/uuid |

## 📋 Prerequisites

- Go 1.21+
- PostgreSQL 12+
- Make (optional)
- Docker & Docker Compose (optional)

## ⚙️ Installation

### Option 1: Local Setup

```bash
# 1. Clone repository
git clone https://github.com/yourusername/golang-fiber-clean.git
cd golang-fiber-clean

# 2. Initial setup
make setup

# 3. Edit .env with your database credentials
nano .env

# 4. Start PostgreSQL (if using Docker)
make db-up

# 5. Run application (will auto-migrate)
make run
```

### Option 2: Full Docker Setup

```bash
# 1. Clone repository
git clone https://github.com/yourusername/golang-fiber-clean.git
cd golang-fiber-clean

# 2. Copy environment file
cp .env.example .env

# 3. Start all services (PostgreSQL + App)
docker-compose up
```

Server akan jalan di `http://localhost:3000`

## 🔥 Quick Commands

```bash
make setup          # Initial setup
make run            # Run application
make dev            # Run with hot reload (requires air)
make build          # Build binary
make test           # Run tests
make test-coverage  # Run tests with coverage
make db-up          # Start PostgreSQL
make db-down        # Stop PostgreSQL
make db-reset       # Reset database
make docker-build   # Build Docker image
make docker-run     # Run with Docker Compose
make clean          # Clean build files
```

## 📡 API Endpoints

### Authentication

#### Register
```bash
POST /api/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123",
  "role": "user"  # optional: "user" or "admin"
}
```

**Response:**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "user",
      "is_active": true,
      "created_at": "2025-01-01T00:00:00Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

#### Login
```bash
POST /api/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}
```

#### Get Profile
```bash
GET /api/auth/profile
Authorization: Bearer <token>
```

#### Update Profile
```bash
PUT /api/auth/profile
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "John Updated"
}
```

### Products

#### List Products (Public)
```bash
GET /api/products?page=1&limit=10
```

**Response:**
```json
{
  "success": true,
  "message": "Products retrieved successfully",
  "data": {
    "data": [
      {
        "id": "...",
        "name": "Product 1",
        "description": "Description",
        "price": 99.99,
        "stock": 100,
        "category": "Electronics",
        "is_available": true,
        "user_id": "...",
        "user": {
          "id": "...",
          "name": "John Doe",
          "email": "john@example.com",
          "role": "user",
          "is_active": true,
          "created_at": "..."
        },
        "created_at": "...",
        "updated_at": "..."
      }
    ],
    "page": 1,
    "limit": 10,
    "total": 50,
    "total_pages": 5
  }
}
```

#### Get Product by ID (Public)
```bash
GET /api/products/:id
```

#### Create Product (Protected)
```bash
POST /api/products
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "New Product",
  "description": "Product description",
  "price": 99.99,
  "stock": 100,
  "category": "Electronics",
  "is_available": true
}
```

#### Update Product (Protected - Owner/Admin only)
```bash
PUT /api/products/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Updated Product",
  "price": 89.99,
  "stock": 150
}
```

#### Delete Product (Protected - Owner/Admin only)
```bash
DELETE /api/products/:id
Authorization: Bearer <token>
```

#### Get My Products (Protected)
```bash
GET /api/products/my/list?page=1&limit=10
Authorization: Bearer <token>
```

### Health Check
```bash
GET /
GET /api/health
```

## 🗄️ Database Schema

### Users Table
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(20) DEFAULT 'user',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);
```

### Products Table
```sql
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL CHECK (price >= 0),
    stock INTEGER DEFAULT 0 CHECK (stock >= 0),
    category VARCHAR(50),
    is_available BOOLEAN DEFAULT true,
    user_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

## 🔐 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 3000 |
| APP_ENV | Environment | development |
| APP_NAME | Application name | golang-fiber-clean |
| DB_HOST | Database host | localhost |
| DB_PORT | Database port | 5432 |
| DB_USER | Database user | postgres |
| DB_PASSWORD | Database password | postgres |
| DB_NAME | Database name | fiber_clean |
| DB_MAX_CONNECTIONS | Max DB connections | 25 |
| DB_MAX_IDLE_CONNECTIONS | Max idle connections | 5 |
| JWT_SECRET | JWT secret key | - |
| JWT_EXPIRE_HOURS | Token expiration (hours) | 24 |
| DEFAULT_PAGE_SIZE | Default pagination size | 10 |
| MAX_PAGE_SIZE | Max pagination size | 100 |

## 🧪 Testing

```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# Test specific package
go test -v ./repository/...
go test -v ./service/...
```

## 🐳 Docker Support

### Using Docker Compose (Recommended)
```bash
# Start all services
docker-compose up

# Stop services
docker-compose down

# Rebuild and start
docker-compose up --build
```

### Manual Docker
```bash
# Build image
docker build -t golang-fiber-clean .

# Run container
docker run -p 3000:3000 --env-file .env golang-fiber-clean
```

## 📝 Why This Architecture?

### 1. **Clean Architecture Benefits**
- ✅ **Testability** - Easy to unit test each layer
- ✅ **Maintainability** - Clear code organization
- ✅ **Scalability** - Easy to add new features
- ✅ **Flexibility** - Easy to swap implementations

### 2. **Raw SQL vs ORM**
- ✅ **Performance** - Direct control over queries
- ✅ **Flexibility** - Complex queries without ORM limitations
- ✅ **Transparency** - See exact SQL being executed
- ✅ **Optimization** - Fine-tune queries for performance

### 3. **pgx vs database/sql**
- ✅ **Performance** - Faster than standard database/sql
- ✅ **Connection Pooling** - Built-in pool management
- ✅ **PostgreSQL-specific** - Full PostgreSQL feature support
- ✅ **Type Safety** - Better type handling

## 🚀 Production Deployment Checklist

- [ ] Change JWT_SECRET to strong random string
- [ ] Set APP_ENV=production
- [ ] Use strong database credentials
- [ ] Enable SSL/TLS for database connections
- [ ] Configure proper CORS origins
- [ ] Setup reverse proxy (Nginx/Caddy)
- [ ] Enable rate limiting
- [ ] Setup monitoring (Prometheus/Grafana)
- [ ] Configure logging (Loki/ELK)
- [ ] Setup CI/CD pipeline
- [ ] Configure backup strategy
- [ ] Use secrets management (Vault/AWS Secrets)

## 🤝 Contributing

1. Fork repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## 📄 License

MIT License

## 👨‍💻 Author

Your Name - [@yourusername](https://github.com/yourusername)

## 🙏 Acknowledgments

- [Fiber Framework](https://gofiber.io/)
- [pgx](https://github.com/jackc/pgx)
- Clean Architecture by Robert C. Martin
- Go Community

---

**⭐ If this helps you, please star the repo!**

**📚 Check out my other projects at [github.com/yourusername](https://github.com/yourusername)**
