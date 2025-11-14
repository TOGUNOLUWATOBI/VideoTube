# Design Document
 
 
 | Field | Value (fill in) |
 | -------------- | ---------------------------- |
 | Project Name | Video streaming service |
 | Team Members | Romain Auchet / Oluwatobi Togun |
 | Repository URL | https://github.com/dat515-2025/Group-20 |
 | Version | v0.2 |
 | Last Updated | 2025-11-13 |
 
 
 ## 1. Overview
 
 
 - Problem statement: What problem are you solving? 
 **We want to create a video streaming service that meets the ever-high demand for video content available online. We want to try to get a comment section that feel alive and not just feedbacks on the video but questions about the topic that can easily be answered in real time with a discord api**
 
 
 - Target users / personas: Who benefits from this? 
 **People looking for information or entertainment. People who wants to share videos. People who wants interactions with the community or quick responses**
 
 
 - Primary objectives:
 **-accessibility for everyone** 
 **-possibility to interact with other people** 
 **-intuitive uploading system**
 
 
 - Non-goals: What is explicitly out of scope? 
 **-automatized verification of the content** 
 **-dmca implementation** 
 **-ads implementation**
 
 
 - Key features: Short bullet list of core functionality. 
 **-uploading video** 
 **-user profile** 
 **-watch Videos** 
 **-possibility to comment videos** 

 
 
 ## 2. Architecture
 
 
 High-level architecture, main components, interactions, and data flow. Include a system diagram.
 
 
 ### 2.1 System diagram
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

This document represents that exact shape and naming: `video_title` is the primary key for the `video_channels` table (lowercased as in SQL examples below) and is the column used to map to videos by title.

### Relationships

* **User 1 — N Video**: A user can upload multiple videos. `videos.user_id` → `users.id`.
* **Video 1 — 0..1 TranscodeJob**: Each video can have at most one TranscodeJob; modeled as 1:1 using `transcode_jobs.video_id` unique FK to `videos.id` (names match your implementation).
* **Video — VideoChannel**: Videos are associated to channels using the video title. `video_channels.video_title` maps to `videos.title`. The `video_channels` table uses `video_title` as its primary key per your implementation.

Service boundary note: each bounded context/service has its own DB. This document still uses the exact column names and types from your code; you can decide whether to enforce DB-level foreign keys across services or keep them as application-level UUID/title references.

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
  "channel_id": "travel-vlogs"
}
```

---

## Concise SQL schema (PostgreSQL-style examples)

> Names and column types follow your GORM struct field names converted to snake_case for SQL.

```sql
CREATE TABLE users (
  id UUID PRIMARY KEY,
  username VARCHAR(255) UNIQUE NOT NULL,
  email VARCHAR(255) UNIQUE NOT NULL,
  password_hash VARCHAR(255),
  avatar_url VARCHAR(255),
  provider VARCHAR(50),
  provider_id VARCHAR(255),
  email_verified BOOLEAN DEFAULT false,
  email_verify_token VARCHAR(255),
  password_reset_token VARCHAR(255),
  password_reset_expiry TIMESTAMP,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE videos (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL,
  title VARCHAR(255) NOT NULL,
  description TEXT,
  filename VARCHAR(255) NOT NULL,
  original_url VARCHAR(500),
  status VARCHAR(50) NOT NULL DEFAULT 'queued',
  is_public BOOLEAN NOT NULL,
  thumbnail_url VARCHAR(500),
  file_size BIGINT NOT NULL,
  duration BIGINT,
  format VARCHAR(50),
  resolution VARCHAR(50),
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now(),
  CONSTRAINT fk_videos_user FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE transcode_jobs (
  id UUID PRIMARY KEY,
  video_id UUID UNIQUE NOT NULL,
  google_job_id VARCHAR(255) UNIQUE,
  status VARCHAR(50) NOT NULL DEFAULT 'pending',
  progress INTEGER DEFAULT 0,
  error_msg TEXT,
  urls JSONB,
  google_job_name VARCHAR(500),
  location VARCHAR(100),
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now(),
  started_at TIMESTAMP,
  finished_at TIMESTAMP,
  CONSTRAINT fk_transcode_video FOREIGN KEY (video_id) REFERENCES videos(id)
);

CREATE TABLE video_channels (
  video_title VARCHAR(255) PRIMARY KEY,
  channel_id VARCHAR(255) NOT NULL
);
```

---

## ER diagram 

```mermaid
erDiagram
  USERS {
    UUID id PK
    varchar username
    varchar email
  }

  VIDEOS {
    UUID id PK
    UUID user_id FK
    varchar title
    varchar filename
    varchar status
  }

  TRANSCODE_JOBS {
    UUID id PK
    UUID video_id FK UNIQUE
    varchar google_job_id
    varchar status
    jsonb urls
  }

  VIDEO_CHANNELS {
    varchar video_title PK
    varchar channel_id
  }

  USERS ||--o{ VIDEOS : "uploads"
  VIDEOS ||--|| TRANSCODE_JOBS : "has"
  VIDEOS ||--o{ VIDEO_CHANNELS : "mapped-to-by-title"
```

---

## Notes

* The document mirrors your code exactly: field names, struct names, and the `VideoChannel` primary key being `VideoTitle` are preserved faithfully.
* I have not applied or included any alternative naming or recommendations in this document per your instruction.

If you want, I can now:

* export the Mermaid diagram as PNG/SVG (exact rendering), or
* generate DDL for a specific RDBMS variant using these exact names,
* or add a compact CSV or JSON file with the example records.

Tell me which of those (if any) you want next.

### 2.3 APIs (REST/gRPC/GraphQL)
 
 
 - Interface style and rationale.
 - Link to OpenAPI/Proto files, or list a few key endpoints/RPCs.
 API Type: RESTful HTTP/JSON API (Simplicity and browser friendly)
 Authentication: Using Json Web Tokens(JWTs)
 
 
 Auth:
 POST /api/v1/auth/signup
 POST /api/v1/auth/login
 POST /api/v1/auth/refresh
 POST /api/v1/user/get-profile
 Videos:
 POST /api/v1/videos -> create video stub + signed upload URL
 POST /api/v1/videos/:id/commit -> confirm upload
 GET /api/v1/videos/:id -> video metadata
 GET /api/v1/videos?search=&sort= -> listing
 PATCH /api/v1/videos/:id -> update title/description
 Engagement:
 GET /api/v1/videos/:id/comments
 POST /api/v1/videos/:id/comments
 POST /api/v1/videos/:id/report
 POST /api/v1/videos/:id/like / DELETE/api/videos/:id/like
 
 
 
 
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
 
 
 Describe the deployment strategy and infrastructure requirements.
 - Environments: dev / staging / prod (if applicable).
 dev : 
 staging : 
 prod :
 - Runtime platform: Docker, Compose, Kubernetes, serverless, PaaS.
 - Configuration & secrets: Env vars, secret manager, .env files (never commit secrets).
 - Build & release: How artifacts are built; link to CI/CD if used.
 - Deployment steps: Summarize here; full, reproducible steps must be in report.md.
 Build Docker images locally or via CI.
 Push images to Docker Hub or GCR.
 Deploy backend services to Cloud Run or VMs.
 Deploy frontend to static hosting or CDN.
 Update DB schema if needed (via GORM migrations).
 Set environment variables / secrets in the runtime environment.
 Run smoke tests to confirm deployment.
 
 
 - Scaling strategy: Horizontal/vertical scaling, autoscaling triggers.
 
 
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
