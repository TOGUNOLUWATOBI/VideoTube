# Kubernetes Deployment Files

This directory contains all Kubernetes deployment configurations and related resources for the VideoTube application.

## 📁 Directory Contents

### Service Deployments
- `auth-service-deployment.yaml` - Authentication service deployment and service
- `upload-service-deployment.yaml` - Video upload service deployment and service
- `comment-service-deployment.yaml` - Comment service deployment and service
- `frontend-deployment.yaml` - Frontend application deployment and service

### Ingress & Networking
- `ingress.yaml` - Main ingress configuration for routing traffic
- `ingress-setup.yaml` - Alternative ingress setup
- `ingress-traefik.yaml` - Traefik-specific ingress configuration

### SSL/TLS Certificates
- `certificate.yaml` - Certificate resource for SSL/TLS
- `letsencrypt-issuer.yaml` - Let's Encrypt certificate issuer configuration
- `install-cert-manager.sh` - Script to install cert-manager

### Monitoring
- `monitoring-stack.yaml` - Prometheus and Grafana monitoring stack
- `monitoring-stack-fixed.yaml` - Fixed version of monitoring stack

### Configuration Files
- `kubeconfig-k3s.yaml` - Kubeconfig for K3s cluster access
- `k3s-videotube-sa-key.json` - Service account key for K3s
- `github-actions-key.json` - GitHub Actions service account key

## 🚀 Deployment Instructions

### Prerequisites
1. Kubernetes cluster (K3s, GKE, or similar)
2. kubectl installed and configured
3. Access to the cluster (kubeconfig)
4. Docker images built and pushed to registry

### Manual Deployment

#### 1. Create Namespace
```bash
kubectl create namespace videotube
```

#### 2. Deploy Services
```bash
# Deploy all services
kubectl apply -f deployment/auth-service-deployment.yaml
kubectl apply -f deployment/upload-service-deployment.yaml
kubectl apply -f deployment/comment-service-deployment.yaml
kubectl apply -f deployment/frontend-deployment.yaml
```

#### 3. Deploy Ingress
```bash
# Install cert-manager first (for SSL)
./deployment/install-cert-manager.sh

# Apply certificate issuer
kubectl apply -f deployment/letsencrypt-issuer.yaml

# Apply ingress
kubectl apply -f deployment/ingress.yaml
```

#### 4. Deploy Monitoring (Optional)
```bash
kubectl apply -f deployment/monitoring-stack-fixed.yaml
```

### Automated Deployment

The GitHub Actions workflow `.github/workflows/k8s-deploy.yml` automatically deploys to Kubernetes on push to `main` or `production` branches.

**Workflow triggers:**
- Push to `main` or `production` branch
- Manual trigger via GitHub Actions UI

**What it does:**
1. Builds and pushes Docker images to Docker Hub
2. Deploys all services to Kubernetes cluster
3. Updates deployments with new image versions
4. Performs health checks
5. Provides deployment summary

## 🔍 Verify Deployment

```bash
# Check all resources
kubectl get all -n videotube

# Check pod status
kubectl get pods -n videotube

# Check services
kubectl get svc -n videotube

# Check ingress
kubectl get ingress -n videotube

# View logs
kubectl logs -f deployment/auth-service -n videotube
kubectl logs -f deployment/upload-service -n videotube
kubectl logs -f deployment/comment-service -n videotube
kubectl logs -f deployment/frontend -n videotube
```

## 🛠️ Troubleshooting

### Pods not starting
```bash
# Describe pod to see events
kubectl describe pod <pod-name> -n videotube

# Check logs
kubectl logs <pod-name> -n videotube
```

### Service not reachable
```bash
# Check service endpoints
kubectl get endpoints -n videotube

# Check if pods are ready
kubectl get pods -n videotube
```

### Ingress issues
```bash
# Check ingress status
kubectl describe ingress videotube-ingress -n videotube

# Check ingress controller logs
kubectl logs -n kube-system -l app.kubernetes.io/name=traefik
```

## 🔄 Update Deployment

### Update single service
```bash
# Update image
kubectl set image deployment/auth-service \
  auth-service=dockerhub-username/videotube-auth:v1.2.3 \
  -n videotube

# Check rollout status
kubectl rollout status deployment/auth-service -n videotube
```

### Rollback deployment
```bash
# Rollback to previous version
kubectl rollout undo deployment/auth-service -n videotube

# Rollback to specific revision
kubectl rollout undo deployment/auth-service --to-revision=2 -n videotube
```

## 📊 Monitoring Access

After deploying the monitoring stack:

```bash
# Get Grafana URL
kubectl get ingress -n videotube

# Port-forward to access locally
kubectl port-forward -n videotube svc/grafana 3000:3000
```

Default Grafana credentials:
- Username: `admin`
- Password: Check deployment or secret

### Import Grafana Dashboards

Two pre-configured dashboards are available for VideoTube monitoring:

1. **Import via Grafana UI:**
   ```bash
   # Access Grafana at http://localhost:3000 (after port-forward)
   # Navigate to: Dashboards > Import
   # Upload the JSON files from deployment/ folder:
   #   - grafana-dashboard-videotube.json
   #   - grafana-videotube-dashboard.json
   ```

2. **Import via ConfigMap (automated):**
   ```bash
   # Create ConfigMap with dashboard
   kubectl create configmap grafana-dashboard-videotube \
     --from-file=deployment/grafana-dashboard-videotube.json \
     -n videotube
   
   # Add label for Grafana to auto-discover
   kubectl label configmap grafana-dashboard-videotube \
     grafana_dashboard=1 -n videotube
   ```

The dashboards include metrics for:
- Service health and availability
- Request rates and response times
- Error rates and status codes
- Resource usage (CPU, memory)
- Database connection pools
- Upload/download statistics

## 🗑️ Cleanup

```bash
# Delete all resources
kubectl delete -f deployment/

# Delete namespace (removes everything)
kubectl delete namespace videotube
```

## 📝 Notes

- All deployments use the `videotube` namespace
- Images are pulled from Docker Hub
- GCP credentials are mounted as secrets
- Health checks are configured on `/healthz` endpoints
- Services use ClusterIP and are exposed via Ingress

## 🔗 Related Documentation

- [Main Project README](../README.md)
- [Testing Guide](../TESTING.md)
- [GitHub Workflow](../../.github/workflows/k8s-deploy.yml)
