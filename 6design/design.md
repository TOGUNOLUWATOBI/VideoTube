# Design Document
 
 
 | Field | Value (fill in) |
 | -------------- | ---------------------------- |
 | Project Name | Video streaming service |
 | Team Members | Romain Auchet / Oluwatobi Togun |
 | Repository URL | https://github.com/dat515-2025/Group-20 |
 | Version | v0.2 |
 | Last Updated | 2025-11-14 |
 


## 1. Overview

- **Problem statement:**  
  We build a cloud-native video streaming service that lets users upload, process, and stream videos reliably at scale. The product includes an integrated comments experience for near real-time interaction.

- **Target users / personas:**  
  - Casual viewers who want responsive playback and community discussion.  
  - Content creators who upload and manage videos.  
  - Community members who want fast answers and conversational discussion.

- **Primary objectives:**  
  - Fast, reliable video delivery using a managed CDN.  
  - Automatic, managed transcoding to produce multi-bitrate outputs.  
  - Seamless upload flow with signed URLs.  
  - Community interaction via comments service.  
  - Clear separation of concerns with small Go microservices.

- **Non-goals:**  
  - Automated content moderation / DMCA.  
  - Ads platform.  
  - Full automated content classification.

- **Key features:**  
  - Video upload with server-created stub + signed URL.  
  - Managed transcoding (GCP Transcoder).  
  - CDN-backed playback.  
  - Video metadata stored in PostgreSQL.  
  - Comment service for messaging and channels.

---

 
 
 ## 2. Architecture
 
 
 High-level architecture, main components, interactions, and data flow. Include a system diagram.
 
 
 ### 2.1 System diagram
```mermaid
flowchart TB
    USER[User<br/>Web Browser]

    subgraph Frontend["Frontend Layer"]
        FE[React Application<br/>Vite + React Router]
    end

    subgraph Backend["Backend Services Layer"]
        SERVICES[Microservices<br/>Auth, Upload, Comment]
    end

    subgraph Storage["Storage & Database Layer"]
        DB[(PostgreSQL<br/>Databases)]
        STORAGE[Google Cloud Storage<br/>Video Files]
    end

    subgraph ThirdParty["3rd Party APIs"]
        APIS[External Services<br/>OAuth, Discord, Transcoder, Email]
    end

    USER <-->|HTTPS| FE
    FE <-->|REST API| SERVICES
    SERVICES <-->|Query/Store| DB
    SERVICES <-->|Upload/Stream| STORAGE
    SERVICES <-->|Integrate| APIS
```
Detailed Diagram
```mermaid
flowchart TB
    %% Frontend
    FE[Frontend<br/>React + Vite<br/>Port: 80/443]

    %% Backend Services
    AUTH[Auth Service<br/>Go/Gin<br/>Port: 8081]
    UPLOAD[Upload Service<br/>Go/Gin<br/>Port: 8082]
    COMMENT[Comment Service<br/>Go<br/>Port: 18080]

    %% Databases
    AUTHDB[(Auth DB<br/>PostgreSQL)]
    UPLOADDB[(Upload DB<br/>PostgreSQL)]
    COMMENTDB[(Comment DB<br/>PostgreSQL)]

    %% External Services - Auth Specific
    GOOGLE[Google OAuth]
    MICROSOFT[Microsoft OAuth]

    %% External Services - Upload Specific
    GCS[Google Cloud Storage<br/>Video Storage]
    TRANSCODER[Google Transcoder API<br/>Video Processing]

    %% External Services - Comment Specific
    DISCORD[Discord API<br/>Comments Backend]

    %% Shared Services
    SECRETS[GCP Secret Manager<br/>Shared Configuration]
    PROM[Prometheus<br/>Metrics Collection<br/>Port: 9090]
    GRAFANA[Grafana<br/>Visualization<br/>Port: 3000]

    %% Frontend to Services
    FE <--> AUTH
    FE <--> UPLOAD
    FE <--> COMMENT

    %% Services to Databases
    AUTH <--> AUTHDB
    UPLOAD <--> UPLOADDB
    COMMENT <--> COMMENTDB

    %% Auth Service Connections
    AUTH <--> GOOGLE
    AUTH <--> MICROSOFT

    %% Upload Service Connections
    UPLOAD <--> GCS
    UPLOAD <--> TRANSCODER
    TRANSCODER <--> GCS

    %% Comment Service Connections
    COMMENT <--> DISCORD

    %% Shared Secret Manager Connections
    SECRETS <--> AUTH
    SECRETS <--> UPLOAD
    SECRETS <--> COMMENT

    %% Monitoring Connections
    AUTH -.-> PROM
    UPLOAD -.-> PROM
    COMMENT -.-> PROM
    PROM <--> GRAFANA


```
- Components and responsibilities: What does each box do?
 - web UI: user interface => comments, search, upload, video playback;
 - Auth service: users identity verification and profile management
 - Comment service: Service for comments and subcomments
 - Upload service: Service for uploading images and also triggering Transcoder for video processing
 - video service: Service for retrieving video url and video metadata 
 - Transcoding service (Transcoder) : Service Provider Transcoder for converting images into different formats and qualities
 - Object storage: Resource for object (Videos) storage
 - PostgreSql: Relational Database for saving information on comments, video and users 
 - CDN: Content Delivery Network that serves videos for users at different(edge) locations 
 - API Gateway: Serves as Entry point for our different services
 
 
 - Data flow: How does data move between components?
 Auth service uses the data from Postgresql.
 Upload service stores video metadata in Postgresql and row video in Object storage. Transcoding service updates metadata and uploads the processed video in the object storage. Crud comment data move between Postgresql and the comment service.Video metadata move between video service and Postgresql. Video service gets video url from Object storage. 
 Object storage serves the video via the CDN that stream to the webUI
 - State management: Where is state stored (DB, cache, object store)?
 Object Storage : raw and transcoded videos 
 Postsqrl : User id…; metadata => comments, title, url, view, likes
 - External dependencies: APIs, third-party services, webhooks.
 
 
 ### 2.2 Data model (if applicable)
 
 
 - Core entities and relationships (ER sketch or brief description).
 - Example records or schemas (link to files or include concise snippets).
 
 
 
 
 # Data model


## Core entities and relationships (brief description)

### Entities

* **User** — Represents an authenticated user. Primary key: `id` (UUID). Holds identity data (username, email), authentication fields (password hash), social provider info, and verification/reset tokens.

* **Video** — Represents an uploaded video file and its metadata. Primary key: `id` (UUID). Each video belongs to exactly one user (`user_id`). Videos maintain lifecycle status (`queued`, `processing`, `ready`, `failed`) and metadata (filename, size, duration, format, resolution, thumbnail URL). Field names and types  (e.g. `Filename`, `OriginalURL`, `Status`, `IsPublic`, `FileSize`, etc.).

* **TranscodeJob** — Represents a transcoding job associated 1:1 with a Video. Primary key: `id` (UUID). Fields and names (`VideoID`, `GoogleJobID`, `GoogleJobName`, `Status`, `Progress`, `ErrorMsg`, `URLs` which holds a `TranscodedURLs` JSON, timestamps like `StartedAt` and `FinishedAt`).

* **TranscodedURLs** *(value object stored as JSON)* — Holds URLs for multiple quality variants : `HD1080`, `HD720`, `SD480`, `SD360`, and `Thumbnail`.

* **VideoChannel** —  a lightweight mapping that uses `VideoTitle` as the primary key and `ChannelID` as the other column. The struct is:

```go
type VideoChannel struct {
  VideoTitle string `gorm:"primaryKey"`
  ChannelID  string
}
```


### Relationships

* **User 1 — N Video**: A user can upload multiple videos. `videos.user_id` → `users.id`.
* **Video 1 — 0..1 TranscodeJob**: Each video can have at most one TranscodeJob; modeled as 1:1 using `transcode_jobs.video_id` unique FK to `videos.id` 
* **Video — VideoChannel**: Videos are associated to channels using the video title. 

Service boundary note: each bounded context/service has its own DB. 

---

## Example records (concise JSON snippets)

### User (example)

```json
{
  "id": "d5b8c2f4-3a9f-4b2c-9a25-0a6e1f8bf1e7",
  "username": "alice",
  "email": "alice@example.com",
  "avatar_url": "https://cdn.example.com/avatars/alice.png",
  "provider": "local",
  "email_verified": true,
  "created_at": "2025-11-01T10:12:33Z"
}
```

### Video (example)

```json
{
  "id": "7f9d3b1e-2f7b-4a46-9f0e-8c3f2a1b9b77",
  "user_id": "d5b8c2f4-3a9f-4b2c-9a25-0a6e1f8bf1e7",
  "title": "Holiday Trip",
  "description": "Short clip from the mountain trip",
  "filename": "holiday_trip.mov",
  "original_url": "https://storage.example.com/uploads/holiday_trip.mov",
  "status": "processing",
  "is_public": false,
  "file_size": 124512000,
  "duration": 82,
  "format": "mov",
  "resolution": "1920x1080",
  "thumbnail_url": "https://cdn.example.com/thumbs/7f9d3b1e.jpg",
  "created_at": "2025-11-10T08:00:00Z"
}
```

### TranscodeJob (example)

```json
{
  "id": "b3a8e6f2-6c1a-46b8-ae3d-2d1f4a9c6e21",
  "video_id": "7f9d3b1e-2f7b-4a46-9f0e-8c3f2a1b9b77",
  "google_job_id": "projects/123/locations/us-central1/jobs/abcd1234",
  "status": "running",
  "progress": 45,
  "urls": {
    "hd_1080": "https://cdn.example.com/videos/7f9d3b1e/1080p.mp4",
    "hd_720": "https://cdn.example.com/videos/7f9d3b1e/720p.mp4",
    "thumbnail": "https://cdn.example.com/videos/7f9d3b1e/thumb.jpg"
  },
  "started_at": "2025-11-10T08:02:00Z"
}
```

### TranscodedURLs (stored as JSON in the TranscodeJob record)

```json
{
  "hd_1080": "https://cdn.example.com/videos/7f9d3b1e/1080p.mp4",
  "hd_720": "https://cdn.example.com/videos/7f9d3b1e/720p.mp4",
  "sd_480": "https://cdn.example.com/videos/7f9d3b1e/480p.mp4",
  "sd_360": "https://cdn.example.com/videos/7f9d3b1e/360p.mp4",
  "thumbnail": "https://cdn.example.com/videos/7f9d3b1e/thumb.jpg"
}
```

### VideoChannel (example) 

```json
{
  "video_title": "Holiday Trip",
  "channel_id": "11251556655645465"
}
```



## ER diagram 

```mermaid
erDiagram
USERS {
string id PK
string username
string email
}


VIDEOS {
string id PK
string user_id FK
string title
string filename
string status
}


TRANSCODE_JOBS {
string id PK
string video_id FK
string google_job_id
string status
string urls
}


VIDEO_CHANNELS {
string video_title PK
string channel_id
}


USERS ||--o{ VIDEOS : uploads
VIDEOS ||--|| TRANSCODE_JOBS : has
```

---


### 2.3 APIs (REST/gRPC/GraphQL)
 
 
 - Interface style and rationale.
 - Link to OpenAPI/Proto files, or list a few key endpoints/RPCs.
 API Type: RESTful HTTP/JSON API (Simplicity and browser friendly)
 Authentication: Using Json Web Tokens(JWTs)
 
 
 - Interface style: RESTful HTTP/JSON.  
- Auth via JWT.

### Auth Service

| Endpoint | Method | Description |
|----------|--------|------------|
| /api/v1/auth/signup | POST | User registration |
| /api/v1/auth/login | POST | User login |
| /api/v1/auth/profile | GET | Get user profile |
| /api/v1/auth/verify-email | POST | Verify user email |
| /api/v1/auth/forgot-password | POST | Request password reset |
| /api/v1/auth/reset-password | POST | Reset password |
| /api/v1/auth/refresh | POST | Refresh JWT |
| /api/v1/auth/google/login | GET | Google OAuth login |
| /api/v1/auth/google/callback | GET | Google OAuth callback |
| /api/v1/auth/microsoft/login | GET | Microsoft OAuth login |
| /api/v1/auth/microsoft/callback | GET | Microsoft OAuth callback |

### Upload Service

| Endpoint | Method | Description |
|----------|--------|------------|
| /api/v1/upload/video | POST | Upload a single video |
| /api/v1/upload/videos | POST | Upload multiple videos |
| /api/v1/upload/public-videos | GET | List public videos |
| /api/v1/upload/video/:id | GET | Get video metadata |
| /api/v1/upload/video/:id/stream-urls | GET | Get streaming URLs |
| /api/v1/upload/video/:id | DELETE | Delete video |

### Comment Service

| Endpoint | Method | Description |
|----------|--------|------------|
| /api/v1/comment/messages | GET | List messages |
| /api/v1/comment/messages?topic=:topic | GET | List messages by topic |
| /api/v1/comment/messages?channel_id=:id | GET | List messages by channel |
| /api/v1/comment/create-channel | POST | Create new channel |
| /api/v1/comment/channel-by-title?title=:title | GET | Get channel by title |
| /api/v1/comment/send-message | POST | Send a message |
| /api/v1/comment/health | GET | Health check |

---
 
 
 
 ## 3. Technologies
 
 
 List the cloud services, libraries, and tools you will use and why.
 
 
 | Technology / Service | Role / Where Used | Why chosen (brief) | Alternatives considered |
 | -------------------- | ----------------- | ------------------ | ----------------------- |
 |JavaScript (React) | Frontend UI | Component-based architecture, efficient re-rendering, large ecosystem, team familiarity | Vue.js, Angular, Vanilla JS|
 |Go | Backend language | Best for lightweight, fast, cloud-native microservices | Node.js, C#, Java, Python|
 |Microservices Architecture | System design | Easier managing for 3-man team (different people handle different services), independent scaling, fault isolation | Monolithic architecture |
 |PostgreSQL | Database stack | ACID compliance, excellent performance for comments/videos, JSON support, proven reliability | MySQL, MongoDB, MariaDB|
 |Google Cloud Storage (GCS) | Video object storage | High durability and availability (99.999999999%), direct browser upload, CDN integration, lifecycle policies | AWS S3, Azure Blob, MinIO|
 |Google Cloud Platform (GCP) | Production cloud | $300 free credit, free student account, integrated video services, managed infrastructure, educational pricing | AWS, Azure, DigitalOcean|
 |Cloud Run | Container hosting | Serverless auto-scaling, pay-per-use, no cluster management, perfect for microservices | GKE (Kubernetes), Compute Engine, App Engine|
 |Cloud SQL (PostgreSQL) | Database(Managed) | Automated backups, high availability, automatic patching, point-in-time recovery | Self-hosted PostgreSQL, AlloyDB|
 |Cloud Load Balancer | API Gateway / Load balancer | Distributes traffic across microservices, HTTPS termination, health checks, auto-scaling support | Nginx, Kong, AWS ALB|
 |Video Intelligence API / Transcoder API | Video processing | Managed transcoding to 360p/480p/720p, thumbnail generation, format conversion | FFmpeg (self-hosted), AWS MediaConvert|
 |Cloud Armor | DDoS protection & WAF | Layer 7 filtering, rate limiting, protects against attacks, IP blocking | Cloudflare WAF, AWS Shield|
 |Secret Manager | Credentials storage | Encrypted secrets, versioning, IAM integration, secure API keys/passwords | Environment variables, HashiCorp Vault|
 |GitHub | Version control & collaboration | Free for students, issue tracking, code review, Actions CI/CD integration | GitLab, Bitbucket|
 |Terraform | Infrastructure as Code | Declarative GCP resource management, version-controlled infrastructure, reproducible deployments | Pulumi, CloudFormation, manual console|
 |Docker Hub / GCR | Container registry | Stores Docker images, integrates with CI/CD, automatic builds | GitHub Container Registry, self-hosted registry|
 |SonarQube / SonarCloud | Code quality analysis | Detects bugs, security vulnerabilities, code smells, test coverage tracking | CodeClimate, manual code review|
 |Cloud Logging (Stackdriver) | Centralized logging | Automatic log collection from Cloud Run, query language, long retention | ELK Stack, self-hosted Loki|
 |Cloud Monitoring | Metrics & alerting | Pre-built dashboards, custom metrics, uptime checks, alerting policies | Prometheus + Grafana, Datadog|
 |Cloud Trace | Distributed tracing | Traces requests across microservices, identifies bottlenecks, latency analysis | Jaeger, Zipkin|
 
 
 Notes:
 
 
 - Languages & frameworks (e.g., Go, Node, Python; Gin, Fiber, Echo).
 - Cloud provider and managed services (compute, DB, storage, messaging).
 - CI/CD, IaC, containerization.
 
 
 ## 4. Deployment

### Deployment Strategy and Infrastructure Requirements

**Environments:**

- **Dev:**  
  Services run locally using Docker Compose for rapid development and testing.  
  Developers can iterate without deploying to the cloud.

- **Staging:**  
  Pre-production environment on GCP Kubernetes for integration tests and feature validation before production deployment.  
  Access is restricted to team members for internal testing.

- **Prod:**  
  Production environment on GCP Kubernetes.  
  Services are accessible via a secure HTTPS Ingress and videos are delivered through a CDN for fast and reliable streaming.

**Runtime Platform:**  
- Backend and frontend containerized using **Docker**.  
- Orchestration and deployment with **Kubernetes (GKE)**.  
- CI/CD automated via **GitHub Actions**.  
- Cloud services managed by **Google Cloud Platform (Cloud Storage, Cloud Run, Transcoder API, Cloud SQL for PostgreSQL)**.

**Configuration & Secrets:**  
- Secrets are managed via **GitHub Secrets** in the CI/CD pipeline.  
- Environment variables are injected into Kubernetes pods using **Secrets** and **ConfigMaps**.  
- `.env` files are used only for local development and are **never committed** to GitHub.

**Build & Release:**  
- Docker images are built via GitHub Actions.  
- Each service image is tagged with: `latest`, `version timestamp`, and `short SHA` for tracking.  
- Images are pushed to **Docker Hub** or **Google Container Registry (GCR)**.  
- Kubernetes manifests (Deployments, Services, Ingress) are applied automatically via GitHub Actions.  
- Database migrations are applied using **GORM** at backend service startup if needed.

**Deployment Steps (Summary):**  
1. Build Docker images locally or via CI.  
2. Push images to Docker Hub or GCR.  
3. Deploy backend services to **Kubernetes (GKE)**.  
4. Deploy frontend to CDN or static hosting via Ingress.  
5. Update database schema if necessary.  
6. Set environment variables and secrets in the runtime environment.  
7. Run **smoke tests** to verify all services are functioning correctly.

**Scaling Strategy:**  
- **Horizontal scaling** for backend services via Kubernetes Deployments (multiple replicas).  
- **Autoscaling** based on CPU and memory usage using Kubernetes HPA (Horizontal Pod Autoscaler).  
- Frontend served via CDN for fast, scalable delivery.  
- Storage and Transcoder services are managed by GCP, providing automatic scaling as demand increases.

 ---
 
 
 ## Optional Sections
 
 
 Include the sections below as applicable to your project.
 
 
 ### Security
 
 
 - Authn/Authz model; data protection; TLS/HTTPS; secrets handling; dependency scanning.
 
 
 ### Scalability
 
 
 - Expected load; performance targets; bottlenecks; caching; rate limits.
 
 
 ### Monitoring & Logging
 
 
 - Health checks; logs; metrics (e.g., Prometheus); dashboards; alerting.
 
 
 ### Disaster Recovery
 - Backups; restore procedures; RPO/RTO targets; failure scenarios.
 
 
 ### Cost Analysis
 - Main cost drivers; pricing model; cost-saving measures; budget estimate.
 limited quality (720p) for videos
 
 
 ### References
 
 
 - Links to papers, docs, blog posts, prior art, and any external resources.
 --
 ## Change Log
 
 
 - v0.1 – Initial draft
 - v0.2 – Architecture updated to match implementation
 - v1.0 – Final version reflecting delivered system
