# Addis Eats API — Day 59 (Middleware)

Wraps the HTTP router in a documented middleware chain (`cmd/api/middleware.go`) without altering handler logic.

## Middleware Chain

1. `recoverPanic`: catches panics in request goroutines, closes the connection, logs and emits a JSON `500`.
2. `requestID`: extracts or generates an `X-Request-Id`, sets the response header, and stores it on `r.Context()`.
3. `logRequest`: captures response status via `statusWriter` and logs method, path, status, duration, and request id.
4. `secureHeaders`: sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy: no-referrer`.
5. `enableCORS`: validates `Origin` against an exact-match whitelist (`CORS_ORIGINS`, default `http://localhost:3000`), sets `Vary: Origin`, and handles `OPTIONS` preflight with `204`.

## Tests

```bash
go test -race ./...
```
