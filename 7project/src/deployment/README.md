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
- `grafana-dashboard-videotube.json` - Grafana dashboard configuration for VideoTube metrics
- `grafana-videotube-dashboard.json` - Alternative Grafana dashboard configuration

### Cluster Setup Scripts
- `setup-k8s-cluster.sh` - Automated script to create a 3-node Kubernetes cluster on GCP
- `cleanup-k8s-cluster.sh` - Script to delete the cluster and all resources
- `setup-secrets.sh` - Interactive script to configure GitHub secrets for CI/CD

### Configuration Files
- `kubeconfig-k3s.yaml` - Kubeconfig for K3s cluster access
- `k3s-videotube-sa-key.json` - Service account key for K3s
- `github-actions-key.json` - GitHub Actions service account key

## 🏗️ Setting Up the Kubernetes Cluster

### Automated Cluster Creation

We provide an automated script to create a production-ready Kubernetes cluster on Google Cloud Platform:

**Cluster Architecture:**
- 1 Control Plane Node (Master)
- 2 Worker Nodes
- Each node: e2-medium (2 vCPU, 4GB RAM, 50GB disk)
- Kubernetes v1.28
- Flannel CNI for pod networking
- Custom VPC with isolated subnet

#### Prerequisites for Cluster Setup

1. Google Cloud SDK installed and configured
2. Authenticated with GCP: `gcloud auth login`
3. GCP project with billing enabled
4. Appropriate IAM permissions (Compute Admin, Network Admin)

#### Create the Cluster

```bash
# Navigate to the deployment directory
cd 7project/deployment

# Run the setup script
./setup-k8s-cluster.sh

# The script will:
# ✅ Create VPC network and subnet
# ✅ Configure firewall rules
# ✅ Create 3 VM instances
# ✅ Install Docker, kubeadm, kubelet on all nodes
# ✅ Initialize the control plane
# ✅ Join worker nodes to the cluster
# ✅ Install Flannel CNI
# ✅ Download kubeconfig to your local machine

# This takes approximately 10-15 minutes
```

#### Use the Cluster

After setup completes:

```bash
# Set the kubeconfig
export KUBECONFIG=~/.kube/config-videotube-k8s

# Verify cluster is running
kubectl get nodes

# Expected output:
# NAME                          STATUS   ROLES           AGE   VERSION
# videotube-k8s-control-plane   Ready    control-plane   5m    v1.28.x
# videotube-k8s-worker-1        Ready    <none>          3m    v1.28.x
# videotube-k8s-worker-2        Ready    <none>          3m    v1.28.x

# Check system pods
kubectl get pods -n kube-system
```

#### Customize Cluster Configuration

You can customize the cluster by setting environment variables before running the script:

```bash
# Custom project and region
export GCP_PROJECT_ID="your-project-id"
export GCP_REGION="europe-west1"
export GCP_ZONE="europe-west1-b"

# Custom cluster name
export CLUSTER_NAME="my-custom-cluster"

# Run setup with custom configuration
./setup-k8s-cluster.sh
```

#### Delete the Cluster

When you no longer need the cluster:

```bash
# Run the cleanup script
./cleanup-k8s-cluster.sh

# Confirm deletion when prompted
# This will remove:
# - All 3 VM instances
# - VPC network and subnet
# - Firewall rules
# - Local kubeconfig files
```

## 🔐 Setting Up GitHub Secrets

### Automated Secrets Configuration

Before using the CI/CD pipeline, you need to configure GitHub secrets. We provide an interactive script that makes this easy:

**Required Secrets:**
- `DOCKER_USERNAME` - Docker Hub username for image registry
- `DOCKER_PASSWORD` - Docker Hub password or access token
- `GCP_SERVICE_ACCOUNT_KEY` - GCP service account JSON key for cloud services
- `KUBECONFIG` - Base64-encoded Kubernetes configuration for deployment

#### Prerequisites for Secrets Setup

1. GitHub CLI (`gh`) installed and authenticated
   ```bash
   # Install GitHub CLI
   # macOS: brew install gh
   # Linux: See https://cli.github.com/
   
   # Authenticate
   gh auth login
   ```

2. Google Cloud SDK (optional, for GCP features)
   ```bash
   gcloud auth login
   ```

3. Docker Hub account with access token

#### Run the Interactive Setup Script

```bash
# Navigate to the deployment directory
cd 7project/deployment

# Run the secrets setup script
./setup-secrets.sh

# The script will:
# ✅ Check prerequisites (gh, gcloud, kubectl, base64)
# ✅ Verify GitHub repository access
# ✅ Guide you through setting up each secret
# ✅ Fetch existing GCP service accounts or create new ones
# ✅ Configure kubeconfig from your cluster
# ✅ Display summary of configured secrets
```

#### What the Script Does

**1. Docker Hub Credentials:**
- Prompts for your Docker Hub username
- Asks for password or access token (recommended)
- Sets `DOCKER_USERNAME` and `DOCKER_PASSWORD` secrets

**2. GCP Service Account:**
Offers three options:
- **Fetch existing**: Lists your GCP service accounts and downloads a new key
- **Create new**: Creates a service account with necessary roles (Storage Admin, Transcoder Admin, Secret Manager)
- **Provide file**: Use an existing service account key file

**3. Kubernetes Config:**
Offers four options:
- **Current context**: Uses your active kubectl context
- **Cluster setup**: Uses kubeconfig from `setup-k8s-cluster.sh`
- **Provide file**: Use a custom kubeconfig file
- **Skip**: Configure later manually

#### Manual Secrets Setup

If you prefer to set secrets manually:

```bash
# Set Docker Hub credentials
gh secret set DOCKER_USERNAME -R dat515-2025/Group-20
gh secret set DOCKER_PASSWORD -R dat515-2025/Group-20

# Set GCP service account key
gh secret set GCP_SERVICE_ACCOUNT_KEY -R dat515-2025/Group-20 < path/to/key.json

# Set Kubeconfig (base64 encoded)
cat ~/.kube/config | base64 | gh secret set KUBECONFIG -R dat515-2025/Group-20
```

#### Verify Secrets

After setup, verify your secrets are configured:

```bash
# List all secrets
gh secret list -R dat515-2025/Group-20

# Expected output:
# DOCKER_PASSWORD    Updated 2025-11-09
# DOCKER_USERNAME    Updated 2025-11-09
# GCP_SERVICE_ACCOUNT_KEY    Updated 2025-11-09
# KUBECONFIG    Updated 2025-11-09
```

Or check in GitHub UI:
- Go to: `https://github.com/dat515-2025/Group-20/settings/secrets/actions`

## 🚀 Deployment Instructions

### Prerequisites
1. Kubernetes cluster running (created with script above or existing cluster)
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
kubectl apply -f auth-service-deployment.yaml
kubectl apply -f upload-service-deployment.yaml
kubectl apply -f comment-service-deployment.yaml
kubectl apply -f frontend-deployment.yaml
```

#### 3. Deploy Ingress
```bash
# Install cert-manager first (for SSL)
./install-cert-manager.sh

# Apply certificate issuer
kubectl apply -f letsencrypt-issuer.yaml

# Apply ingress
kubectl apply -f ingress.yaml
```

#### 4. Deploy Monitoring (Optional)
```bash
kubectl apply -f monitoring-stack-fixed.yaml
```

### Automated Deployment

The GitHub Actions workflow `.github/workflows/k8s-deploy.yml` automatically deploys to Kubernetes on push to `main` or `production` branches.

**Workflow triggers:**
- Push to `main` or `production` branch
- Manual trigger via GitHub Actions UI

**What it does:**
1. Generates unique version tags for Docker images
2. Builds and pushes all service images to Docker Hub
3. Deploys services to Kubernetes cluster with rolling updates
4. Performs health checks on all services
5. Provides deployment summary with access URLs

**Image Versioning:**
Each deployment creates three tags:
- `latest` - Always points to the most recent build
- `YYYYMMDD-HHMMSS-<sha>` - Full timestamp version
- `<7-char-sha>` - Short commit SHA for quick reference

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
