# Gin Clean Architecture Auth API

This project is a RESTful API in Go using the Clean Architecture pattern, Gin for HTTP, GORM for PostgreSQL, JWT for authentication, and bcrypt for password hashing.

## Project Structure

```
/domain           # Entities and repository interfaces
/usecase          # Business logic (register, login, CRUD)
/repository       # Data access layer (GORM/Postgres)
/delivery/http    # HTTP handlers and routes (Gin)
/middleware       # JWT and other middleware
/config           # .env and config loader
main.go           # Entry point, DI, Gin setup
```

## Execution Flow

1. **main.go** loads config, connects to DB, sets up DI, runs Gin server.
2. **/domain** defines User entity and repository interface.
3. **/usecase** implements business logic (register, login, CRUD, JWT).
4. **/repository** implements UserRepository using GORM/Postgres.
5. **/delivery/http** provides Gin handlers for register, login, and user CRUD.
6. **/middleware** provides JWT middleware for protected routes.
7. **/config** loads .env and environment variables.

## Features
- Register: Hash password, store user
- Login: Verify password, return JWT
- JWT Middleware: Protect routes
- CRUD: Create, Read, Update, Delete user
- PostgreSQL via GORM

## Running Locally

1. Copy `.env.example` to `.env` and fill in values
2. `go mod tidy`
3. `go run main.go`

## Running with Docker

### Using Docker Compose (Recommended)

```bash
# Build and start all services
docker-compose up --build

# Run in background
docker-compose up -d --build

# View logs
docker-compose logs -f app

# Stop services
docker-compose down
```

### Using Docker only

```bash
# Build the image
docker build -t clean-gin-auth .

# Run with PostgreSQL (make sure PostgreSQL is running)
docker run -p 8080:8080 \
  -e DATABASE_DSN="host=host.docker.internal user=postgres password=postgres dbname=clean_arch port=5432 sslmode=disable" \
  -e JWT_SECRET="your_jwt_secret_here" \
  clean-gin-auth
```

## API Endpoints

### Public Endpoints
- `POST /register` - Create new user
- `POST /login` - Login and get JWT token
- `GET /healthz` - Health check

### Protected Endpoints (Require JWT)
- `GET /users` - List all users
- `GET /users/:id` - Get user by ID
- `PUT /users/:id` - Update user
- `DELETE /users/:id` - Delete user

## Example Usage

### Register a new user
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Access protected endpoint
```bash
curl -X GET http://localhost:8080/users \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Environment Variables

- `DATABASE_DSN`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for JWT signing

## Docker Services

- **app**: Gin REST API (port 8080)
- **db**: PostgreSQL database (port 5432)
