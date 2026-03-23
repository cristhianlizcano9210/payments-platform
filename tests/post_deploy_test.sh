#!/usr/bin/env bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
PASS=0
FAIL=0

check() {
  local description="$1"
  local expected_status="$2"
  local expected_field="$3"
  local expected_value="$4"
  local payload="$5"

  http_code=$(curl -s -o /tmp/test_body.json -w "%{http_code}" -X POST "$API_URL/transfer" \
    -H "Content-Type: application/json" \
    -d "$payload")
  body=$(cat /tmp/test_body.json)
  actual_value=$(echo "$body" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('$expected_field',''))" 2>/dev/null || echo "")

  if [[ "$http_code" == "$expected_status" && "$actual_value" == "$expected_value" ]]; then
    echo "  PASS: $description"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: $description"
    echo "        Expected HTTP $expected_status with $expected_field=$expected_value"
    echo "        Got HTTP $http_code with body: $body"
    FAIL=$((FAIL + 1))
  fi
}

echo "=== Post-Deploy Integration Tests ==="
echo "Target: $API_URL"
echo ""

# Test 1: valid txhash + vendorA → success
check \
  "Valid txhash + vendorA returns success" \
  "200" "status" "success" \
  '{"amount":100,"vendor":"vendorA","txhash":"0xabc123"}'

# Test 2: valid txhash + vendorB → pending
check \
  "Valid txhash + vendorB returns pending" \
  "200" "status" "pending" \
  '{"amount":50,"vendor":"vendorB","txhash":"0xdef456"}'

# Test 3: invalid txhash → not found
check \
  "Invalid txhash returns not found" \
  "422" "error" "not found" \
  '{"amount":100,"vendor":"vendorA","txhash":"0xinvalid"}'

# Test 4: unknown vendor → error
check \
  "Unknown vendor returns error" \
  "400" "error" "vendor 'vendorZ' not found" \
  '{"amount":100,"vendor":"vendorZ","txhash":"0xabc123"}'

# Test 5: health check
health=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/health")
if [[ "$health" == "200" ]]; then
  echo "  PASS: Health check returns 200"
  PASS=$((PASS + 1))
else
  echo "  FAIL: Health check returned $health"
  FAIL=$((FAIL + 1))
fi

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="

if [[ $FAIL -gt 0 ]]; then
  exit 1
fi
