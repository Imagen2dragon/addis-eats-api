# Addis Eats API (M4 Day 61)

Stateless HS256 JWT authentication and rotating opaque refresh tokens for `addis-eats-api`.

## Authentication Architecture

- **Password verification (`internal/user`):** Bcrypt (`bcrypt.DefaultCost`) with constant-time dummy comparison against `user.DummyHash` on unknown phone lookups so attackers cannot enumerate accounts by timing or error message.
- **Access tokens (`internal/auth/token.go`):** Short-lived (15 min) HS256 JWTs carrying `sub` and `role`, with `iss`, `aud`, `iat`, `nbf`, and `exp` validated on every request (`jwt.WithValidMethods([]string{"HS256"})`).
- **Refresh tokens (`internal/auth/refresh.go`):** Single-use 24-byte `crypto/rand` tokens (`rt_<hex>`) stored as SHA-256 hashes (7-day TTL) and rotated on each call to `POST /v1/auth/refresh`.
- **Fail-closed startup:** Server refuses to start unless `JWT_SECRET` is set to at least 16 bytes.

## Seeded Users

| Account | Role | Phone | Password |
| :--- | :--- | :--- | :--- |
| Almaz | `customer` | `0911223344` | `almaz-pass-123` |
| Dawit | `courier` | `0922334455` | `dawit-pass-123` |
| Kategna | `restaurant` | `0933445566` | `kategna-pass-123` |

## Run & Verify

```powershell
$env:JWT_SECRET = "dev-secret-change-me-32-characters"
go run ./cmd/api
```

```powershell
go vet ./...
go test -v ./...
```
