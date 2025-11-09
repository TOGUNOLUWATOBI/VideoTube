#!/bin/bash
# Install cert-manager and configure Let's Encrypt for automatic SSL certificates

set -e

echo "🔐 Installing cert-manager for automatic SSL certificates"
echo "=========================================================="
echo ""

# Install cert-manager using kubectl
echo "📦 Installing cert-manager..."
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.3/cert-manager.yaml

echo ""
echo "⏳ Waiting for cert-manager to be ready..."
kubectl wait --for=condition=ready pod -l app.kubernetes.io/instance=cert-manager -n cert-manager --timeout=180s

echo ""
echo "✅ cert-manager installed successfully!"
echo ""
echo "📝 Next step: Create Let's Encrypt ClusterIssuer"
echo "   Run: kubectl apply -f letsencrypt-issuer.yaml"

