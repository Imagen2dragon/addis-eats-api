#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

check() {
  local label="$1"
  local expected="$2"
  shift 2
  local actual
  actual=$(curl -s -o /dev/null -w "%{http_code}" "$@")
  printf "%-32s got=%s expect=%s\n" "$label" "$actual" "$expected"
}

check "GET /menu" 200 "$BASE_URL/menu"
check "GET /menu/d2" 200 "$BASE_URL/menu/d2"
check "GET /menu/zzz" 404 "$BASE_URL/menu/zzz"
check "POST /menu" 405 -X POST "$BASE_URL/menu"
check "POST /orders (valid)" 201 -X POST "$BASE_URL/orders" -H "Content-Type: application/json" -d '{"area":"Bole","phone":"0911223344","dish_ids":["d1","d2","d4"]}'
check "POST /orders (bad JSON)" 400 -X POST "$BASE_URL/orders" -H "Content-Type: application/json" -d '{"area":"Bole","extra":1}'
check "POST /orders (unknown dish)" 400 -X POST "$BASE_URL/orders" -H "Content-Type: application/json" -d '{"area":"Bole","phone":"0911223344","dish_ids":["zzz"]}'
check "POST /orders (Ayat)" 400 -X POST "$BASE_URL/orders" -H "Content-Type: application/json" -d '{"area":"Ayat","phone":"0911223344","dish_ids":["d2"]}'
