# POS BE API

Backend service for Retail POS built with Golang, Echo, GORM, Redis, and PostgreSQL.

This repository uses a layered architecture (router -> handler -> service -> repository -> model) and includes an OTP flow implementation designed to be clean, readable, and interview-friendly.

## Table of Contents

- Overview
- Tech Stack
- Project Structure
- How the App Starts
- Prerequisites
- Configuration
- Database Migration
- Run the Application
- Testing
- API Conventions
- OTP Flow
- Postman Collection
- Docker
- Notes for Interview Discussion
- Troubleshooting

## Overview

Main responsibilities of this service:

- Authentication and authorization support (JWT + RBAC)
- POS domain modules (user, store, product, order, payment, shipping, and others)
- Integration points (cache, email, external services)
- OTP flow with 2 endpoints:
	- Request OTP
	- Validate OTP

## Tech Stack

- Language: Go 1.18+
- HTTP: Echo v4
- ORM/DB Access: GORM
- Database: PostgreSQL
- Migration: golang-migrate
- Cache: Redis (redigo)
- Auth: JWT
- Authorization: Casbin RBAC
- Logging: Zap
- Validation: ozzo-validation

## Project Structure

High-level structure:

```text
.
|- main.go
|- cmd/                    # app bootstrap, CLI commands (including migration)
|- config/                 # config object + Viper setup
|- internal/app/
|  |- router/              # route grouping per module
|  |- handler/             # HTTP handlers (thin controllers)
|  |- service/             # business logic/use cases
|  |- repository/          # data access
|  |- model/               # database entities
|  |- dto/                 # request/response structures
|  |- middleware/          # wrapper, auth, audit trail, etc.
|  |- util/                # helpers and structured errors
|- migrations/sql/         # SQL migration files
|- params/app.env.sample   # example environment config
|- postman_otp_collection.json
```

## How the App Starts

Startup flow:

1. `main.go` sets timezone to `Asia/Jakarta`
2. `cmd.Execute()` runs root command
3. Config, logger, DB, cache, RBAC are initialized
4. Repositories are created and injected into services
5. Services are injected into handlers
6. Router registers all endpoints
7. Echo server starts

This dependency injection style keeps modules loosely coupled and testable.

## Prerequisites

Install these first:

- Go 1.18 or newer
- PostgreSQL
- Redis
- Git

Optional for container run:

- Docker

## Configuration

1. Copy sample env file:

```bash
cp params/app.env.sample params/app.env
```

2. Update values in `params/app.env` according to your local environment.

Important keys:

- App:
	- `APP_HOST`
	- `APP_PORT`
	- `APP_LOG_LEVEL`
	- `APP_MIGRATION_PATH`
- PostgreSQL:
	- `DB_HOST`
	- `DB_PORT`
	- `DB_NAME`
	- `DB_USERNAME`
	- `DB_PASSWORD`
- Redis:
	- `REDIS_HOST`
	- `REDIS_PORT`
	- `REDIS_PASSWORD`
- JWT:
	- `JWT_ACCESS_SECRET`
	- `JWT_REFRESH_SECRET`
	- `JWT_ACCESS_TTL`
	- `JWT_REFRESH_TTL`

Note:

- Config loader reads `app.env` using Viper from several paths (including `./params`).

## Database Migration

Run migration up:

```bash
go run main.go migrate
```

Run migration down:

```bash
go run main.go migratedown
```

Migration SQL files are located in:

- `migrations/sql`

## Run the Application

Run API server:

```bash
go run main.go
```

Default sample port from env sample:

- `8001`

Health check endpoint:

```bash
curl --location 'http://localhost:8001/health/check'
```

## Testing

Run all tests:

```bash
go test ./...
```

Run OTP service tests only:

```bash
go test ./internal/app/service -run OTP -v
```

Run with coverage:

```bash
go test -coverprofile=coverage.out
```

## API Conventions

Response wrapper follows a common shape:

```json
{
	"process_time": "3ms",
	"status": "success|failed",
	"code": "string",
	"message": "string",
	"data": {},
	"error_data": {}
}
```

General pattern:

- Handler handles bind + validate + response mapping
- Service contains business rules
- Repository does persistence

## OTP Flow

### Endpoint 1: Request OTP

- Method: `POST`
- URL: `/api/v1/otp/request`

Request body:

```json
{
	"user_id": "Robert"
}
```

Success response (example):

```json
{
	"status": "success",
	"message": "OTP requested successfully.",
	"data": {
		"user_id": "Robert",
		"otp": "615311"
	}
}
```

Behavior:

- Generate random numeric OTP (6 digits)
- Invalidate previous active OTP for same user
- Save new OTP with status `created`
- Set expiration to current time + 2 minutes

### Endpoint 2: Validate OTP

- Method: `POST`
- URL: `/api/v1/otp/validate`

Request body:

```json
{
	"user_id": "Robert",
	"otp": "615311"
}
```

Success response (example):

```json
{
	"status": "success",
	"message": "OTP validated successfully.",
	"data": {
		"user_id": "Robert",
		"message": "OTP validated successfully."
	}
}
```

### OTP Error Codes

- `otp_not_found`
- `otp_expired`
- `otp_already_validated`
- `invalid_otp`

### OTP cURL Examples

Request OTP:

```bash
curl --location 'http://localhost:8001/api/v1/otp/request' \
--header 'Content-Type: application/json' \
--data '{
	"user_id": "Robert"
}'
```

Validate OTP:

```bash
curl --location 'http://localhost:8001/api/v1/otp/validate' \
--header 'Content-Type: application/json' \
--data '{
	"user_id": "Robert",
	"otp": "615311"
}'
```

## Postman Collection

Import this file directly into Postman:

- `postman_otp_collection.json`

Collection variables included:

- `base_url`
- `user_id`
- `otp_code`

The Request OTP test script automatically stores returned OTP into `otp_code`.

## Docker

Project includes a multi-stage Dockerfile.

General build:

```bash
docker build -t retail-pos-be:local .
```

General run:

```bash
docker run --rm -p 8001:8001 retail-pos-be:local
```

Note:

- Ensure environment file and dependency services (PostgreSQL, Redis) are reachable from container.

## Notes for Interview Discussion

Key points you can explain:

1. Why this architecture:
	 - Clear separation of concerns
	 - Easy to unit test service layer
	 - Easier to scale modules by domain

2. Why OTP is designed this way:
	 - Single active OTP per user avoids ambiguity
	 - Explicit OTP state machine (`created`, `validated`, `expired`)
	 - Structured domain errors make client handling deterministic

3. Production hardening ideas:
	 - Add transactional locking for high concurrency
	 - Add rate limiting per user/IP
	 - Hash OTP before persistence
	 - Add observability metrics for OTP success/failure/expiry

## Troubleshooting

1. Config file not found:
	 - Ensure `params/app.env` exists and is readable

2. Database connection failed:
	 - Check DB host/port/credentials
	 - Confirm database exists

3. Redis connection failed:
	 - Check Redis host/port/password

4. Migration path issue:
	 - Verify `APP_MIGRATION_PATH` points to `migrations/sql`

5. CORS blocked from frontend:
	 - Update `ALLOW_ORIGINS` in env file

