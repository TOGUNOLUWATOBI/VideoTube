# Project Report


## Project Overview

**Project Name**: Video Streaming

**Group Members**:

- 289191, Romain Auchet, RomainAuchet
- 292832, Oluwatobi Togun, TOGUNOLUWATOBI

**Link to the project deployed in the cloud**
https://34.117.37.142.nip.io/topics


**Brief Description**:

Our objective is to get a cloud based video streaming platform that allows users to upload, process, and stream videos seamlessly from anywhere. It automatically handles video transcoding, storage, and delivery through a CDN ensuring fast and reliable playback. The platform also enables community interaction through a comments service creating an engaging viewing experience. 

We can get a idea of our project with the following section that provide a architecture overview of the project.

## Architecture Overview

### High-Level Architecture

First we have this simplified version of our architecture : 

```mermaid
flowchart LR
    Client[Client] -->|Requests| Backend[Backend]
    Backend -->|Auth/Data| Database[(Database)]
    Backend -->|Store/Retrieve| Storage[(Storage)]
    Backend -->|Process| Processing[Processing]
    Processing -->|Update| Storage
    Storage -->|Deliver| CDN[CDN]
    Database --> Backend[Backend]
    CDN -->|Stream| Client
```
We can also take a quick look at our more detailed diagram : 

```mermaid
flowchart TB
    subgraph Client
        UI[Web UI - JavaScript]
    end
    subgraph API Layer
        API[API Gateway/Web Server - Go]
    end
    subgraph Backend Services
        AUTH[Auth Service]
        UPLOAD[Upload Service]
        VIDEO[Video Service]
        COMMENT[Comment Service]   
    end
    subgraph Processing
        TRANSCODE[Transcoding Service<br/>Managed - GCP Transcoder]
    end
    subgraph Storage
        DB[(PostgreSQL<br/>Videos, Comments)]
        OBJSTORE[(Object Storage<br/>Raw & Transcoded Videos)]
    end
    subgraph Delivery
        CDN[CDN<br/>Video Delivery]
    end
    UI -->|HTTPS| API
    API --> AUTH
    API --> UPLOAD
    API --> VIDEO
    API --> COMMENT
    AUTH --> DB
    UPLOAD -->|Store raw video| OBJSTORE
    UPLOAD -->|Trigger| TRANSCODE
    UPLOAD -->|Save metadata| DB
    TRANSCODE -->|Process| OBJSTORE
    TRANSCODE -->|Update status| DB
    VIDEO -->|Query metadata| DB
    VIDEO -->|Get video URL| OBJSTORE
    COMMENT -->|CRUD Comment| DB  
    OBJSTORE -->|Serve via| CDN
    CDN -->|Stream to| UI
```
In the next subsection we will discuss about each component and how they work. 

### Components

 - web UI (user interface) : it's the frontend, we can see our website with videos, login option, comments, search option, the possibilty to upload..;
 - Auth service: users identity verification and profile management
 - Comment service: Service for comments, we decided to use discord for this component
 - Upload service: Service for uploading images and also triggering Transcoder for video processing
 - video service: Service for retrieving video url and video metadata 
 - Transcoding service (Transcoder) : Service Provider Transcoder for converting images into different formats and qualities
 - Object storage: Resource for object (Videos) storage
 - PostgreSql: Relational Database for saving information on comments, video and users 
 - CDN: Content Delivery Network that serves videos for users at different(edge) locations 
 - API Gateway: Serves as Entry point for our different services

Now that we have seen each component we need to get a look at what technologies we used for this project.

### Technologies Used

- **Backend**: Go
- **Database**: PostgreSQL
- **Cloud Services**: Google Cloud Platform, Google Cloud Storage, Cloud Run, Cloud Load Balancer
Video Intelligence API, Transcoder API, Cloud Armor, Secret Manager, Cloud Logging, Cloud Monitoring, Cloud Trace, discord API
- **Container Orchestration**: Docker Hub, GCR, Terraform
- **Other**: JavaScript(React), Microservices Architecture, Github, SonarQube, SonarCloud

All theses technologies come with some requirements. The next section will provide more detail about system requirement.

## Prerequisites

### System Requirements

- Operating System: [Linux, macOS]
- Minimum RAM: [8GB]
- Storage: [10GB free space]

### Required Software

| Software | Version | Description |
|-----------|----------|-------------|
| **Git** | 2.30+ | For cloning the repository and version control |
| **Docker** | 20.10+ | To build and run containers for backend and frontend services |
| **Docker Compose** | 1.29+ | To orchestrate multiple Docker containers |
| **Node.js** | 18+ | Required for building and running the React frontend |
| **npm** | 8+ | Node package manager used for frontend dependencies |
| **Go (Golang)** | 1.25+ | To build and run backend microservices |
| **PostgreSQL** | 14+ | For local testing and database setup |
| **Google Cloud SDK (gcloud)** | Latest | For deploying services and managing GCP resources |
| **Terraform** | 1.5+ | For automating infrastructure deployment |
| **k6 (optional)** | Latest | For performance and load testing |
| **SonarCloud CLI (optional)** | Latest | For code quality analysis and reporting |


### Dependencies
```bash
The following dependencies are required for the application to run correctly:

#### Frontend (React)
Installed via `npm install`  
- react — core frontend library for building the user interface
- react-dom — DOM rendering for React
- axios — HTTP client for API calls
- react-router-dom — for routing between pages
- tailwindcss — CSS framework for styling
- **dotenv** — for managing environment variables

#### Backend (Go)
Installed via `go mod tidy`  
- github.com/gorilla/mux — HTTP router for handling routes  
- github.com/dgrijalva/jwt-go — for JSON Web Token authentication  
- github.com/lib/pq — PostgreSQL database driver  
- cloud.google.com/go/storage — for uploading and accessing videos in Google Cloud Storage  
- google.golang.org/api/transcoder/v1 — for using the GCP Transcoder API  
- github.com/stretchr/testify — for unit and integration testing  

#### Testing and CI/CD
- k6 — for performance testing  
- SonarCloud/SonarQube — for static code analysis  
```
To get our project working on any computer : we provide all the build instructions =>

## Build Instructions

Let's walk through building the VideoTube application step by step. We'll start from scratch and build each component in order.

### 1. Clone the Repository

First, let's create a workspace and get the code:

```bash
# Create a directory for the project
mkdir VideoTube
cd VideoTube

# Clone the repository
git clone https://github.com/dat515-2025/Group-20.git

# Navigate into the project
cd Group-20
```

### 2. Install Dependencies

Before building, let's install the frontend dependencies:

```bash
# We're currently in: VideoTube/Group-20/
# Navigate to the frontend directory
cd 7project/src/frontend

# Install all required npm packages
npm install

```

### 3. Build Each Service

We'll build each service one at a time. Let's start with the frontend and then move through each backend service.

#### Building the Frontend

```bash
# Build the React application
npm run build
# This creates optimized production files in the `dist/` directory

# Build the Docker image
docker build -t videotube-frontend .
```

#### Building the Auth Service

```bash
# From the frontend directory, go to auth-service
cd ../services/auth-service

# Build the Docker image using Docker Compose
docker compose build
```

#### Building the Upload Service

```bash
# From auth-service, move to upload-service
cd ../upload-service

# Build the Docker image
docker compose build

# This builds the upload-service container
```

#### Building the Comment Service

```bash
# From upload-service, move to comment-service
cd ../comment-service

# Build the Docker image
docker compose build

# This builds the comment-service container
```

### 4. Configuration

Before deploying, ensure you have the necessary secrets configured. If you're using GitHub Actions for deployment, these secrets should be set in your repository:

**Required GitHub Secrets:**
- `GCP_SERVICE_ACCOUNT_KEY` - Service account JSON key for Google Cloud Platform
- `DOCKER_USERNAME` - Your Docker Hub username
- `DOCKER_PASSWORD` - Your Docker Hub password
- `KUBECONFIG` - Kubernetes cluster configuration (for K8s deployment)

To set these secrets:
1. Go to your GitHub repository
2. Navigate to: Settings → Secrets and variables → Actions
3. Add each secret with its corresponding value

For local deployment, create `.env` files in each service directory with the required environment variables (see each service's README for specific variables needed).

## Deployment Instructions
Now that we've built all the Docker images, let's deploy them. We'll cover both local deployment (for testing) and cloud deployment (for production).

### Local Deployment
Let's run each service locally using Docker. We'll start from the project root and deploy each service one by one.

#### Deploying the Frontend Locally

```bash
#Lets go back to the project root
cd ../../..

# Navigate to the frontend directory
cd 7project/src/frontend

# Option 1: Run the container directly
docker run -d -p 3000:80 --name videotube-frontend videotube-frontend

# Option 2: Use Docker Compose (recommended for easier management)
docker compose up -d

# Check if the container is running
docker ps | grep videotube-frontend

# View logs to ensure it started correctly
docker compose logs -f

# The frontend is now accessible at: http://localhost:3000
```

#### Deploying the Auth Service Locally
```bash
# From the frontend directory, navigate to auth-service
cd ../services/auth-service

# Start the service using Docker Compose
docker compose up -d

# This will:
# - Start the auth-service container
# - Start a PostgreSQL database container for auth data
# - Create necessary database tables (using GORM migrations)

# View the logs to verify it's running
docker compose logs -f auth-service

# The auth service is now running on: http://localhost:8081
```


#### Deploying the Upload Service Locally
```bash
# From auth-service directory, move to upload-service
cd ../upload-service

# Start the upload service
docker compose up -d

# View logs
docker compose logs -f upload-service

# The upload service is now running on: http://localhost:8082
# Press Ctrl+C to stop viewing logs
```

#### Deploying the Comment Service Locally

```bash
# From upload-service directory, move to comment-service
cd ../comment-service

# Start the comment service
docker compose up -d

# View logs
docker compose logs -f comment-service

# The comment service is now running on: http://localhost:8083
# Press Ctrl+C to stop viewing logs
```


#### Stopping Local Services

When done testing locally, Stop the services:
```bash
# Stop the comment service
docker compose down

# Move to upload-service and stop it
cd ../upload-service
docker compose down

# Move to auth-service and stop it
cd ../auth-service
docker compose down

# Move to frontend and stop it
cd ../../frontend
docker compose down

# Verify all services are stopped
docker ps
```

### Cloud Deployment (Kubernetes via GitHub Actions)

Our production deployment uses an automated CI/CD pipeline powered by GitHub Actions. The workflow is defined in `.github/workflows/k8s-deploy.yml` and automatically deploys to a Kubernetes cluster whenever code is pushed to `main` or `production` branches.

#### Deployment Pipeline Overview

The deployment process consists of 4 major jobs that run sequentially:


**Job 1: Version Generation**
First, the workflow generates a unique version for this deployment:

```bash
# Version format: YYYYMMDD-HHMMSS-<7-char-sha>
# Example: 20251109-143022-a1b2c3d

TIMESTAMP=$(date +%Y%m%d-%H%M%S)
SHORT_SHA=$(echo ${{ github.sha }} | cut -c1-7)
VERSION="${TIMESTAMP}-${SHORT_SHA}"
```

This version is used to tag Docker images, making it easy to track which code is deployed and enabling rollbacks if needed.

Job 2: Build and Push Docker Images

The workflow builds Docker images for all services in parallel using a matrix strategy:

Services built:
- videotube-auth (Authentication service)
- videotube-upload (Upload service)
- videotube-comment (Comment service)
- videotube-frontend (React frontend)

Each image is tagged with three tags:
```bash
# 1. Latest tag (for development)
your-dockerhub/videotube-auth:latest

# 2. Full version tag (for production tracking)
your-dockerhub/videotube-auth:20251109-143022-a1b2c3d

# 3. Short SHA tag (for quick reference)
your-dockerhub/videotube-auth:a1b2c3d
```

Build optimizations:
- Platform: `linux/amd64` (optimized for faster builds)
- Uses Docker BuildKit with layer caching
- Cache stored in Docker Hub registry for faster rebuilds

**Job 3: Deploy to Kubernetes Cluster**

Once images are built, the workflow deploys them to the Kubernetes cluster:

1. **Setup and Connection**
   ```bash
   # Configure kubectl with cluster credentials
   kubectl cluster-info
   kubectl get nodes
   
   # Create namespace if it doesn't exist
   kubectl create namespace videotube
   ```

2. **Deploy GCP Credentials**
    ```bash
   # Create Kubernetes secret for GCP access
   kubectl create secret generic gcp-credentials \
     --from-literal=key.json='${{ secrets.GCP_SERVICE_ACCOUNT_KEY }}' \
     -n videotube
   ```

3. **Deploy Each Service**
   
   For each service (auth, upload, comment, frontend), the workflow:
   ```bash
   # Apply the deployment configuration
   kubectl apply -f 7project/src/deployment/auth-service-deployment.yaml
   
   # Update the image to the new version
   kubectl set image deployment/auth-service \
     auth-service=your-dockerhub/videotube-auth:20251109-143022-a1b2c3d \
     -n videotube
   
   # Wait for the rollout to complete (5 minute timeout)
   kubectl rollout status deployment/auth-service -n videotube --timeout=300s
   ```

4. **Deploy Ingress**
   ```bash
   # Deploy ingress for external access
   kubectl apply -f 7project/src/deployment/ingress.yaml
   ```

5. **Deployment Status Report**
   
   The workflow provides a comprehensive status report:
   ```bash
   # View all pods
   kubectl get pods -n videotube
   
   # View all services
   kubectl get svc -n videotube
   
   # View ingress and get external IP
   kubectl get ingress -n videotube
   ```

**Job 4: Health Check**

Finally, the workflow verifies that everything is running correctly:

1. **Pod Health Check**
   ```bash
   # Wait for pods to stabilize
   sleep 30
   
   # Check for any failed pods
   kubectl get pods -n videotube --field-selector=status.phase!=Running
   ```

2. **Endpoint Testing**
   ```bash
   # Test auth service
   curl -k "https://INGRESS_IP/api/v1/auth/healthz"
   
   # Test upload service
   curl -k "https://INGRESS_IP/api/v1/upload/healthz"
   
   # Test frontend
   curl -k "https://INGRESS_IP/"
   ```

#### Triggering a Deployment

To deploy changes to production:

```bash
# Navigate back to project root
cd ../../../


# Stage changes
git add .

# Commit with a descriptive message
git commit -m "feat: add new feature or fix bug"

# Push to trigger the deployment
git push origin main

# The workflow starts automatically
# Monitor progress at: https://github.com/dat515-2025/Group-20/actions
```

The entire deployment process takes approximately 10-15 minutes and includes:
- Building 4 Docker images
- Pushing to Docker Hub
- Deploying to Kubernetes
- Rolling update with zero downtime
- Health checks and verification

#### Manual Deployment Trigger

Trigger a deployment manually without pushing code:

1. Go to GitHub repository: `https://github.com/dat515-2025/Group-20`
2. Navigate to: **Actions** tab
3. Select: **Deploy to Kubernetes** workflow
4. Click: **Run workflow** button
5. Select branch: `main` or `production`
6. Click: **Run workflow**

#### Accessing Deployment

After successful deployment, the workflow displays access URLs in the GitHub Actions summary:

```
Application URL: https://INGRESS_IP.nip.io
Auth Service: https://INGRESS_IP.nip.io/api/v1/auth
Upload Service: https://INGRESS_IP.nip.io/api/v1/upload
Comment Service: https://INGRESS_IP.nip.io/api/v1/comment
```

#### Deployment Configuration

The deployment is configured in:
- **Workflow**: `.github/workflows/k8s-deploy.yml`
- **Kubernetes manifests**: `7project/src/deployment/*.yaml`
- **Namespace**: `videotube`
- **Image registry**: Docker Hub

Required GitHub Secrets:
- `DOCKER_USERNAME` - Docker Hub username
- `DOCKER_PASSWORD` - Docker Hub password or access token
- `KUBECONFIG` - Base64-encoded Kubernetes config file
- `GCP_SERVICE_ACCOUNT_KEY` - GCP service account JSON key

#### Rollback a Deployment

If you need to rollback to a previous version:

```bash
# Connect to Kubernetes cluster
kubectl config use-context your-cluster

# View deployment history
kubectl rollout history deployment/auth-service -n videotube

# Rollback to previous version
kubectl rollout undo deployment/auth-service -n videotube

# Or rollback to a specific revision
kubectl rollout undo deployment/auth-service --to-revision=2 -n videotube

# Check rollback status
kubectl rollout status deployment/auth-service -n videotube
```

#### Monitoring Deployments

Watch deployment in real-time:

```bash
# Watch pods during deployment
kubectl get pods -n videotube -w

# View recent events
kubectl get events -n videotube --sort-by='.lastTimestamp'

# Check logs of a specific service
kubectl logs -f deployment/auth-service -n videotube
```
## Testing Instructions

Testing ensures that our VideoTube application works correctly at every level - from individual functions to the entire system working together. Let's walk through how to run different types of tests.

### Setting Up for Testing

First, let's navigate to the project root to run our tests:

```bash
# Go back to the project root
cd ~/VideoTube/Group-20
```


### Testing Individual Services

#### Testing the Auth Service

The auth service has comprehensive tests covering authentication, JWT tokens, and OAuth flows:

```bash
# Navigate to the auth service directory
cd 7project/src/services/auth-service

# Run all auth service tests
go test ./tests/... -v

# This will test:
# - User registration and login
# - JWT token generation and validation
# - OAuth integration (Google, Microsoft)
# - Profile management
```


#### Testing the Upload Service

The upload service tests cover video uploads, transcoding triggers, and GCP integration:

```bash
# From auth-service, navigate to upload-service
cd ../upload-service

# Run all upload service tests
go test ./tests/... -v

# This will test:
# - Video file uploads
# - Metadata extraction
# - GCP Storage integration
# - Transcoder API calls
# - Thumbnail generation
```

### Running Tests by Type

#### Unit Tests

Unit tests check individual functions and components in isolation:

```bash
# From the upload-service directory, go back to project root
cd ../../..

# Run unit tests across all services
go test ./7project/src/services/*/tests/unit/... -v

# Or run unit tests for a specific service:
cd 7project/src/services/auth-service
go test ./tests/unit/... -v
```

Unit tests are fast and don't require external dependencies like databases or APIs.

#### Integration Tests

Integration tests verify that different components work together correctly:

```bash
# Navigate back to project root
cd ~/VideoTube/Group-20

# Run integration tests (these may require Docker containers to be running)
go test ./7project/src/services/*/tests/integration/... -v

# For auth service integration tests:
cd 7project/src/services/auth-service
go test ./tests/integration/... -v

# For upload service integration tests:
cd ../upload-service
go test ./tests/integration/... -v
```

Note: Integration tests require:
- PostgreSQL database running (via Docker Compose)
- Environment variables configured
- GCP credentials for cloud integration tests

#### End-to-End Tests

End-to-end tests verify the complete user flow from frontend to backend:

```bash
# Navigate to the tests directory
cd ~/VideoTube/Group-20/7project/src/tests

# Set up the test environment
# Make sure all services are running (see Deployment section)

# Run e2e tests (if implemented)
# These test complete user scenarios like:
# - User signs up → logs in → uploads video → views video → comments
```

#### Performance Tests

We use k6 for load testing and performance benchmarking:

```bash
# Navigate to the performance tests directory
cd ~/VideoTube/Group-20/7project/src/tests/performance

# Run the load test
k6 run load-test.js

# Run with custom parameters:
# Test with 10 virtual users for 30 seconds
k6 run --vus 10 --duration 30s load-test.js

# Run a stress test with increasing load
k6 run --vus 50 --duration 60s load-test.js
```

The performance tests will output:
- Request rates (requests per second)
- Response times (p95, p99 percentiles)
- Error rates
- Throughput metrics

### Quick Test Script

For convenience, we have a quick test script that runs basic health checks:

```bash
# From the performance directory, navigate to the tests root
cd ..

# Run the quick test script
./performance/quick-test.sh

# This script:
# - Checks if all services are running
# - Verifies health endpoints
# - Runs basic API calls
# - Reports overall system health
```

### Viewing Test Results

After running tests, View detailed results:

```bash
# Test output appears in the terminal
# For more detailed logs, redirect to a file:
go test ./tests/... -v > test-results.log 2>&1

# View the results
cat test-results.log

# Or use less for scrolling through results
less test-results.log
```

### Continuous Testing

Our GitHub Actions workflow automatically runs tests on every push:

1. **On Pull Request**: Runs unit and integration tests
2. **On Push to Main**: Runs full test suite including e2e tests
3. **Scheduled**: Runs performance tests daily

View test results in the GitHub Actions tab of the repository.

### Test Coverage

To check test coverage for a service:

```bash
# Navigate to a service directory
cd ~/VideoTube/Group-20/7project/src/services/auth-service

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

# Open coverage.html in your browser to see detailed coverage
```

This helps identify which parts of the code need more testing.

## Usage Examples

### Basic Usage

```bash
# Login to the website => call auth api
# Upload a video => call upload api
# Watch a video =>
# Comment => call Discord api
```

### Advanced Features

```bash
# Examples showcasing advanced functionality :
# we can comment video without using the application via discord or we can share comments via the website that will be sent to the discord

```

---

## Presentation Video

YouTube Link: [(https://www.youtube.com/watch?v=eKJMjmPt1TA)]

Duration: [9 minutes 0 seconds]

Video Includes:

- [ ] Project overview and architecture
- [ ] Live demonstration of key features
- [ ] Code walkthrough
- [ ] Build and deployment showcase

## Troubleshooting

### Common Issues

### Troubleshooting Tests
### Issue: Tests fail with "database locked"

**Solution**: Use separate in-memory databases for each test

db, _ := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})

### Issue: JWT tests fail

**Solution**: Ensure JWT_SECRET is set in test environment

os.Setenv("JWT_SECRET", "test-secret")

### Issue: OAuth tests fail

**Solution**: Mock OAuth providers or set dummy credentials

os.Setenv("GOOGLE_CLIENT_ID", "dummy")
os.Setenv("GOOGLE_CLIENT_SECRET", "dummy")



#### Issue 2: [Another common problem]

**Symptoms**: [What the user sees]
**Solution**: [Step-by-step fix]

### Debug Commands

```bash
# Useful commands for debugging
# Log viewing commands
# Service status checks
```

---

## Self-Assessment Table

> Be honest and detailed in your assessments.
> This information is used for individual grading.
> Link to the specific commit on GitHub for each contribution.

| Task/Component                                                                                         | Assigned To | Status         | Time Spent | Difficulty | Notes       |
|--------------------------------------------------------------------------------------------------------| ----------- |----------------| ---------- | ---------- | ----------- |
| [Project Setup & Repository]                                                                           | Oluwatobi/Romain | Complete     | [1 hours]  | Easy    | 3 folders : Projet / Design / Meetings |
| [Design Document](https://github.com/dat515-2025/Group-20/tree/main/6design)                           | Oluwatobi/Romain | Complete     | [9 hours]  | Medium     | We simplified our initial architecture diagram |
| [Backend API Development](https://github.com/dat515-2025/Group-20/tree/main/7project/src/services)     | Oluwatobi/Romain| Complete | [41 hours]  | Hard       | [Any notes] |
| [Database Setup & Models](https://github.com/dat515-2025/Group-20/tree/main/7project/src/services)     | Oluwatobi/Romain     | Complete | [X hours]  | Medium     | [Any notes] |
| [Frontend Development](https://github.com/dat515-2025/Group-20/tree/main/7project/src/frontend)        | Romain/Oluwatobi| Complete | [44 hours]  | Medium     | [Any notes] |
| [Docker Configuration](https://github.com/dat515-2025/Group-20/blob/main/.github/workflows/deploy.yml) | Oluwatobi      | Complete | [X hours]  | Easy       | [Any notes] |
| [Cloud Deployment](https://github.com/dat515-2025/Group-20/blob/main/7project/src/GCP_VM_DEPLOYMENT.md) | Oluwatobi      | Complete | [15 hours]  | Hard       | [Any notes] |
| [CI/CD](https://github.com/dat515-2025/Group-20/blob/main/github/workflows/k8s-deploy.yml))            | Oluwatobi      | Complete | [15 hours]  | Hard       | [Any notes] |
| [Testing Implementation](https://github.com/dat515-2025/Group-20/tree/main/7project/src/tests)         | Oluwatobi      | Complete | [7 hours]  | Medium     | [Any notes] |
| [Documentation](https://github.com/dat515-2025/Group-20/blob/main/Se/report.md)                        | Romain      | In Progress | [5 hours]  | Easy       | [Any notes] |
| [Presentation Video](""https://www.youtube.com/watch?v=eKJMjmPt1TA"")                                  | Romain      | In progress  | [18 hours]  | Medium     | Video editing, recording of the projet demonstration |

Legend: Complete | In Progress | Pending | Not Started

## Hour Sheet

### [Romain AUCHET]

| Date      | Activity                            | Hours      | Description                         | Link to commit |
| --------- |-------------------------------------| ---------- | ----------------------------------- | --------------- |
| [19/09]    | Group creation and design docuent   | [4.0] | Repository setup, project idea | |
| [30/09]    | Design document and database design | [4.0]    | First version of the design doc finished    | https://github.com/dat515-2025/Group-20/commit/89f713df84a66debd2a71d663f8bba3ec5771367 |
| [09/10]    | Frontend                            | [3.0]      | Started working on website design on figma     | |
| [13/10]    | Frontend                            | [6.0]      | Frontend design and react pages     | https://github.com/dat515-2025/Group-20/commit/44c5ba4deb1991955e5b8496e7cbcfbd44a88331|
| [14/10]    | Frontend                            | [2.0]      | Frontend design and react pages     |https://github.com/dat515-2025/Group-20/commit/1960c5cc62b3bc8ebff047c4f69fa255aff36716 |
| [15/10]    | Frontend                            | [6.0]      | Frontend design and react pages     | https://github.com/dat515-2025/Group-20/commit/b84f8eb480e8abe84a27eb470278e90d37139542|
| [16/10]    | Frontend                            | [1.0]      | minor changes     |https://github.com/dat515-2025/Group-20/commit/8efb63420b527802d274666dfbf9bc06bed88c27  https://github.com/dat515-2025/Group-20/commit/3083eeac613eaf4260f521584c14275ab02aa00b |
|   [20/10]    | report                              | [1.0]      | introduction and minor addition    | https://github.com/dat515-2025/Group-20/commit/67e40ecffaf7c8313cf6dd521c2f858520a6be5d|
|   [21/10]    | report                              | [2.0]      | sentence for subsection, tables, and installment    | https://github.com/dat515-2025/Group-20/commit/9c9c012bf3cc0a8d2788a18f589cbcd8eadaf2a4 |
|   [21/10]    | Backend                             | [7.0]      | Discord Api    |https://github.com/dat515-2025/Group-20/commit/ffd62be3d0102e128cc1419d801e694df1853d2c |
| [22/10]    | Backend    | [2.0]      | Discord Api fetching   | https://github.com/dat515-2025/Group-20/commit/4f130dc29ceadf229afe7db0c13845adfdc91336|
| [29/10]    | Backend    | [10.0]      | Discord Api topics and comments section   | https://github.com/dat515-2025/Group-20/commit/b3253b95c70994cbe221946ed1023f046ef6b5c6 https://github.com/dat515-2025/Group-20/commit/4ac2f9a074c86039ef48825d431f8dbd73761bc9|
| [30/10]    | Backend    | [2.0]      | Discord Api issues fixed   | https://github.com/dat515-2025/Group-20/commit/16ce2ed7fae5ab879d8066e470e41a190dc6e537|
| [30-31/10]    | Backend/Frontend    | [3.0]      | improved comment sections   | https://github.com/dat515-2025/Group-20/commit/d3ec8c4f295ee5b6bfa83db64819897aa88be342 https://github.com/dat515-2025/Group-20/commit/e317198a1c2bd1b78c4adf3860c2ed99fd766e95|
| [03/11] | Frontend/Backend| [10.0] | comment sections with privacy flow and implementation with main branch| https://github.com/dat515-2025/Group-20/commit/58127e3cd87c089238c2c6c4ff92be4299874d03|
| [04/11] | Documentation | [2.0] | Working on report | https://github.com/dat515-2025/Group-20/commit/8acba7a0aaea8efaa51da5ce366c9789b4de012c |
| [05/11] | Frontend | [2.0] | New contact and aboutus pages, and link to the discord on index pages | https://github.com/dat515-2025/Group-20/commit/bf22382a9b8ea957c15fdb44b8bf6b57e703feca|
| [09/11] | Video| [1.0] | Recording website demonstration | |
| [11/11] | Video | [2.0] | Recording website demonstration and video editing ||
| [12/11] | Video | [10.0] | Recording deployment, code walkthrough and video editing ||
| [13/11] | Video | [5.0] | video editing ||


| **Total** |                     | **[85.0]** |                                     |

### [Oluwatobi Togun]

| Date       | Activity                              | Hours  | Description                                                                                                                                                              | Link to commit |
|------------|---------------------------------------|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------------|
| [08-09/10] | Project Setup & Repository            | [4.0]  | Repository setup, project idea, codebase restructure                                                                                                                     | https://github.com/dat515-2025/Group-20/commit/1fa075b https://github.com/dat515-2025/Group-20/commit/dcedc94 |
| [09/10]    | Documentation                         | [0.5]  | Updated general readme file                                                                                                                                              | https://github.com/dat515-2025/Group-20/commit/75599df |
| [11/10]    | Backend Development - Auth Service    | [5.0]  | Initial auth service with JWT implementation, OAuth (Google/Microsoft), login/signup                                                                                     | https://github.com/dat515-2025/Group-20/commit/ad06afe https://github.com/dat515-2025/Group-20/commit/e5eeab0 |
| [14/10]    | Backend Development - Auth Service    | [7.0]  | Restructured code (controller → service → repositories pattern), improved maintainability, updated Go modules                                                            | https://github.com/dat515-2025/Group-20/commit/0f8aff3 https://github.com/dat515-2025/Group-20/commit/9ba7a43 https://github.com/dat515-2025/Group-20/commit/fab8ed2 |
| [14/10]    | Backend Development - Upload Service  | [4.0]  | Created upload service with video handling, added swagger documentation                                                                                                  | https://github.com/dat515-2025/Group-20/commit/20e80b8 https://github.com/dat515-2025/Group-20/commit/bb510b4 |
| [14/10]    | Testing                               | [2.0]  | Auth service local testing and confirmation                                                                                                                              | https://github.com/dat515-2025/Group-20/commit/f12e9f1 |
| [15/10]    | Backend Development - Upload Service  | [6.0]  | Integrated GCP Transcoder API, fixed OAuth Google implementation, transcoding working end-to-end                                                                         | https://github.com/dat515-2025/Group-20/commit/eed50a1 https://github.com/dat515-2025/Group-20/commit/bae4d00 |
| [19/10]    | Frontend Integration                  | [5.0]  | Frontend optimization, improved responsiveness and device compatibility                                                                                                  | https://github.com/dat515-2025/Group-20/commit/eeccbf7 |
| [21/10]    | Frontend & Deployment                 | [7.0]  | Frontend integrated with backend, deployment steps documentation, frontend improvements                                                                                  | https://github.com/dat515-2025/Group-20/commit/9290518 https://github.com/dat515-2025/Group-20/commit/88669e2 |
| [22/10]    | Cloud Deployment Setup                | [3.0]  | Initial deployment configuration and scripts                                                                                                                             | https://github.com/dat515-2025/Group-20/commit/f87c667 https://github.com/dat515-2025/Group-20/commit/4076327 |
| [26-27/10] | Cloud Deployment - GCP                | [12.0] | Multiple deployment iterations, configured Caddy reverse proxy, SSL setup, fixed port conflicts, Docker deployment optimizations                                         | https://github.com/dat515-2025/Group-20/commit/60405b1 https://github.com/dat515-2025/Group-20/commit/526ecec https://github.com/dat515-2025/Group-20/commit/d15f3ac |
| [29/10]    | Backend & Frontend - Privacy Flow     | [5.0]  | Implemented user privacy flow, added thumbnail generation for videos, updated frontend to display thumbnails                                                            | https://github.com/dat515-2025/Group-20/commit/ea76c95 https://github.com/dat515-2025/Group-20/commit/a03e33b |
| [29-30/10] | Testing & Bug Fixes                   | [3.0]  | Fixed ispublic tests in upload service, resolved privacy flow issues                                                                                                     | https://github.com/dat515-2025/Group-20/commit/d3884c0 https://github.com/dat515-2025/Group-20/commit/b5e1497 |
| [03/11]    | Infrastructure - Kubernetes Migration | [12.0] | Migrated from Docker to Kubernetes deployment, initial K8s configuration and cluster setup                                                                               | https://github.com/dat515-2025/Group-20/commit/7298449 |
| [03/11]    | Monitoring Implementation             | [4.0]  | Added Grafana and Prometheus for monitoring, metrics collection, and observability across all services                                                                  | https://github.com/dat515-2025/Group-20/commit/49325a3 |
| [03-04/11] | Deployment & Documentation            | [4.0]  | Multiple deployment script improvements, enhanced Swagger API documentation for better developer experience                                                               | https://github.com/dat515-2025/Group-20/commit/c828029 https://github.com/dat515-2025/Group-20/commit/47fce49 |
| [05/11]    | Backend Services Deployment           | [5.0]  | Deployed comment service to Kubernetes, fixed auth service issues, reverted problematic changes                                                                          | https://github.com/dat515-2025/Group-20/commit/99e67d4 https://github.com/dat515-2025/Group-20/commit/9ed1acb https://github.com/dat515-2025/Group-20/commit/aa07c40 |
| [06/11]    | Feature - Public Video Access         | [3.0]  | Implemented optional authorization for stream URLs to allow public video viewing without authentication                                                                   | https://github.com/dat515-2025/Group-20/commit/d8071cc |
| [09-10/11] | Bug Fixes & Local Development         | [4.0]  | Fixed video screen display issues, updated Docker Compose configurations for better local development compatibility                                                       | https://github.com/dat515-2025/Group-20/commit/e3dbc95 https://github.com/dat515-2025/Group-20/commit/80450aa |
| [14/11]    | Code Restructure & Organization       | [7.0]  | Major code restructuring for improved maintainability, better folder organization, moved services to src/ directory                                                      | https://github.com/dat515-2025/Group-20/commit/7924c47 https://github.com/dat515-2025/Group-20/commit/3837d30 |
| [14-15/11] | Deployment & OAuth Fixes              | [4.0]  | Fixed OAuth 403 errors (CORS and security middleware), built and deployed Docker images for AMD64 architecture, created architecture diagrams                            | https://github.com/dat515-2025/Group-20/commit/85cb212 https://github.com/dat515-2025/Group-20/commit/a1de0d9 |

| **Total** |                                       | **[101.0]** |                                                                                                          |

| **Total** |                                     | **[XX.X** |                                                                                                          |



### Group Total: [XXX.X] hours

---

## Final Reflection

### What We Learned

We learned a lot on how to create a cloud project.
Using GitHub, deploying, building, using APIs, making all the services communicate – it was a rich learning experience and provided new knowledge.
But also how to work with others on a project like this. Communications is key.

### Challenges Faced

We had to deal with implementation problems while progressing in parallel branches: we needed to be able to adapt the changes to the latest modifications.

### If We Did This Again

Use less branches, merge to main more often.
Use github issues from the start. 


### Individual Growth

#### [Romain]
I understand now how different services can communicate, how to deploy a project and the importance to containerize a project to allow it to work everywhere

#### [Team Member 2 Name]

[Personal reflection on growth, challenges, and learning]


**Report Completion Date**: [Date]
**Last Updated**: 13/11/2025
