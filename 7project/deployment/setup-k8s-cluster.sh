#!/bin/bash

################################################################################
# Kubernetes Cluster Setup Script
# This script creates a 3-node Kubernetes cluster on Google Cloud Platform:
# - 1 Control Plane Node (master)
# - 2 Worker Nodes
################################################################################

set -e  # Exit on any error

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_ID="${GCP_PROJECT_ID:-dat-515-475115}"
REGION="${GCP_REGION:-us-central1}"
ZONE="${GCP_ZONE:-us-central1-a}"
CLUSTER_NAME="${CLUSTER_NAME:-videotube-k8s}"

# VM Configuration
CONTROL_PLANE_NAME="${CLUSTER_NAME}-control-plane"
WORKER_1_NAME="${CLUSTER_NAME}-worker-1"
WORKER_2_NAME="${CLUSTER_NAME}-worker-2"

MACHINE_TYPE="e2-medium"  # 2 vCPU, 4GB RAM
BOOT_DISK_SIZE="50GB"
IMAGE_FAMILY="ubuntu-2204-lts"
IMAGE_PROJECT="ubuntu-os-cloud"

# Network Configuration
NETWORK_NAME="${CLUSTER_NAME}-network"
SUBNET_NAME="${CLUSTER_NAME}-subnet"
SUBNET_RANGE="10.0.0.0/24"

# Kubernetes Configuration
K8S_VERSION="1.28"
POD_NETWORK_CIDR="10.244.0.0/16"

################################################################################
# Helper Functions
################################################################################

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

################################################################################
# Pre-flight Checks
################################################################################

preflight_checks() {
    log_info "Running pre-flight checks..."

    # Check if gcloud is installed
    if ! command -v gcloud &> /dev/null; then
        log_error "gcloud CLI not found. Please install Google Cloud SDK."
        exit 1
    fi

    # Check if authenticated
    if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" &> /dev/null; then
        log_error "Not authenticated with gcloud. Run: gcloud auth login"
        exit 1
    fi

    # Set project
    log_info "Setting GCP project to: $PROJECT_ID"
    gcloud config set project "$PROJECT_ID"

    log_success "Pre-flight checks passed!"
}

################################################################################
# Network Setup
################################################################################

setup_network() {
    log_info "Setting up network infrastructure..."

    # Create VPC network
    if gcloud compute networks describe "$NETWORK_NAME" &> /dev/null; then
        log_warning "Network $NETWORK_NAME already exists"
    else
        log_info "Creating VPC network: $NETWORK_NAME"
        gcloud compute networks create "$NETWORK_NAME" \
            --subnet-mode=custom \
            --bgp-routing-mode=regional
        log_success "Network created"
    fi

    # Create subnet
    if gcloud compute networks subnets describe "$SUBNET_NAME" --region="$REGION" &> /dev/null; then
        log_warning "Subnet $SUBNET_NAME already exists"
    else
        log_info "Creating subnet: $SUBNET_NAME"
        gcloud compute networks subnets create "$SUBNET_NAME" \
            --network="$NETWORK_NAME" \
            --region="$REGION" \
            --range="$SUBNET_RANGE"
        log_success "Subnet created"
    fi

    # Create firewall rules
    log_info "Creating firewall rules..."

    # Allow internal communication
    gcloud compute firewall-rules create "$CLUSTER_NAME-allow-internal" \
        --network="$NETWORK_NAME" \
        --allow=tcp,udp,icmp \
        --source-ranges="$SUBNET_RANGE" \
        --quiet 2>/dev/null || log_warning "Firewall rule already exists"

    # Allow SSH
    gcloud compute firewall-rules create "$CLUSTER_NAME-allow-ssh" \
        --network="$NETWORK_NAME" \
        --allow=tcp:22 \
        --source-ranges=0.0.0.0/0 \
        --quiet 2>/dev/null || log_warning "SSH firewall rule already exists"

    # Allow Kubernetes API server
    gcloud compute firewall-rules create "$CLUSTER_NAME-allow-k8s-api" \
        --network="$NETWORK_NAME" \
        --allow=tcp:6443 \
        --source-ranges=0.0.0.0/0 \
        --quiet 2>/dev/null || log_warning "K8s API firewall rule already exists"

    # Allow NodePort services
    gcloud compute firewall-rules create "$CLUSTER_NAME-allow-nodeports" \
        --network="$NETWORK_NAME" \
        --allow=tcp:30000-32767 \
        --source-ranges=0.0.0.0/0 \
        --quiet 2>/dev/null || log_warning "NodePort firewall rule already exists"

    log_success "Network setup complete!"
}

################################################################################
# VM Creation
################################################################################

create_vm() {
    local vm_name=$1
    local vm_type=$2  # "control-plane" or "worker"

    log_info "Creating VM: $vm_name ($vm_type)"

    if gcloud compute instances describe "$vm_name" --zone="$ZONE" &> /dev/null; then
        log_warning "VM $vm_name already exists"
        return 0
    fi

    gcloud compute instances create "$vm_name" \
        --zone="$ZONE" \
        --machine-type="$MACHINE_TYPE" \
        --network-interface=subnet="$SUBNET_NAME" \
        --image-family="$IMAGE_FAMILY" \
        --image-project="$IMAGE_PROJECT" \
        --boot-disk-size="$BOOT_DISK_SIZE" \
        --boot-disk-type=pd-standard \
        --metadata=startup-script='#!/bin/bash
            # Update system
            apt-get update
            apt-get upgrade -y

            # Install Docker
            curl -fsSL https://get.docker.com -o get-docker.sh
            sh get-docker.sh
            usermod -aG docker $USER

            # Install kubeadm, kubelet, kubectl
            apt-get install -y apt-transport-https ca-certificates curl
            curl -fsSL https://pkgs.k8s.io/core:/stable:/v'"$K8S_VERSION"'/deb/Release.key | gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg
            echo "deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/v'"$K8S_VERSION"'/deb/ /" | tee /etc/apt/sources.list.d/kubernetes.list
            apt-get update
            apt-get install -y kubelet kubeadm kubectl
            apt-mark hold kubelet kubeadm kubectl

            # Disable swap
            swapoff -a
            sed -i "/ swap / s/^/#/" /etc/fstab

            # Configure containerd
            cat <<EOF | tee /etc/modules-load.d/containerd.conf
overlay
br_netfilter
EOF

            modprobe overlay
            modprobe br_netfilter

            cat <<EOF | tee /etc/sysctl.d/99-kubernetes-cri.conf
net.bridge.bridge-nf-call-iptables  = 1
net.ipv4.ip_forward                 = 1
net.bridge.bridge-nf-call-ip6tables = 1
EOF

            sysctl --system

            # Mark VM as ready
            touch /tmp/k8s-vm-ready
        ' \
        --tags=k8s-node

    log_success "VM $vm_name created!"
}

################################################################################
# Initialize Control Plane
################################################################################

init_control_plane() {
    log_info "Waiting for control plane VM to be ready..."
    sleep 60  # Wait for startup script to complete

    log_info "Initializing Kubernetes control plane..."

    # Get control plane internal IP
    CONTROL_PLANE_IP=$(gcloud compute instances describe "$CONTROL_PLANE_NAME" \
        --zone="$ZONE" \
        --format='get(networkInterfaces[0].networkIP)')

    log_info "Control plane IP: $CONTROL_PLANE_IP"

    # Initialize kubeadm
    gcloud compute ssh "$CONTROL_PLANE_NAME" --zone="$ZONE" --command="
        sudo kubeadm init \
            --pod-network-cidr=$POD_NETWORK_CIDR \
            --apiserver-advertise-address=$CONTROL_PLANE_IP \
            --control-plane-endpoint=$CONTROL_PLANE_IP

        # Setup kubectl for the default user
        mkdir -p \$HOME/.kube
        sudo cp -i /etc/kubernetes/admin.conf \$HOME/.kube/config
        sudo chown \$(id -u):\$(id -g) \$HOME/.kube/config

        # Install Flannel CNI
        kubectl apply -f https://raw.githubusercontent.com/coreos/flannel/master/Documentation/kube-flannel.yml

        # Generate join command
        kubeadm token create --print-join-command > /tmp/kubeadm-join-command.sh
        chmod +x /tmp/kubeadm-join-command.sh
    "

    log_success "Control plane initialized!"
}

################################################################################
# Join Worker Nodes
################################################################################

join_workers() {
    log_info "Waiting for worker VMs to be ready..."
    sleep 60  # Wait for startup scripts to complete

    # Get join command from control plane
    log_info "Retrieving join command from control plane..."
    gcloud compute scp "$CONTROL_PLANE_NAME":/tmp/kubeadm-join-command.sh /tmp/kubeadm-join-command.sh --zone="$ZONE"
    JOIN_COMMAND=$(cat /tmp/kubeadm-join-command.sh)

    # Join worker 1
    log_info "Joining worker 1 to cluster..."
    gcloud compute ssh "$WORKER_1_NAME" --zone="$ZONE" --command="
        sudo $JOIN_COMMAND
    "
    log_success "Worker 1 joined cluster!"

    # Join worker 2
    log_info "Joining worker 2 to cluster..."
    gcloud compute ssh "$WORKER_2_NAME" --zone="$ZONE" --command="
        sudo $JOIN_COMMAND
    "
    log_success "Worker 2 joined cluster!"

    # Clean up
    rm /tmp/kubeadm-join-command.sh
}

################################################################################
# Download kubeconfig
################################################################################

download_kubeconfig() {
    log_info "Downloading kubeconfig..."

    # Create local .kube directory if it doesn't exist
    mkdir -p ~/.kube

    # Download kubeconfig from control plane
    gcloud compute scp "$CONTROL_PLANE_NAME":~/.kube/config ~/.kube/config-"$CLUSTER_NAME" --zone="$ZONE"

    # Get control plane external IP
    CONTROL_PLANE_EXTERNAL_IP=$(gcloud compute instances describe "$CONTROL_PLANE_NAME" \
        --zone="$ZONE" \
        --format='get(networkInterfaces[0].accessConfigs[0].natIP)')

    # Update kubeconfig to use external IP
    sed -i.bak "s/server: https:\/\/.*:6443/server: https:\/\/$CONTROL_PLANE_EXTERNAL_IP:6443/" ~/.kube/config-"$CLUSTER_NAME"

    log_success "Kubeconfig downloaded to: ~/.kube/config-$CLUSTER_NAME"
    log_info "To use this cluster, run: export KUBECONFIG=~/.kube/config-$CLUSTER_NAME"
}

################################################################################
# Verify Cluster
################################################################################

verify_cluster() {
    log_info "Verifying cluster setup..."

    # SSH to control plane and check nodes
    gcloud compute ssh "$CONTROL_PLANE_NAME" --zone="$ZONE" --command="
        echo '=== Cluster Nodes ==='
        kubectl get nodes -o wide

        echo ''
        echo '=== System Pods ==='
        kubectl get pods -n kube-system

        echo ''
        echo '=== Cluster Info ==='
        kubectl cluster-info
    "

    log_success "Cluster verification complete!"
}

################################################################################
# Display Summary
################################################################################

display_summary() {
    echo ""
    echo "=================================="
    log_success "Kubernetes Cluster Setup Complete!"
    echo "=================================="
    echo ""
    echo "Cluster Details:"
    echo "  Name: $CLUSTER_NAME"
    echo "  Region: $REGION"
    echo "  Zone: $ZONE"
    echo ""
    echo "Nodes:"
    echo "  Control Plane: $CONTROL_PLANE_NAME"
    echo "  Worker 1: $WORKER_1_NAME"
    echo "  Worker 2: $WORKER_2_NAME"
    echo ""
    echo "Next Steps:"
    echo "  1. Set kubeconfig: export KUBECONFIG=~/.kube/config-$CLUSTER_NAME"
    echo "  2. Verify cluster: kubectl get nodes"
    echo "  3. Deploy applications: kubectl apply -f 7project/deployment/"
    echo ""
    echo "To SSH into nodes:"
    echo "  Control Plane: gcloud compute ssh $CONTROL_PLANE_NAME --zone=$ZONE"
    echo "  Worker 1: gcloud compute ssh $WORKER_1_NAME --zone=$ZONE"
    echo "  Worker 2: gcloud compute ssh $WORKER_2_NAME --zone=$ZONE"
    echo ""
    echo "To delete the cluster:"
    echo "  Run: ./cleanup-k8s-cluster.sh"
    echo ""
}

################################################################################
# Main Execution
################################################################################

main() {
    echo "=================================="
    echo "Kubernetes Cluster Setup"
    echo "=================================="
    echo ""

    preflight_checks
    setup_network

    # Create VMs
    create_vm "$CONTROL_PLANE_NAME" "control-plane"
    create_vm "$WORKER_1_NAME" "worker"
    create_vm "$WORKER_2_NAME" "worker"

    # Initialize cluster
    init_control_plane
    join_workers

    # Download kubeconfig
    download_kubeconfig

    # Verify setup
    verify_cluster

    # Display summary
    display_summary
}

# Run main function
main "$@"

