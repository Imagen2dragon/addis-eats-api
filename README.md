# Addis Eats API — Day 55 (Building the First API)

First working slice of the Addis Eats backend API in Go.

> **Note:** Orders and menu items are stored in memory only; all created orders are lost when the process restarts until persistent storage is wired in Module 5.

## Endpoints

| Method | Path | Purpose | Success |
| --- | --- | --- | --- |
| `GET` | `/health` | Liveness check | `200` |
| `GET` | `/menu` | List all dishes | `200` |
| `GET` | `/menu/{id}` | Fetch one dish | `200` |
| `POST` | `/orders` | Place an order and compute totals in santim | `201` |

## Run & Verify

```bash
go run -race ./cmd/api
# In another terminal:
bash verify.sh
```
