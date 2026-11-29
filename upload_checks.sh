#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

REST_TOK=$(curl -sS -X POST "$BASE_URL/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"phone":"0933445566","password":"kategna-pass-123"}' | \
  python -c 'import sys,json; print(json.load(sys.stdin)["data"]["access_token"])')

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

printf '<html><script>alert(1)</script></html>' > "$TMP_DIR/evil.png"
echo "1. Upload HTML disguised as .png (expect 422):"
curl -s -o /dev/null -w "status=%{http_code}\n" \
  -H "Authorization: Bearer $REST_TOK" \
  -F "image=@$TMP_DIR/evil.png" \
  "$BASE_URL/v1/dishes/d1/image"

# Tiny 1x1 PNG
printf '\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde\x00\x00\x00\x0cIDATx\x9cc`\x00\x00\x00\x02\x00\x01\xe2!\xbc3\x00\x00\x00\x00IEND\xaeB`\x82' > "$TMP_DIR/ok.png"
echo "2. Upload valid 1x1 PNG to /v1/dishes/d1/image (expect 200):"
curl -sS -H "Authorization: Bearer $REST_TOK" \
  -F "image=@$TMP_DIR/ok.png" \
  "$BASE_URL/v1/dishes/d1/image"

echo ""
echo "3. Fetch dish image headers (expect Content-Type: image/png and X-Content-Type-Options: nosniff):"
curl -sI "$BASE_URL/v1/dishes/d1/image"
