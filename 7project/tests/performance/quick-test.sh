#!/bin/bash

# Quick Performance Test
# Usage: ./quick-test.sh

BASE_URL=${1:-"http://localhost:8080"}
UPLOAD_URL=${2:-"http://localhost:8081"}

echo "🚀 Quick Test"
echo "============="
echo ""

# Quick health check
echo "Checking services..."
curl -sf "$BASE_URL/api/v1/auth/healthz" > /dev/null && echo "✓ Auth" || { echo "✗ Auth not running"; exit 1; }
curl -sf "$UPLOAD_URL/health" > /dev/null && echo "✓ Upload" || { echo "✗ Upload not running"; exit 1; }

echo ""
echo "Running 30-second test..."
k6 run --vus 5 --duration 30s -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" smoke-test.js
