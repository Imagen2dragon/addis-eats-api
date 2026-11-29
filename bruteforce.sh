#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "Sending 7 rapid wrong-password attempts to POST /v1/auth/login (limit: 5/min):"
for i in $(seq 1 7); do
  code=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST "$BASE_URL/v1/auth/login" \
    -H "Content-Type: application/json" \
    -H "X-Forwarded-For: 203.0.113.$i" \
    -d '{"phone":"0911223344","password":"wrong-password"}')
  echo "attempt $i -> HTTP $code"
done
