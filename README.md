# Addis Eats API — Day 60 (Logging & API Documentation)

Migrates logging to structured `log/slog` with request-scoped correlation IDs and adds code-first OpenAPI 3 / Swagger UI documentation (`swaggo`).

## Logging Policy

- **Output:** `stdout` only (`slog.NewTextHandler` at `Debug` when `APP_ENV=development`; `slog.NewJSONHandler` at `Info` otherwise).
- **Correlation:** `requestID` middleware derives `app.logger.With("request_id", id)` into the request context, so every error and request-completion line shares the same `request_id`.
- **Health Noise:** `GET /v1/health` logs at `Debug` rather than `Info`.
- **Redaction:** `order.Phone` implements `slog.LogValuer` masking all but the last two digits; request bodies and secrets are never logged.

## Swagger UI

Publicly served at `/swagger/` (enabled deliberately because Addis Eats is a public food-delivery API):

```bash
swag init -g cmd/api/main.go -o docs
go run ./cmd/api
# Open http://localhost:8080/swagger/index.html
```
