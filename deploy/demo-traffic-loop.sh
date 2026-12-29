#!/usr/bin/env bash
set -euo pipefail

DEMO_GO_URL="${DEMO_GO_URL:-http://127.0.0.1:9001}"
DEMO_JAVA_URL="${DEMO_JAVA_URL:-http://127.0.0.1:9002}"
INTERVAL="${TRAFFIC_INTERVAL_SEC:-2}"

echo "🚀 Continuous traffic generator started (Go=${DEMO_GO_URL}, Java=${DEMO_JAVA_URL}, interval=${INTERVAL}s)"

round=0
while true; do
  round=$((round + 1))

  # 1) Go: order-detail-query (varying ratio of clean vs pricing-bug vs overseas vs error)
  clean_n=$((2 + RANDOM % 5))
  for ((i=0; i<clean_n; i++)); do
    suffix=$((1 + RANDOM % 8))
    curl -sS "${DEMO_GO_URL}/api/v1/order/detail?order_id=900719925474099${suffix}&user_id=u_vip_1&region=cn&vip=true" > /dev/null || true
  done

  if (( RANDOM % 100 < 55 )); then
    curl -sS "${DEMO_GO_URL}/api/v1/order/detail?order_id=9007199254740019&user_id=u_vip_2&region=cn&vip=true" > /dev/null || true
  fi
  if (( RANDOM % 100 < 35 )); then
    curl -sS "${DEMO_GO_URL}/api/v1/order/detail?order_id=9007199254740101&user_id=u_vip_1&region=overseas" > /dev/null || true
  fi
  if (( RANDOM % 100 < 15 )); then
    curl -sS "${DEMO_GO_URL}/api/v1/order/detail?order_id=9007199254740201&user_id=u_err_1&region=cn" > /dev/null || true
  fi

  # 2) Go: user-profile-query
  if (( RANDOM % 100 < 60 )); then
    curl -sS "${DEMO_GO_URL}/api/v1/user/profile?user_id=u_us_${round}&region=us" > /dev/null || true
  else
    curl -sS "${DEMO_GO_URL}/api/v1/user/profile?user_id=u_cn_${round}&region=cn" > /dev/null || true
  fi

  # 3) Java: inventory-check-query (varying clean SKUs 1001-1003 vs diff SKU 1004)
  java_clean=$((2 + RANDOM % 4))
  for ((i=0; i<java_clean; i++)); do
    sku=$((1001 + RANDOM % 3))
    curl -sS "${DEMO_JAVA_URL}/api/v1/inventory/check?sku_id=${sku}&user_id=u_vip_1&region=cn" > /dev/null || true
  done
  if (( RANDOM % 100 < 45 )); then
    curl -sS "${DEMO_JAVA_URL}/api/v1/inventory/check?sku_id=1004&user_id=u_vip_2&region=cn" > /dev/null || true
  fi
  if (( RANDOM % 100 < 15 )); then
    curl -sS "${DEMO_JAVA_URL}/api/v1/inventory/check?sku_id=1001&user_id=u_err_1&region=cn" > /dev/null || true
  fi

  if (( round % 5 == 0 )); then
    echo "[traffic-loop] completed round ${round} at $(date '+%H:%M:%S')"
  fi

  sleep "${INTERVAL}"
done
