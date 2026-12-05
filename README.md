# SimpleBank

[English](README.md) | [ไทย](README.th.md)

A simple banking REST API written in Go (Gin + GORM + PostgreSQL). Manage accounts and transfer money between them.

## Features

- Account CRUD
- Transactional transfers between accounts (`TransferTx`)
- Swagger UI to browse and try the API

## Tech Stack

Go 1.25 · [Gin](https://github.com/gin-gonic/gin) · [GORM](https://gorm.io) · PostgreSQL · [swaggo](https://github.com/swaggo/swag)

## Project Structure

```
cmd/api/                 entrypoint + routing
internal/delivery/http/  HTTP handlers + request structs
internal/usecase/        business logic
internal/repository/     database access
internal/domain/         models (Account, Entry, Transfer)
pkg/database/            PostgreSQL connection
docs/                    generated swagger
```

## Getting Started

1. Install Go 1.25+ and have a PostgreSQL instance running.
2. Create a `.env` file in the project root:

   ```env
   DB_HOST=localhost
   DB_USERNAME=postgres
   DB_PASSWORD=your_password
   DB_NAME=simplebank
   DB_PORT=5432
   ```

3. Run the server:

   ```bash
   go run ./cmd/api
   ```

The server listens on `http://localhost:8080`. Swagger UI: `http://localhost:8080/swagger/index.html`

## API

| Method | Path            | Description               |
|--------|-----------------|---------------------------|
| POST   | `/accounts`     | Create an account         |
| GET    | `/accounts`     | List all accounts         |
| GET    | `/accounts/:id` | Get an account by ID      |
| PUT    | `/accounts/:id` | Update an account         |
| DELETE | `/accounts/:id` | Delete an account         |
| POST   | `/transfers`    | Transfer between accounts |

Examples:

```bash
curl -X POST localhost:8080/accounts \
  -H 'Content-Type: application/json' \
  -d '{"owner":"Mai","balance":1000,"currency":"THB"}'

curl -X POST localhost:8080/transfers \
  -H 'Content-Type: application/json' \
  -d '{"from_account_id":1,"to_account_id":2,"amount":100}'
```

## Regenerate Swagger

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go
```
