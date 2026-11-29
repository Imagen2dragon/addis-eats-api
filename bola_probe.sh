#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

login() {
  local phone="$1"
  local password="$2"
  curl -sS -X POST "$BASE_URL/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"phone\":\"$phone\",\"password\":\"$password\"}" | \
    python -c 'import sys,json; print(json.load(sys.stdin)["data"]["access_token"])'
}

ALMAZ_TOK="$(login 0911223344 almaz-pass-123)"
ABEBE_TOK="$(login 0944556677 abebe-pass-123)"
KATEGNA_TOK="$(login 0933445566 kategna-pass-123)"
YOD_TOK="$(login 0955667788 yod-pass-123)"

echo "1. Customer attempting POST /v1/dishes (expect 403):"
curl -s -o /dev/null -w "status=%{http_code}\n" \
  -X POST "$BASE_URL/v1/dishes" \
  -H "Authorization: Bearer $ALMAZ_TOK" \
  -H "Content-Type: application/json" \
  -d '{"name":"Forbidden","price_santim":5000,"is_fasting":true}'

echo "2. Almaz places order:"
ORDER_JSON=$(curl -sS -X POST "$BASE_URL/v1/orders" \
  -H "Authorization: Bearer $ALMAZ_TOK" \
  -H "Content-Type: application/json" \
  -d '{"area":"Bole","dish_ids":["d1"]}')
ORDER_ID=$(printf '%s' "$ORDER_JSON" | python -c 'import sys,json; print(json.load(sys.stdin)["data"]["id"])')
echo "created order=$ORDER_ID"

echo "3. Abebe reading Almaz's order (expect 404 BOLA protection):"
curl -s -o /dev/null -w "status=%{http_code}\n" \
  -H "Authorization: Bearer $ABEBE_TOK" \
  "$BASE_URL/v1/orders/$ORDER_ID"

echo "4. Missing order (expect identical 404):"
curl -s -o /dev/null -w "status=%{http_code}\n" \
  -H "Authorization: Bearer $ABEBE_TOK" \
  "$BASE_URL/v1/orders/o-00000000"

echo "5. Yod (wrong restaurant) updating Kategna dish d1 (expect 404):"
curl -s -o /dev/null -w "status=%{http_code}\n" \
  -X PATCH "$BASE_URL/v1/dishes/d1" \
  -H "Authorization: Bearer $YOD_TOK" \
  -H "Content-Type: application/json" \
  -d '{"price_santim":19000}'

echo "6. Kategna accepts order $ORDER_ID (expect 200):"
curl -s -o /dev/null -w "status=%{http_code}\n" \
  -X PATCH "$BASE_URL/v1/orders/$ORDER_ID" \
  -H "Authorization: Bearer $KATEGNA_TOK" \
  -H "Content-Type: application/json" \
  -d '{"status":"accepted","courier_id":"u-cour1"}'
