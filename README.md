# go-http

A layered Go HTTP API template with chi router, structured logging, middleware, and graceful shutdown.

## Project structure

```
go-http/
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Environment configuration
│   ├── handler/         # HTTP handlers (thin layer)
│   ├── middleware/      # Auth, logging, recovery
│   ├── server/          # Router and route wiring
│   └── service/         # Business logic
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

Add `internal/repository/` and `internal/model/` when you introduce a database.

## Quick start

```bash
cp .env.example .env
make run
```

Server listens on `http://localhost:8080`.

## Endpoints

| Method | Path     | Auth required | Description        |
|--------|----------|---------------|--------------------|
| GET    | `/`      | Yes           | Welcome message    |
| GET    | `/health`| Yes           | Health check JSON  |

Send any non-empty `Authorization` header, or set `AUTH_TOKEN` in `.env` and use `Authorization: Bearer <token>`.

```bash
curl -H "Authorization: Bearer dev" http://localhost:8080/
curl -H "Authorization: Bearer dev" http://localhost:8080/health
```

## Commands

```bash
make run          # Start dev server
make build        # Build binary to bin/server
make test         # Run tests
make docker-up    # Run with Docker Compose
```

## Adding features

1. **Model** — define types in `internal/model/`
2. **Repository** — data access in `internal/repository/`
3. **Service** — business logic in `internal/service/`
4. **Handler** — HTTP layer in `internal/handler/`
5. **Routes** — register in `internal/server/server.go`

## Environment variables

| Variable     | Default       | Description                              |
|--------------|---------------|------------------------------------------|
| `PORT`       | `8080`        | HTTP port                                |
| `ENV`        | `development` | Environment name                         |
| `AUTH_TOKEN` | (empty)       | If set, requires `Bearer <token>` header |
