#!/bin/bash

# Simple Performance Test Runner
# Usage: ./run-tests.sh [test-type]

set -e

BASE_URL=${BASE_URL:-"http://localhost:8080"}
UPLOAD_URL=${UPLOAD_URL:-"http://localhost:8081"}

echo "🚀 VideoTube Performance Testing"
echo "================================="
echo ""

# Check if services are running
echo "Checking services..."
if curl -s -f "$BASE_URL/api/v1/auth/healthz" > /dev/null 2>&1; then
    echo "✓ Auth service is running"
else
    echo "✗ Auth service not responding at $BASE_URL"
    echo "  Start it with: cd services/auth-service && docker-compose up -d"
    exit 1
fi

if curl -s -f "$UPLOAD_URL/health" > /dev/null 2>&1; then
    echo "✓ Upload service is running"
else
    echo "✗ Upload service not responding at $UPLOAD_URL"
    echo "  Start it with: cd services/upload-service && docker-compose up -d"
    exit 1
fi

echo ""

# Parse test type
TEST_TYPE=${1:-smoke}

case $TEST_TYPE in
    smoke)
        echo "Running smoke test (1 min)..."
        k6 run -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" smoke-test.js
        ;;
    load)
        echo "Running load test (3.5 min)..."
        k6 run -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" load-test.js
        ;;
    spike)
        echo "Running spike test (2 min)..."
        k6 run -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" spike-test.js
        ;;
    stress)
        echo "Running stress test (15 min)..."
        k6 run -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" stress-test.js
        ;;
    soak)
        echo "Running soak test (40 min)..."
        k6 run -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" soak-test.js
        ;;
    all)
        echo "Running all tests..."
        k6 run -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" smoke-test.js
        echo ""
        k6 run -e BASE_URL="$BASE_URL" -e UPLOAD_URL="$UPLOAD_URL" load-test.js
        ;;
    *)
        echo "Unknown test: $TEST_TYPE"
        echo ""
        echo "Usage: $0 [test-type]"
        echo ""
        echo "Available tests:"
        echo "  smoke   - Quick validation (1 min)"
        echo "  load    - Normal traffic (3.5 min)"
        echo "  spike   - Traffic burst (2 min)"
        echo "  stress  - Find limits (15 min)"
        echo "  soak    - Long test (40 min)"
        echo "  all     - Run smoke + load"
        exit 1
        ;;
esac

echo ""
echo "✓ Test complete!"
