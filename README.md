# Addis Eats API (M4 Day 71)

This branch updates order creation and status changes. Read the [contract and transition table](docs/design.md).

## Try an order

With Go installed and JWT_SECRET set as described below, run `go run ./cmd/api`. Open [Swagger](http://localhost:8080/swagger/index.html) or use [the HTTP examples](auth_checks.http).

1. Log in with the seeded customer in auth_checks.http. In Swagger, select Authorize and enter `Bearer <access token>`.
2. Send `POST /v1/orders` with the following JSON.

```json
{"area":"Bole","items":[{"dish_id":"d2","quantity":2}]}
```

3. Expect 201 and a Location header. Two Shiro cost 24,000 santim plus 1,200 service and 3,000 delivery, for 28,200 total.
4. Send `PATCH` to that Location with `{"status":"cancelled"}`. The first call returns 200. Repeating it returns 422 because cancellation is final.

**Migration from Day 64** — Replace `dish_ids` with `items`. Remove the phone from order requests. The server derives it from the signed-in account. Older shell scripts using the previous payload are incompatible.

## Upload Pipeline Security

- **Multipart & body bounds:** `http.MaxBytesReader` caps total upload payload at `MAX_UPLOAD_BYTES` (default `5 MiB`, returning `413 Payload Too Large`); `ParseMultipartForm(2 << 20)` spills larger parts to temp disk files and cleans them up with `RemoveAll()`.
- **Magic-byte sniffing (`internal/upload/validate.go`):** Reads only the first 512 bytes with `http.DetectContentType` (ignoring client `Content-Type` headers and filenames), rewinds (`Seek(0, io.SeekStart)`), and restricts uploads strictly to JPEG (`image/jpeg`), PNG (`image/png`), and WebP (`image/webp`). SVG is rejected.
- **Dimension bounds:** Calls `image.DecodeConfig` (with `golang.org/x/image/webp` registered) to reject corrupt payloads and pixel bombs exceeding `4000x4000` (`422`).
- **Safe sharded storage (`internal/storage/storage.go`):** Generates `crypto/rand` storage keys (`dishes/<2-char>/<32-hex><ext>`), atomically writes via `os.CreateTemp` + `os.Rename`, and enforces path confinement (`strings.HasPrefix` against cleaned `UPLOAD_DIR`).
- **Ownership & cleanup:** Only the dish-owning restaurant (`canModifyDish`, `404` for other restaurants) may attach `POST /v1/dishes/{id}/image`; replacing an image deletes the superseded file after metadata update succeeds.
- **Safe serving:** `GET /v1/dishes/{id}/image` serves the stored MIME type with `X-Content-Type-Options: nosniff` and `Cache-Control: public, max-age=86400`.

## Environment Variables

| Variable | Default | Purpose |
| :--- | :--- | :--- |
| `JWT_SECRET` | *(required, >= 16 bytes)* | HS256 signing key |
| `API_ADDR` | `:8080` | HTTP listen address |
| `APP_ENV` | `production` | `development` enables text Debug logs |
| `CORS_ORIGINS` | `http://localhost:3000` | Comma-separated exact-match allowed origins |
| `UPLOAD_DIR` | `uploads` | Isolated root directory for stored dish images |
| `MAX_UPLOAD_BYTES` | `5242880` (`5 MiB`) | Maximum multipart upload body size |

## Verify

```powershell
$env:JWT_SECRET = "dev-secret-change-me-32-characters"
go vet ./...
go test -v ./...
```
