# Project Report


## Project Overview

**Project Name**: Video Streaming

**Group Members**:

- 289191, Romain Auchet, RomainAuchet
- 292832, Oluwatobi Togun, TOGUNOLUWATOBI
- 292667, Kedirdin Keyser, kedikeys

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
- **react** — core frontend library for building the user interface  
- **react-dom** — DOM rendering for React  
- **axios** — HTTP client for API calls  
- **react-router-dom** — for routing between pages  
- **tailwindcss** — CSS framework for styling  
- **dotenv** — for managing environment variables  

#### Backend (Go)
Installed via `go mod tidy`  
- **github.com/gorilla/mux** — HTTP router for handling routes  
- **github.com/dgrijalva/jwt-go** — for JSON Web Token authentication  
- **github.com/lib/pq** — PostgreSQL database driver  
- **cloud.google.com/go/storage** — for uploading and accessing videos in Google Cloud Storage  
- **google.golang.org/api/transcoder/v1** — for using the GCP Transcoder API  
- **github.com/stretchr/testify** — for unit and integration testing  

#### Testing and CI/CD
- **k6** — for performance testing  
- **SonarCloud/SonarQube** — for static code analysis  
```
To get our project working on any computer : we provide all the build instructions =>

## Build Instructions
## Manually
### 1. Clone the Repository

```bash
mkdir VideoTube
cd VideoTube
git clone https://github.com/dat515-2025/Group-20.git
```

### 2. Install Dependencies
```bash
# Install dependencies
npm install
```

### 3. Build the Application
## Frontend 
```bash
cd frontend
npm run build
#Built files will be in the `dist` directory.
# Build the image
docker build -t videotube-frontend .

```
## Comment service 
```bash
cd comment-service
docker compose build
```
## Auth service
```bash
cd auth-service
docker compose build

```
## Upload service
```bash
cd auth-service
docker compose build
```
### 4. Configuration

```bash
# Any configuration steps needed
# Environment variables to set
# Configuration files to create
Make sure these secrets are configured in your GitHub repository (Settings → Secrets and variables → Actions):
Secret Name 	Description 	Already Set?
GCP_SERVICE_ACCOUNT_KEY 	Service account JSON key 	✅
DOCKER_USERNAME 	Docker Hub username 	✅
DOCKER_PASSWORD 	Docker Hub password 	✅
```

## Deployment Instructions

### Local Deployment
## Frontend
```bash
cd frontend
# Run the container
docker run -p 3000:80 videotube-frontend
#Using Docker Compose
#Start the frontend
docker-compose up -d
# View logs
docker-compose logs -f
# Stop the frontend
docker-compose down
#The app will be available at http://localhost:3000
```
## Auth service
```bash
cd auth-service

#Using Docker Compose
docker-compose up -d
# View logs
docker-compose logs -f
# Stop the frontend
docker-compose down

```
## Upload service
```bash
cd upload-service

#Using Docker Compose
docker-compose up -d
# View logs
docker-compose logs -f
# Stop the frontend
docker-compose down

```
## Comment service
```bash
cd comment-service

#Using Docker Compose
docker-compose up -d
# View logs
docker-compose logs -f
# Stop the frontend
docker-compose down

```


### Cloud Deployment


```bash
#we need the commands 

    Build Phase 🔨
        Builds Docker images for auth-service and upload-service
        Pushes to Docker Hub with tags: latest and <commit-sha>
        Uses build cache for faster builds

    VM Setup Phase 🖥
        Creates a GCP Compute Engine VM (if it doesn't exist)
        Instance: videotube-services
        Zone: us-central1-a
        Machine: e2-medium (2 vCPU, 4GB RAM)
        OS: Ubuntu 22.04 LTS
        Installs Docker and Docker Compose automatically

    Deployment Phase 
        Creates firewall rules for ports 8081 and 8082
        Copies docker-compose.yml and .env to the VM
        Pulls latest Docker images
        Starts services with docker-compose
        Each service gets its own PostgreSQL database

    Frontend Phase 
        Builds the React frontend with correct API URLs
        Deploys to Google Cloud Storage
        Makes it publicly accessible

```

### Verification

```bash
# Commands to verify deployment worked
# How to check if services are running
# Example health check endpoints
# Test auth service
curl http://<EXTERNAL_IP>:8081/api/v1/auth/healthz

# Test upload service
curl http://<EXTERNAL_IP>:8082/api/v1/upload/healthz
```

## Testing Instructions


## Auth Service Only
```bash
cd services/auth-service
go test ./tests/... -v
```
## Upload Service Only
```bash
cd services/upload-service
go test ./tests/... -v
```
### Unit Tests

```bash
go test ./tests/unit/... -v
```


### Integration Tests

```bash
go test ./tests/integration/... -v
```

### End-to-End Tests

```bash
# Commands to run e2e tests
# How to set up test environment
```
## Performance Tests (requires k6):
```bash
cd tests/performance
k6 run load-test.js
```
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

**YouTube Link**: [Insert your YouTube link here]

**Duration**: [X minutes Y seconds]

**Video Includes**:

- [ ] Project overview and architecture
- [ ] Live demonstration of key features
- [ ] Code walkthrough
- [ ] Build and deployment showcase

## Troubleshooting

### Common Issues

#### Issue 1: [Common problem]

**Symptoms**: discord not fetching messages (To much request to discord API)
**Solution**: Change fetching time in frontend jsx code and/or restart the service : docker compose down, docker compose up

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

| Task/Component                                                      | Assigned To | Status         | Time Spent | Difficulty | Notes       |
| ------------------------------------------------------------------- | ----------- |----------------| ---------- | ---------- | ----------- |
| [Project Setup & Repository]                                         | Oluwatobi/Romain | ✅ Complete     | [1 hours]  | Easy    | 3 folders : Projet / Design / Meetings |
| [Design Document](https://github.com/dat515-2025/Group-20/tree/main/6design)         | Oluwatobi/Romain | ✅ Complete     | [9 hours]  | Medium     | We simplified our initial architecture diagram |
| [Backend API Development](https://github.com/dat515-2025/Group-20/tree/main/7project/services) | Oluwatobi/Romain| 🔄 In Progress | [41 hours]  | Hard       | [Any notes] |
| [Database Setup & Models](https://github.com/dat515-2025/Group-20/tree/main/7project/services) | Oluwatobi/Romain     | ✅ Complete | [X hours]  | Medium     | [Any notes] |
| [Frontend Development](https://github.com/dat515-2025/Group-20/tree/main/7project/frontend)    | Romain/Oluwatobi| ✅ Complete | [44 hours]  | Medium     | [Any notes] |
| [Docker Configuration](https://github.com/dat515-2025/Group-20/blob/main/.github/workflows/deploy.yml)    | Oluwatobi      | 🔄 In Progress | [X hours]  | Easy       | [Any notes] |
| [Cloud Deployment](https://github.com/dat515-2025/Group-20/blob/main/7project/GCP_VM_DEPLOYMENT.md)        | Oluwatobi      | 🔄 In Progress | [15 hours]  | Hard       | [Any notes] |
| [Testing Implementation](https://github.com/dat515-2025/Group-20/tree/main/7project/tests)  | Oluwatobi      | 🔄 In Progress | [7 hours]  | Medium     | [Any notes] |
| [Documentation](https://github.com/dat515-2025/Group-20/blob/main/7project/report.md)           | Romain      | 🔄 In Progress | [5 hours]  | Easy       | [Any notes] |
| [Presentation Video]("""")      | Romain      | ❌ Not Started  | [X hours]  | Medium     | [Any notes] |

**Legend**: ✅ Complete | 🔄 In Progress | ⏳ Pending | ❌ Not Started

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


| **Total** |                     | **[XX.X]** |                                     |

### [Oluwatobi Togun]

| Date    | Activity                            | Hours  | Description                                                                                                                                                              |
|---------|-------------------------------------|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [19/09] | Group creation and design docuent   | [4.0]  | Repository setup, project idea                                                                                                                                           |
| [30/09] | Design document and Database design | [4.0]  | First version of the design doc finished                                                                                                                                 |
| [11/10] | Backend Development                 | [5.0]  | Created user and profile services and Added Jwt and oauth implementation (Google and Microsoft)                                                                          |
| [11/10] | Backend Development                 | [3.0]  | Added some test (Unit, integration and Test) and restructured the code for better readability                                                                            |
| [14/10] | Backend Development                 | [1.5]  | Added swagger implementation for auth services, added basic docker script                                                                                                |
| [14/10] | Backend Development                 | [7.0]  | Added upload service with restructure from auth service, also added the google api call for transcoding.                                                                 |
| [14/10] | Testing                             | [2.0]  | Auth service local testing                                                                                                                                               |
| [19/10] | Frontend                            | [5.0]  | Restructured and optimized frontend design and also made it compatible across devices                                                                                    |
| [21/10] | Frontend                            | [5.0]  | Further optimization of styling and integration to backend                                                                                                               |
| [21/10] | Testing                             | [2.0]  | Testing complete integration flow                                                                                                                                        |
| [23/10] | Cloud Configuration                 | [3.0]  | GCP, Github and docker setup and configuration                                                                                                                           |
| [26/10] | Deployment                          | [12.0] | Github action pipeline, deploying to gcp, added reverse proxy (CADDY) to enable security..  Restructred code to use GCP for secrets and also changed routing on frontend |
| [29/10] | Backend                             | [2.0]  | Changed user privacy flow and implemented thumbnail generation for videos                                                                                                |
| [29/10] | Frontend                            | [3.0]  | Implemented user privacy flow and display  thumbnails of videos now                                                                                                      |

| **Total** |                                     | **[XX.X]** |                                                                                                          |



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
**Last Updated**: 05/11/2025
