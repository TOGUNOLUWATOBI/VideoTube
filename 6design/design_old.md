# Design Document
 
 
 | Field | Value (fill in) |
 | -------------- | ---------------------------- |
 | Project Name | Video streaming service |
 | Team Members | Romain Auchet / Oluwatobi Togun / Kedirdin Keyser |
 | Repository URL | https://github.com/dat515-2025/Group-20 |
 | Version | v0.1 |
 | Last Updated | 2025-09-30 |
 
 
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
 **-report videos**
 
 
 ## 2. Architecture
 
 
 High-level architecture, main components, interactions, and data flow. Include a system diagram.
 
 
 ### 2.1 System diagram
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
 
 
 
 
 User: id, username, email, passwords_hash, avatar_url, created_at
 Video: id, user_id, title, description, status{queued, processing, ready, failed}
 TranscodeJob: id, video_id, status, logs, created_at, updated_at
 Comment: id, video_id, user_id, text, created_at
 Like: id, video_id, user_id, created_at
 Report: id, video_id, user_id, reason, description, status, created_at, resolved_at
 
 
 **Entity Descriptions:** 
 - **Users**: Platform users with authentication credentials and profile information
 - **Videos**: User uploaded videos with metadata, status tracking, and engagement metrics 
 - **Transcode Jobs**: Tracks video processing status and stores URLs for different quality versions 
 - **Comments**: Hierarchical comment system supporting replies (parent_id references comments) 
 - **Likes**: Many-to-many relationship between users and videos for engagement tracking 
 - **Reports**: Content moderation system for flagging inappropriate videos 
 
 
 **Key relationships:** 
 - One User → Many Videos (uploads) 
 - One User → Many Comments (writes) 
 - One Video → Many Comments (receives) 
 - One Video → One Transcode Job (has) 
 - One Comment → Many Comments (nested replies via parent_id) 
 - Users ↔ Videos (Many-to-Many through Likes table)
```mermaid 
erDiagram
    USERS ||--o{ VIDEOS : uploads
    USERS ||--o{ COMMENTS : writes
    USERS ||--o{ LIKES : creates
    USERS ||--o{ REPORTS : submits
    VIDEOS ||--o{ COMMENTS : has
    VIDEOS ||--o{ LIKES : receives
    VIDEOS ||--o{ REPORTS : receives
    VIDEOS ||--|| TRANSCODE_JOBS : has
    COMMENTS ||--o{ COMMENTS : replies_to


    USERS {
        uuid id PK
        string username UK
        string email UK
        string password_hash
        string avatar_url
        timestamp created_at
        timestamp updated_at
    }


    VIDEOS {
        uuid id PK
        uuid user_id FK
        string title
        text description
        enum status
        integer duration_seconds
        bigint views
        string thumbnail_url
        timestamp created_at
        timestamp updated_at
    }


    TRANSCODE_JOBS {
        uuid id PK
        uuid video_id FK
        enum status
        text error_message
        jsonb output_urls
        timestamp created_at
        timestamp updated_at
        timestamp completed_at
    }


    COMMENTS {
        uuid id PK
        uuid video_id FK
        uuid user_id FK
        uuid parent_id FK
        text content
        integer likes_count
        timestamp created_at
        timestamp updated_at
    }


    LIKES {
        uuid id PK
        uuid video_id FK
        uuid user_id FK
        timestamp created_at
    }


    REPORTS {
        uuid id PK
        uuid video_id FK
        uuid user_id FK
        enum reason
        text description
        enum status
        timestamp created_at
        timestamp resolved_at
    }
```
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
 |Gin Framework | Go HTTP router | Fastest Go web framework, middleware support, JSON validation, simple API | Echo, Fiber, Chi|
 |GORM | Go ORM | Type-safe database operations, auto-migrations, PostgreSQL support, reduces boilerplate | sqlx, Ent, raw SQL|
 |PostgreSQL | Database stack | ACID compliance, excellent performance for comments/videos, JSON support, proven reliability | MySQL, MongoDB, MariaDB|
 |Google Cloud Storage (GCS) | Video object storage | High durability and availability (99.999999999%), direct browser upload, CDN integration, lifecycle policies | AWS S3, Azure Blob, MinIO|
 |Google Cloud Platform (GCP) | Production cloud | $300 free credit, free student account, integrated video services, managed infrastructure, educational pricing | AWS, Azure, DigitalOcean|
 |Cloud Run | Container hosting | Serverless auto-scaling, pay-per-use, no cluster management, perfect for microservices | GKE (Kubernetes), Compute Engine, App Engine|
 |Cloud SQL (PostgreSQL) | Database(Managed) | Automated backups, high availability, automatic patching, point-in-time recovery | Self-hosted PostgreSQL, AlloyDB|
 |Cloud Load Balancer | API Gateway / Load balancer | Distributes traffic across microservices, HTTPS termination, health checks, auto-scaling support | Nginx, Kong, AWS ALB|
 |Video Intelligence API / Transcoder API | Video processing | Managed transcoding to 360p/480p/720p, thumbnail generation, format conversion | FFmpeg (self-hosted), AWS MediaConvert|
 |Cloud Armor | DDoS protection & WAF | Layer 7 filtering, rate limiting, protects against attacks, IP blocking | Cloudflare WAF, AWS Shield|
 |Secret Manager | Credentials storage | Encrypted secrets, versioning, IAM integration, secure API keys/passwords | Environment variables, HashiCorp Vault|
 |Docker | Containerization | Consistent environments across dev/prod, easy deployment, industry standard | Podman, bare metal|
 |Docker Compose | Local orchestration | Multi-container setup for local development, easy microservices testing | Kubernetes (overkill locally), manual containers|
 |GitHub | Version control & collaboration | Free for students, issue tracking, code review, Actions CI/CD integration | GitLab, Bitbucket|
 |GitHub Actions | CI/CD pipeline | Free for public repos, integrated with GitHub, automated testing/deployment | Jenkins, GitLab CI, CircleCI|
 |Terraform | Infrastructure as Code | Declarative GCP resource management, version-controlled infrastructure, reproducible deployments | Pulumi, CloudFormation, manual console|
 |Docker Hub / GCR | Container registry | Stores Docker images, integrates with CI/CD, automatic builds | GitHub Container Registry, self-hosted registry|
 |Go testing package | Unit testing | Built into Go, table-driven tests, fast execution, benchmarking support | Testify, Ginkgo|
 |testcontainers-go | Integration testing | Real PostgreSQL/Redis in isolated containers for tests, no mocking needed | Mocked databases, shared test DB|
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
