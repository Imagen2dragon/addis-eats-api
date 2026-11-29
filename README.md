# Addis Eats API (M4 Day 62)

Role-based access control (`requireRole`) and per-object authorization (BOLA defense) for `addis-eats-api`.

## Permission Matrix

| Route | Required Role | Object Ownership / Policy | Unauthorized / BOLA Status |
| :--- | :--- | :--- | :--- |
| `GET /v1/health`, `/swagger/` | Public | — | — |
| `POST /v1/auth/login`, `/refresh` | Public | Credential / refresh token check | `401` |
| `GET /v1/dishes`, `/{id}` | Public | — | `404` if missing |
| `POST /v1/dishes` | `restaurant` | Sets `restaurant_id = claims.Sub` | `401` / `403` |
| `PATCH /v1/dishes/{id}` | `restaurant` | `d.RestaurantID == claims.Sub` | `401` / `403` / `404` |
| `POST /v1/orders` | `customer` | Sets `user_id = claims.Sub` | `401` / `403` |
| `GET /v1/orders` | Any authed | Store `Filter` scoped to `claims.Sub` by role | `401` |
| `GET /v1/orders/{id}` | Any authed | Owner customer, assigned courier, or dish-owning restaurant | `401` / `404` (hides existence) |
| `PATCH /v1/orders/{id}` | Any authed | Customer (`cancelled` while `placed`); Restaurant (`accepted`/`cooking`/`cancelled`); Courier (`cooking`/`on_the_way`/`delivered`) | `404` wrong object, `403` wrong action, `409` illegal transition |

Returning `404` rather than `403` on non-owned object lookups prevents cross-tenant object ID enumeration (OWASP API1:2023 BOLA).

## Seeded Test Users

| Account | Role | Phone | Password |
| :--- | :--- | :--- | :--- |
| Almaz (`u-cust1`) | `customer` | `0911223344` | `almaz-pass-123` |
| Abebe (`u-cust2`) | `customer` | `0944556677` | `abebe-pass-123` |
| Dawit (`u-cour1`) | `courier` | `0922334455` | `dawit-pass-123` |
| Samuel (`u-cour2`) | `courier` | `0966778899` | `samuel-pass-123` |
| Kategna (`u-rest1`) | `restaurant` | `0933445566` | `kategna-pass-123` |
| Yod (`u-rest2`) | `restaurant` | `0955667788` | `yod-pass-123` |

## Verify

```powershell
$env:JWT_SECRET = "dev-secret-change-me-32-characters"
go vet ./...
go test -v ./...
```
