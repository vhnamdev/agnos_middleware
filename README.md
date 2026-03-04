# Agnos Backend Middleware

A high-performance, production-ready backend service built with Go for the Agnos technical assessment. This service acts as a secure middleware connecting medical staff to an external Hospital Information System (HIS).

## Key Features & Architectural Decisions

* **Clean Architecture & Standard Go Layout:** Highly modular codebase separating transport, business logic, and data layers (`cmd`, `internal`, `pkg`, `deployments`).
* **Robust Authentication:** Secure JWT-based Auth (Access & Refresh Tokens) with session management and strict middleware validation.
* **External HIS Integration:** Designed to reliably fetch and map patient data from external hospital systems with proper error handling.
* **Resilience & Rate Limiting:** Implemented a concurrent-safe Rate Limiter using optimized memory locks to mitigate brute-force attacks and protect downstream services (Database, External APIs) from cascading failures under high load.
* **Reverse Proxy Integration:** Sits behind an Nginx reverse proxy for optimal request routing and security.
* **Comprehensive Testing:** High test coverage featuring Unit tests (Service/Repo layer with Mocks) and HTTP/Integration tests (Controller layer).
* **Containerized:** Fully Dockerized setup (App, PostgreSQL, Nginx, Mock HIS) for a seamless "one-click" deployment.

---

## Tech Stack

* **Language:** Go (Golang) 1.23
* **Web Framework:** Gin-Gonic
* **Database:** PostgreSQL (with GORM)
* **Web Server / Proxy:** Nginx
* **Testing:** Testify (Mock & Assert)
* **Infrastructure:** Docker & Docker Compose



## Getting Started

The easiest way to start the entire stack is via Docker Compose.

### 1. Start the Environment
```bash
docker-compose up -d --build

The API is routed via Nginx and will be available at http://localhost:8080 (or your configured port).
```
### 2. Stop the Environment
```bash
docker-compose down
```

## Testing & Quality Assurance
The project employs a strict testing strategy, separating business logic unit tests from HTTP transport integration tests.

Run All Tests

### 1. Unit tests & HTTP/Integration tests
```bash
go test ./tests/... -v -cover

```
**Result:**
![unit](assets/unit.png)

### 2. Performance & Security (Load Testing)
``` bash
go run .\cmd\loadtest\

To prove the system's resilience and the necessity of the Rate Limiter, a custom load test script (cmd/loadtest/main.go) was executed against the API.

Test Conditions: Fired 10,000 concurrent requests aimed at the protected endpoints.

Results:

Total execution time: ~7.8 seconds (High throughput, ~1,200+ RPS)

Successful Requests (200 OK): 198 (Precisely allowed by the sliding window rate limit rule)

Blocked Requests (429 Too Many Requests): 9,802 (Successfully intercepted at the middleware layer)

Server Crashes/Errors (500/502): 0


```
**Result:**
![loadtest](assets/loadtest.png)


## Project Structure
```bash
.
├── cmd/
│   ├── loadtest/       # Custom concurrent load testing tool
│   └── server/         #  Main application entrypoint
├── deployments/
│   └── nginx/          # Nginx reverse proxy configurations
├── internal/           # Private application code
│   ├── configs/        # Environment configurations
│   ├── controller/     # HTTP handlers and input validation
│   ├── dto/            # Data Transfer Objects
│   ├── middleware/     # Auth, RateLimiter, Global Error Handlers
│   ├── model/          # Database entities
│   ├── repository/     # Database operations
│   ├── routes/         # API Routing setup
│   └── service/        # Core business logic and external calls
├── pkg/                # Public/Shared libraries
│   ├── apperr/         # Custom application errors
│   ├── database/       # Postgres connection setup
│   ├── token/          # JWT generation and validation
│   └── utils/          # Hashing and helpers
├── tests/              # HTTP Integration Tests
├── docker-compose.yml  # Container orchestration
└── Dockerfile          # Multi-stage build instructions for the Go App
```

### Author: Vu Hoang Nam