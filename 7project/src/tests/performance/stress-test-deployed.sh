#!/bin/bash

# Stress Test for Deployed Application
# Usage: ./stress-test-deployed.sh <your-domain>

set -e

# Check if domain provided
if [ -z "$1" ]; then
    echo "❌ Error: Domain not provided"
    echo ""
    echo "Usage: $0 <domain>"
    echo "Example: $0 videotube.example.com"
    echo "Example: $0 https://api.videotube.com"
    exit 1
fi

DOMAIN=$1

# Add https:// if not present
if [[ ! "$DOMAIN" =~ ^https?:// ]]; then
    BASE_URL="https://$DOMAIN"
else
    BASE_URL="$DOMAIN"
fi

echo "🚀 Stress Testing Deployed Application"
echo "======================================="
echo ""
echo "Target: $BASE_URL"
echo ""

# Verify service is reachable
echo "Checking service health..."
if curl -sf "$BASE_URL/api/v1/auth/healthz" > /dev/null 2>&1; then
    echo "✓ Service is reachable"
else
    echo "✗ Cannot reach service at $BASE_URL"
    echo ""
    echo "Troubleshooting:"
    echo "  1. Check if the URL is correct"
    echo "  2. Verify kubectl access: kubectl get pods"
    echo "  3. Check ingress: kubectl get ingress"
    echo "  4. Check service: kubectl get svc"
    exit 1
fi

echo ""
echo "📊 Starting stress test..."
echo "Duration: ~15 minutes"
echo "Max load: 150 concurrent users"
echo ""
echo "Press Ctrl+C to stop at any time"
echo ""
sleep 2

# Run the stress test
k6 run -e BASE_URL="$BASE_URL" stress-test-deployed.js

echo ""
echo "✓ Stress test complete!"
echo ""
echo "To monitor your pods during testing:"
echo "  kubectl get pods -w"
echo "  kubectl top pods"
echo ""
echo "To check logs:"
echo "  kubectl logs -l app=auth-service --tail=100"

