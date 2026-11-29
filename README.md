# Addis Eats API — Day 58 (Validation & Error Handling)

Enforces request trust boundaries via `internal/validator` (normalise before validate, collect every field failure, structured `422` `{ "error": { "message": ..., "fields": ... } }`) and routes domain/store errors through a single `handleError` mapping function.

## Validation & Error Taxonomy

- **400 Bad Request**: Unreadable/malformed JSON, unknown fields, oversized body (`> 1 MiB`), or invalid query parameters.
- **422 Unprocessable Entity**: Valid JSON whose field values violate input rules (TeleBirr format `09`/`07` + 8 digits after normalising spaces/hyphens/`+251`, served Addis area, unique non-empty `dish_ids` up to 50, unknown dish id).
- **404 Not Found**: Unknown path or unknown/malformed ID.
- **409 Conflict**: Valid request that contradicts current domain state (illegal status transition).
- **500 Internal Server Error**: Unexpected failure (logged in full; generic summary returned).

Breaking change from Day 55/57: unknown dish ID and unserved delivery area on `POST /v1/orders` now return `422` with `error.fields` instead of `400`.
