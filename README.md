# Addis Eats API (M4 Day 63)

API security hardening, token-bucket rate limiting (`golang.org/x/time/rate`), mass-assignment defense, and OWASP API Security Top 10 audit for `addis-eats-api`.

## SECURITY Audit

| # | Control | Implementation | Verification |
| :--- | :--- | :--- | :--- |
| 1 | Authentication fail-closed | HS256 JWT + `iss`/`aud`/`exp` validation (`requireAuth`); startup exits if `JWT_SECRET < 16B` | `auth_test.go`, `security_test.go` |
| 2 | Role-based access control | `requireRole` middleware fails closed (`403`) | `policy_test.go`, `security_test.go` |
| 3 | Object-level ownership (BOLA / API1) | Store-scoped `order.Filter`, `canViewOrder`/`canModifyDish` return `404` | `policy_test.go`, `security_test.go` |
| 4 | Algorithm confusion & replay | `jwt.WithValidMethods([]string{"HS256"})`; single-use SHA-256 rotated refresh tokens | `auth_test.go`, `security_test.go` |
| 5 | Secret/PII hygiene | `user.Phone` omitted from JSON & masked in `slog`; bcrypt `DummyHash`; `no-store` cache control | `security_test.go` |
| 6 | Mass assignment defense (API3) | Role-specific PATCH DTOs (`customerPatchOrderRequest`, `courierPatchOrderRequest`, `restaurantPatchOrderRequest`) + `DisallowUnknownFields` | `security_test.go` |
| 7 | Bounded payloads & pagination | `http.MaxBytesReader` (1 MiB -> `413`) on all writes; `limit = min(limit, 100)` on all collections | `security_test.go`, `audit.sh` |
| 8 | Brute-force & rate limiting | Per-key `rate.Limiter` (2 rps, burst 4; login 5/min, burst 5), `RemoteAddr`-only client IP, `429` + `Retry-After` + `Warn` log | `security_test.go`, `bruteforce.sh` |
| 9 | Transport headers & strict CORS | `nosniff`, `DENY`, `no-referrer`; exact-match `CORS_ORIGINS` allowlist | `middleware_test.go`, `security_test.go` |

### Residual Risks

- **In-memory rate buckets & stores:** Per-instance memory state resets on restart and is not shared across horizontal replicas (move buckets and refresh/order stores to Redis/PostgreSQL before scaling horizontally).
- **Direct peer IP assumptions:** `clientIP` reads `r.RemoteAddr` directly; when deploying behind a trusted reverse proxy or load balancer, parse `X-Forwarded-For` / `Forwarded` strictly after verifying the peer IP belongs to a trusted proxy CIDR.
- **No TLS termination in app binary:** Production deployments must terminate HTTPS at the reverse proxy (`Caddy`/`nginx`/cloud ALB) and add `Strict-Transport-Security`.

## Verify

```powershell
$env:JWT_SECRET = "dev-secret-change-me-32-characters"
go vet ./...
go test -v ./...
```
