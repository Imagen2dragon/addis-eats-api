# Addis Eats API — Day 57 (REST API Design)

Versioned REST API (`/v1`) for Addis Eats using offset pagination, cache headers (`ETag` / `Cache-Control`), and `PATCH` partial state transitions.

## Architecture & Conventions

- **REST Maturity:** Level 2 (resources as plural nouns, HTTP methods and status codes carry semantics).
- **Versioning:** URL path prefix (`/v1/...`). Breaking change made today: `/menu` renamed to `/dishes` and prefixed with `/v1`.
- **Pagination:** Offset pagination (`page` and `limit`) chosen because the menu is small and restaurant dashboards require page numbers and total counts.
- **Money & Time:** All prices/totals are integers in `santim`; timestamps are Gregorian RFC 3339 (`+03:00` for Addis Ababa).

## Endpoints

### `GET /v1/health`
Liveness check.
- `200 OK` -> `{ "data": { "status": "ok" } }`

### `GET /v1/dishes`
Returns a paginated, filtered, sorted slice of dishes. Cacheable (`Cache-Control: public, max-age=60`, `ETag`).

| Param | Type | Default | Max | Notes |
| --- | --- | --- | --- | --- |
| `fasting` | `bool` | absent | — | `true` or `false` |
| `sort` | `enum` | `name` | — | `name`, `price`, `-price` |
| `page` | `int` | `1` | — | Must be `>= 1` |
| `limit` | `int` | `20` | `100` | Clamped to `100`; must be `>= 1` |

- `200 OK` -> `{ "data": [...], "meta": { "page", "limit", "total", "pages", "sort", "filters" } }`
- `304 Not Modified` -> When `If-None-Match` matches `ETag`
- `400 Bad Request` -> Unknown `sort`, invalid `fasting`, `page < 1`, or `limit < 1`

### `GET /v1/dishes/{id}`
Returns one dish. Cacheable (`Cache-Control: public, max-age=60`, `ETag`).
- `200 OK` -> `{ "data": { "id", "name", "price_santim", "is_fasting", "note?" } }`
- `304 Not Modified` -> When `If-None-Match` matches `ETag`
- `404 Not Found` -> Unknown or malformed dish id

### `POST /v1/orders`
Places a new order with server-computed totals in `santim`.
- Request body: `{ "area": "Bole", "phone": "0911223344", "dish_ids": ["d1", "d2"] }`
- `201 Created` (`Location: /v1/orders/{id}`) -> `{ "data": Order }`
- `400 Bad Request` -> Malformed JSON, unknown field, empty `dish_ids`, unknown dish id, or unserved area

### `GET /v1/orders/{id}`
Fetches a single order (`Cache-Control: no-store`).
- `200 OK` -> `{ "data": Order }`
- `404 Not Found` -> Unknown or malformed order id

### `PATCH /v1/orders/{id}`
Updates an order's lifecycle status (`placed` -> `accepted` -> `cooking` -> `on_the_way` -> `delivered`; `placed`/`accepted` -> `cancelled`).
- Request body: `{ "status": "accepted" }`
- `200 OK` -> `{ "data": Order }`
- `400 Bad Request` -> Malformed JSON, unknown status, or missing `status`
- `404 Not Found` -> Unknown or malformed order id
- `409 Conflict` -> Illegal status transition
