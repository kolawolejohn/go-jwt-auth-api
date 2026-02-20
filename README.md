# go-jwt-auth-api

JWT-authenticated REST API in Go, built with Gin and MongoDB. The project is structured as a small but realistic starter for:

- User registration and login with hashed passwords
- JWT authentication and role-based authorization
- Modular domain packages (auth, user, product)
- Soft delete and immediate token revocation via database checks

It is intended as a learning resource and a base that others can fork and extend.

## Features

- Go 1.25.x
- Gin HTTP framework
- MongoDB persistence
- JWT-based authentication (access tokens)
- Role-based authorization (admin)
- Soft delete for users and products
- Immediate token revocation by checking user status on every request
- Pagination for user and product listing

## Tech stack

- Language: Go
- Web framework: github.com/gin-gonic/gin
- Database: MongoDB (go.mongodb.org/mongo-driver)
- Auth: github.com/golang-jwt/jwt/v5
- Config: github.com/joho/godotenv

## Project layout

High-level structure:

- cmd/api
  - main.go – application entrypoint
- internal/app
  - app.go – application wiring (config, DB client)
- internal/config
  - config.go – environment-based configuration
- internal/db
  - mongo.go – MongoDB connection
- internal/http
  - router.go – Gin router and HTTP wiring
  - health.go – health check endpoint
  - middleware/auth.go – JWT authentication + user status checks
  - middleware/roles.go – admin-only routes
- internal/auth
  - service.go – register/login logic
  - handler.go – HTTP handlers
  - routes.go – /auth routes
  - jwt.go – JWT claims, creation, parsing
- internal/user
  - model.go – User and PublicUser models
  - repo.go – MongoDB access for users (including soft delete)
  - service.go – business logic (me, list, update, delete)
  - handler.go – HTTP handlers
  - routes.go – /users and /admin/users routes
- internal/product
  - model.go – Product models
  - repo.go – MongoDB access for products (including soft delete)
  - service.go – business logic
  - handler.go – HTTP handlers
  - routes.go – /products and /admin/products routes

## Configuration

The application reads configuration from environment variables via a .env file. Required variables (see internal/config/config.go):

- MONGO_URI – MongoDB connection string
- MONGO_DB_NAME – database name
- JWT_SECRET – secret key for signing JWTs
- PORT – HTTP server port (e.g. 8080)
- REDIS_ADDR – Redis address (e.g. localhost:6379)

Example .env:

```env
MONGO_URI=mongodb://localhost:27017
MONGO_DB_NAME=go_jwt_auth_api
JWT_SECRET=super-secret-key-change-me
PORT=8080
REDIS_ADDR=localhost:6379
```

## Getting started

Prerequisites:

- Go installed
- MongoDB running locally (or in the cloud)

Install dependencies:

```bash
go mod tidy
```

Run the API:

```bash
go run ./cmd/api
```

The server will start on:

```text
http://localhost:<PORT>
```

with PORT taken from the environment (e.g. 8080).

### Using Air (live reload)

This repo is compatible with Air for hot reload during development.

Install Air:

```bash
go install github.com/air-verse/air@latest
```

Then run from the project root:

```bash
air
```

Air will use .air.toml to run the server and reload on file changes.

## API overview

Base URL:

```text
/api/v1
```

### Auth

- POST /auth/register
  - Body: { "email": string, "password": string, "name": string }
  - Response: { "token": string, "user": PublicUser }

- POST /auth/login
  - Body: { "email": string, "password": string }
  - Response: { "token": string, "user": PublicUser }

The token is a JWT Bearer token that must be sent in the Authorization header:

```http
Authorization: Bearer <token>
```

### User (authenticated)

- GET /users/me
  - Returns the current authenticated user.

- PATCH /users/me
  - Body: { "name": string? }
  - Allows a user to update their own name.

### Admin – users

Requires an admin role. The admin routes are protected by:

- JWT authentication middleware
- Admin-only middleware

Endpoints:

- GET /admin/users
  - Query params: page, limit
  - Returns paginated list of users (excluding soft-deleted users).

- PATCH /admin/users/:id
  - Body: { "name"?: string, "role"?: string }
  - Updates user fields. Partial update (PATCH style).

- DELETE /admin/users/:id
  - Soft-deletes the user (sets Deleted flag and DeletedAt).
  - After this, authentication middleware will reject any tokens belonging to this user.

### Products

Public:

- GET /products
  - Query params: page, limit
  - Returns paginated list of non-deleted products.

- GET /products/:id
  - Returns a single product by ID.

Admin (requires admin role):

- POST /admin/products
  - Body: { "name": string, "description": string, "priceCents": number }
  - Creates a new product.

- PATCH /admin/products/:id
  - Body: { "name"?: string, "description"?: string, "priceCents"?: number }
  - Partial update of a product.

- DELETE /admin/products/:id
  - Soft-deletes the product (Deleted + DeletedAt).

## Token revocation strategy

This project demonstrates an approach to immediate token revocation without a refresh token system:

- Users have a Deleted flag in MongoDB.
- The AuthRequired middleware:
  - Validates the JWT.
  - Loads the user from MongoDB using the user ID from the token.
  - Rejects the request if the user is missing or Deleted is true.
- Admin-only endpoints can soft-delete users.

As a result:

- If an account is compromised, an admin can disable the user.
- All existing tokens for that user become unusable immediately, even if they have not yet expired.

This can be combined in the future with:

- Short-lived access tokens (e.g. 15 minutes)
- Refresh tokens stored server-side for longer-lived sessions
- Per-user tokenVersion for mass invalidation

## Contributing

Suggestions and PRs are welcome. Ideas to extend this project:

- Add refresh token support and a /auth/refresh endpoint.
- Add password reset flows.
- Add more domain modules (orders, payments, etc.).
- Add tests for handlers and services.
