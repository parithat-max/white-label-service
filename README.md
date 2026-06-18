# white-label-service

Backend service for the white-label platform. Exposes:
- `GET  /healthcheck/v1/check` — liveness probe
- `GET  /healthcheck/v1/ready` — readiness probe
- `GET  /v1/users`              — paginated list of users
- `GET  /v1/users/:id`          — fetch one user

Built on the same hexagonal (Ports & Adapters) layout as `rca-onboarding` so
new bounded contexts can be slotted in without restructuring.

## Layout (hexagonal — ADR-001 / ADR-015)

```
cmd/api       HTTP server (Fiber) with healthcheck + users routes
internal/
  domain/         User aggregate, Email value object, sentinel errors
  port/           outbound UserRepository (driven port)
  application/    user service (implements the use cases)
  adapter/
    inbound/rest/ healthcheck + users handlers
    outbound/     postgres/ shared (TxManager) + user (repository)
  infrastructure/ config, gorm pool, fiber, zerolog
pkg/httpkit    shared response envelope
migrations/    goose SQL — schema + seed
```

## Application layer

```
GET /v1/users       → ListUsers(page, pageSize) → ([]User, total)
GET /v1/users/:id   → GetUser(id)               → *User
```

Domain guards: email must be non-empty and contain `@`; the aggregate
enforces a non-empty name; the repository translates the postgres unique
violation into `errcode.ErrUserEmailTaken` so the application layer can
decide without importing gorm.

## Run

```sh
# 1. Apply schema + seed (needs goose; see Taskfile.yml)
DB_URL=postgres://admin:***@localhost:5432/white_label?sslmode=disable \
  goose -dir migrations/postgres postgres "$DB_URL" up

# 2. Run the API (listens on HTTP_SERVER_PORT, default 8080)
DB_URL=postgres://admin:***@localhost:5432/white_label?sslmode=disable \
  go run ./cmd/api

# 3. Smoke test
curl -s localhost:8080/v1/users
curl -s localhost:8080/v1/users/11111111-1111-1111-1111-111111111111
curl -s localhost:8080/healthcheck/v1/check
```

## Status

Walking skeleton. Only read endpoints + the application-layer
`CreateUser` use case ship today; the inbound `POST /v1/users` handler is
the natural next addition and follows the existing handler pattern.