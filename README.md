# white-label-service

Backend service for the white-label platform. Currently ships with a single
binary exposing the healthcheck route (liveness/readiness) — domain logic and
business endpoints will land here as the platform grows.

Built on the same hexagonal (Ports & Adapters) layout as `rca-onboarding` so
new bounded contexts can be slotted in without restructuring.

## Layout (hexagonal — ADR-001 / ADR-015)

```
cmd/api       HTTP server (Fiber) with healthcheck route
internal/
  config/         env-driven configuration (caarlos0/env)
  container/      fx DI composition
  infrastructure/ log (zerolog), fiber (HTTP server)
  adapter/        inbound/rest/healthcheck (handler + module)
pkg/httpkit    shared response envelope
```

## Run

```sh
task run:api     # listens on HTTP_SERVER_PORT (default 8080)
task test        # go test -race ./...
task build       # build cmd/api into bin/api
```

Smoke test:

```sh
curl -s localhost:8080/healthcheck/v1/check   # → {"message":"success","data":{"status":"ok"}}
curl -s localhost:8080/healthcheck/v1/ready   # → {"message":"success","data":{"status":"ready"}}
```

## Status

Walking skeleton. Only the healthcheck endpoint is wired up — the
`internal/domain`, `internal/port`, `internal/application`, and
`internal/adapter/outbound` directories are intentionally left empty so
new features can follow the established hexagonal pattern.