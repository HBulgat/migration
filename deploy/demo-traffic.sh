#!/usr/bin/env bash
set -euo pipefail

SERVER_URL="${MIGRATION_SERVER_URL:-http://127.0.0.1:8080}"
DEMO_URL="${DEMO_ORDER_URL:-http://127.0.0.1:9001}"
DEMO_JAVA_URL="${DEMO_JAVA_URL:-http://127.0.0.1:9002}"
USERNAME="${MIGRATION_AUTH_USERNAME:-admin}"
PASSWORD="${MIGRATION_AUTH_PASSWORD:-admin123}"

echo "=== 1. Logging in to migration-server (${SERVER_URL}) via Challenge-Response ==="
CHALLENGE_RESP=$(curl -sS "${SERVER_URL}/api/v1/auth/challenge")
NONCE=$(echo "$CHALLENGE_RESP" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('data',{}).get('nonce',''))")
if [ -z "$NONCE" ]; then
  echo "Failed to fetch challenge: $CHALLENGE_RESP"
  exit 1
fi

PASSWORD_HASH=$(python3 -c "
import hashlib, sys
u, p, n = sys.argv[1], sys.argv[2], sys.argv[3]
h1 = hashlib.sha256(f'{u}:{p}'.encode()).hexdigest()
print(hashlib.sha256(f'{h1}:{n}'.encode()).hexdigest())
" "${USERNAME}" "${PASSWORD}" "${NONCE}")

LOGIN_RESP=$(curl -sS -X POST "${SERVER_URL}/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"${USERNAME}\",\"nonce\":\"${NONCE}\",\"password_hash\":\"${PASSWORD_HASH}\"}")

TOKEN=$(echo "$LOGIN_RESP" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('data',{}).get('token',''))")
if [ -z "$TOKEN" ]; then
  echo "Login failed: $LOGIN_RESP"
  exit 1
fi
echo "Logged in successfully."

api_post() {
  local path="$1"
  local body="$2"
  curl -sS -X POST "${SERVER_URL}${path}" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer ${TOKEN}" \
    -d "${body}" > /dev/null
}

echo "=== 2. Seeding migration tasks ==="
# Task 1: order-detail-query -> status 2 (VALIDATION_GRAY)
api_post "/api/v1/migration_task/create" '{"migration_key":"order-detail-query","status":2,"description":"电商订单详情聚合接口迁移（含排序、浮点容差、CEL规则、异常降级）"}'
api_post "/api/v1/migration_task/update_status" '{"migration_key":"order-detail-query","status":2}'

# Task 2: user-profile-query -> status 4 (GO_LIVE_GRAY)
api_post "/api/v1/migration_task/create" '{"migration_key":"user-profile-query","status":4,"description":"用户资料查询接口灰度切流（按 region 表达式灰度）"}'
api_post "/api/v1/migration_task/update_status" '{"migration_key":"user-profile-query","status":4}'

# Task 3: inventory-check-query -> status 5 (GO_LIVE_ALL)
api_post "/api/v1/migration_task/create" '{"migration_key":"inventory-check-query","status":5,"description":"库存校验接口全量切流验证"}'

echo "=== 3. Seeding gray rules ==="
api_post "/api/v1/gray_rule/create" '{"rule_id":"gr-order-pct","migration_key":"order-detail-query","rule_type":"PERCENTAGE","rule_value":"60","enable":true}'
api_post "/api/v1/gray_rule/create" '{"rule_id":"gr-order-white","migration_key":"order-detail-query","rule_type":"WHITELIST","rule_value":"[\"u_vip_1\",\"u_vip_2\",\"u_err_1\"]","enable":true}'
api_post "/api/v1/gray_rule/create" '{"rule_id":"gr-order-black","migration_key":"order-detail-query","rule_type":"BLACKLIST","rule_value":"[\"u_blocked\"]","enable":true}'
api_post "/api/v1/gray_rule/create" '{"rule_id":"gr-profile-expr","migration_key":"user-profile-query","rule_type":"EXPRESSION","rule_value":"region == '\''cn'\''","enable":true}'

echo "=== 4. Seeding diff rules (IGNORE + SORT + TOLERANCE + CEL SCRIPT) ==="
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-order-meta","migration_key":"order-detail-query","rule_type":"IGNORE","field_path":"$.meta.*","rule_value":"","enable":true,"weight":100}'
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-order-sort","migration_key":"order-detail-query","rule_type":"SORT","field_path":"$.items","rule_value":"sku_id","enable":true,"weight":90}'
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-order-tol","migration_key":"order-detail-query","rule_type":"TOLERANCE","field_path":"$.pricing.payable","rule_value":"0.01","enable":true,"weight":80}'
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-order-cel","migration_key":"order-detail-query","rule_type":"SCRIPT","field_path":"*","rule_value":"!(diffType == '\''ADD'\'' && fieldPath == '\''logistics.warehouse_code'\'')","enable":true,"weight":70}'
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-profile-ts","migration_key":"user-profile-query","rule_type":"IGNORE","field_path":"$.timestamp","rule_value":"","enable":true,"weight":100}'
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-inv-meta","migration_key":"inventory-check-query","rule_type":"IGNORE","field_path":"$.meta.*","rule_value":"","enable":true,"weight":100}'
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-inv-sort","migration_key":"inventory-check-query","rule_type":"SORT","field_path":"$.warehouses","rule_value":"warehouseCode","enable":true,"weight":90}'
api_post "/api/v1/diff_rule/create" '{"rule_id":"dr-inv-tol","migration_key":"inventory-check-query","rule_type":"TOLERANCE","field_path":"$.unitCost","rule_value":"0.01","enable":true,"weight":80}'

echo "=== 5. Seeding sample alert template & rule ==="
api_post "/api/v1/alert-templates/create" '{"template_key":"feishu-order-alert","name":"订单迁移飞书告警","channel":"FEISHU","template":"{\"msg_type\":\"text\",\"content\":{\"text\":\"[迁移告警] ${migrationKey}\\n差异数: ${diffItemCount}\\n${diffDetails}\"}}"}'
api_post "/api/v1/alert-rules/create" '{"rule_id":"ar-order-feishu","migration_key":"order-detail-query","name":"订单详情差异告警","enable":false,"channel":"FEISHU","template_key":"feishu-order-alert","receivers":["https://open.feishu.cn/open-apis/bot/v2/hook/demo-placeholder"]}'

echo "=== 6. Replaying diverse traffic to ${DEMO_URL} ==="
# A) Normal VIP & percentage users (after IGNORE+SORT+TOLERANCE+CEL -> 0 diff!)
for i in 1 2 3 4 5 6 7 8; do
  curl -sS "${DEMO_URL}/api/v1/order/detail?order_id=900719925474099${i}&user_id=u_vip_1&region=cn&vip=true" > /dev/null
done

# B) Blacklisted user (vetoed -> OLD only, no diff)
for i in 1 2 3; do
  curl -sS "${DEMO_URL}/api/v1/order/detail?order_id=900719925474090${i}&user_id=u_blocked&region=cn" > /dev/null
done

# C) Pricing bug orders (order_id ending in 9 -> real diff on pricing.payable & pricing.discount)
for i in 1 2 3 4 5; do
  curl -sS "${DEMO_URL}/api/v1/order/detail?order_id=90071992547400${i}9&user_id=u_vip_2&region=cn&vip=true" > /dev/null
done

# D) Overseas region orders (real diff on shipping, payable, eta_days)
for i in 1 2 3 4; do
  curl -sS "${DEMO_URL}/api/v1/order/detail?order_id=900719925474010${i}&user_id=u_vip_1&region=overseas" > /dev/null
done

# E) New-service failure user (triggers error capture in diff record)
for i in 1 2; do
  curl -sS "${DEMO_URL}/api/v1/order/detail?order_id=900719925474020${i}&user_id=u_err_1&region=cn" > /dev/null
done

# F) User profile traffic (cn hits GO_LIVE_GRAY -> new only; us misses -> old + async diff with level diff)
for i in 1 2 3 4 5; do
  curl -sS "${DEMO_URL}/api/v1/user/profile?user_id=u_cn_${i}&region=cn" > /dev/null
  curl -sS "${DEMO_URL}/api/v1/user/profile?user_id=u_us_${i}&region=us" > /dev/null
done

# G) Java demo traffic (inventory-check-query on :9002, stage 5 GO_LIVE_ALL)
if curl -sS "${DEMO_JAVA_URL}/api/v1/inventory/check?sku_id=1001&user_id=u_vip_1" > /dev/null 2>&1; then
  echo "=== Replaying Java demo traffic to ${DEMO_JAVA_URL} ==="
  for sku in 1001 1002 1003; do
    curl -sS "${DEMO_JAVA_URL}/api/v1/inventory/check?sku_id=${sku}&user_id=u_vip_1&region=cn" > /dev/null
  done
  # sku 1004 has intentional stock mismatch -> real diff
  for i in 1 2; do
    curl -sS "${DEMO_JAVA_URL}/api/v1/inventory/check?sku_id=1004&user_id=u_vip_2&region=cn" > /dev/null
  done
  # u_err_1 triggers new service failure -> reuses async old call fallback + records diff
  curl -sS "${DEMO_JAVA_URL}/api/v1/inventory/check?sku_id=1001&user_id=u_err_1&region=cn" > /dev/null
fi

sleep 1
echo "=== 7. Checking Diff statistics ==="
curl -sS "${SERVER_URL}/api/v1/diff_record/statistics?migration_key=order-detail-query" \
  -H "Authorization: Bearer ${TOKEN}"
echo ""
echo "✅ Traffic replay complete! Open the Admin UI to inspect tasks, rules, diff records, and dashboard."
