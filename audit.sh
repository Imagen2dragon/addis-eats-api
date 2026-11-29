#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "=== Audit 1: Unauthenticated protected call returns 401 ==="
curl -s -o /dev/null -w "status=%{http_code}\n" "$BASE_URL/v1/orders"

echo "=== Audit 2: Security headers and CORS rejection ==="
curl -sI -H "Origin: https://evil.example" "$BASE_URL/v1/health" | \
  grep -iE "x-content-type-options|x-frame-options|referrer-policy|access-control" || true

echo "=== Audit 3: Pagination limit clamped to 100 ==="
curl -sS "$BASE_URL/v1/dishes?limit=500" | python -c 'import sys,json; print("meta.limit =", json.load(sys.stdin)["meta"]["limit"])'

echo "=== Audit 4: Login mass assignment rejected (unknown field -> 400) ==="
curl -s -o /dev/null -w "status=%{http_code}\n" \
  -X POST "$BASE_URL/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"phone":"0911223344","password":"almaz-pass-123","role":"restaurant"}'
