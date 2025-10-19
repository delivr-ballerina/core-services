# User Service

The User Service handles all user-related operations including user profiles, addresses, and preferences.

## Features

- ✅ User profile management (CRUD)
- ✅ Multiple delivery addresses
- ✅ User preferences (dietary restrictions, allergies, notifications)
- ✅ RESTful API with JSON responses
- ✅ PostgreSQL database with GORM
- ✅ JWT authentication (Asgardeo integration ready)
- ✅ CORS support
- ✅ Request logging
- ✅ Health check endpoint

## Tech Stack

- **Language**: Go 1.22+
- **Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **Authentication**: JWT (Asgardeo ready)

## Prerequisites

- Go 1.22+
- PostgreSQL 15+
- Docker (optional)

## Getting Started

### 1. Install Dependencies

```bash
go mod download
```

### 2. Configure Environment

Create a `.env` file:

```bash
cp .env.example .env
```

Update the variables in `.env`:

```env
USER_SERVICE_PORT=8001
USER_DB_URL=postgresql://delivr_admin:delivr_pass_2024@localhost:5432/user_db
ASGARDEO_JWKS_URL=https://api.asgardeo.io/t/YOUR_ORG/oauth2/jwks
ASGARDEO_ISSUER=https://api.asgardeo.io/t/YOUR_ORG/oauth2/token
CORS_ALLOWED_ORIGINS=*
NODE_ENV=development
LOG_LEVEL=debug
```

### 3. Run Database Migrations

The service will automatically create tables on startup using GORM Auto-Migrate.

### 4. Start the Service

```bash
go run cmd/main.go
```

The service will start on port `8001`.

## API Endpoints

### Health Check

```
GET /health
```

Response:
```json
{
  "status": "healthy",
  "service": "user-service",
  "version": "1.0.0",
  "time": "2025-10-19T12:00:00Z"
}
```

### User Profile

#### Get Current User
```
GET /api/v1/users/me
Authorization: Bearer {token}
```

#### Update Current User
```
PUT /api/v1/users/me
Authorization: Bearer {token}
Content-Type: application/json

{
  "firstName": "John",
  "lastName": "Doe",
  "phone": "+1234567890"
}
```

#### Delete Current User
```
DELETE /api/v1/users/me
Authorization: Bearer {token}
```

### Addresses

#### Get All Addresses
```
GET /api/v1/users/me/addresses
Authorization: Bearer {token}
```

#### Add New Address
```
POST /api/v1/users/me/addresses
Authorization: Bearer {token}
Content-Type: application/json

{
  "label": "Home",
  "addressLine": "123 Main St",
  "city": "New York",
  "state": "NY",
  "zipCode": "10001",
  "latitude": 40.7128,
  "longitude": -74.0060,
  "isDefault": true
}
```

#### Update Address
```
PUT /api/v1/users/me/addresses/{id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "label": "Work",
  "isDefault": false
}
```

#### Delete Address
```
DELETE /api/v1/users/me/addresses/{id}
Authorization: Bearer {token}
```

### Preferences

#### Get Preferences
```
GET /api/v1/users/me/preferences
Authorization: Bearer {token}
```

#### Update Preferences
```
PUT /api/v1/users/me/preferences
Authorization: Bearer {token}
Content-Type: application/json

{
  "dietaryRestrictions": ["vegetarian", "gluten-free"],
  "allergies": ["peanuts"],
  "favoriteCuisines": ["italian", "mexican"],
  "notificationsEnabled": true,
  "languagePreference": "en"
}
```

### Admin Routes

#### List All Users
```
GET /api/v1/users?page=1&pageSize=10
Authorization: Bearer {token}
```

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    user_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    email_verified BOOLEAN DEFAULT FALSE,
    phone_verified BOOLEAN DEFAULT FALSE,
    profile_picture_url TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

### Addresses Table
```sql
CREATE TABLE addresses (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    label VARCHAR(100),
    address_line TEXT NOT NULL,
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    zip_code VARCHAR(20),
    country VARCHAR(100) DEFAULT 'USA',
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    is_default BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

### User Preferences Table
```sql
CREATE TABLE user_preferences (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    dietary_restrictions TEXT,
    allergies TEXT,
    favorite_cuisines TEXT,
    notifications_enabled BOOLEAN DEFAULT TRUE,
    email_notifications BOOLEAN DEFAULT TRUE,
    sms_notifications BOOLEAN DEFAULT TRUE,
    push_notifications BOOLEAN DEFAULT TRUE,
    language_preference VARCHAR(10) DEFAULT 'en',
    default_payment_method VARCHAR(255),
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

## Docker

### Build Docker Image

```bash
docker build -t delivr/user-service:latest .
```

### Run with Docker

```bash
docker run -p 8001:8001 \
  -e USER_DB_URL=postgresql://delivr_admin:delivr_pass_2024@postgres:5432/user_db \
  delivr/user-service:latest
```

### Run with Docker Compose

```yaml
version: '3.8'
services:
  user-service:
    build: .
    ports:
      - "8001:8001"
    environment:
      - USER_SERVICE_PORT=8001
      - USER_DB_URL=postgresql://delivr_admin:delivr_pass_2024@postgres:5432/user_db
    depends_on:
      - postgres
```

## Development

### Run Tests

```bash
go test ./...
```

### Run with Hot Reload

Install Air:
```bash
go install github.com/cosmtrek/air@latest
```

Run:
```bash
air
```

## Project Structure

```
user-service/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration
│   │   └── config.go
│   ├── handler/                # HTTP handlers
│   │   └── user_handler.go
│   ├── service/                # Business logic
│   │   └── user_service.go
│   ├── repository/             # Database layer
│   │   └── user_repository.go
│   ├── model/                  # Data models & DTOs
│   │   ├── user.go
│   │   └── dto.go
│   └── middleware/             # Middlewares
│       ├── auth.go
│       ├── cors.go
│       └── logger.go
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

## TODOs

- [ ] Integrate Asgardeo JWT validation
- [ ] Add comprehensive unit tests
- [ ] Add integration tests
- [ ] Add API documentation with Swagger
- [ ] Implement rate limiting
- [ ] Add caching with Redis
- [ ] Add metrics collection
- [ ] Implement graceful shutdown

## License

MIT
