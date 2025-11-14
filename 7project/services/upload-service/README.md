# Upload Service

A production-ready video upload and transcoding microservice built with Go (Golang) and the Gin framework. This service handles video uploads, storage management, transcoding orchestration, and serves processed video content with multiple quality options.

## Architecture

The service follows a clean architecture pattern with clear separation of concerns:

```
upload-service/
├── api/                    # API routing configuration
│   └── router.go          # Route definitions and middleware setup
├── config/                # Configuration management
│   └── config.go          # Environment and GCP Secret Manager integration
├── controllers/           # HTTP request handlers
│   ├── upload_controller.go   # Video upload endpoints
│   └── responses.go           # Standardized API responses
├── database/              # Database connection and migrations
│   └── database.go        # GORM initialization and auto-migration
├── middleware/            # HTTP middleware
│   ├── auth.go           # JWT authentication middleware
│   └── prometheus.go     # Metrics collection middleware
├── models/               # Data models
│   ├── video.go         # Video metadata model
│   └── transcode_job.go # Transcoding job tracking model
├── repositories/         # Data access layer
│   ├── video_repository.go        # Video CRUD operations
│   └── transcode_job_repository.go # Transcode job operations
├── services/            # Business logic layer
│   ├── upload_service.go       # Core upload logic
│   ├── storage_service.go      # GCS integration
│   ├── transcoder_service.go   # Google Transcoder API
│   └── job_poller_service.go   # Job status polling
├── secrets/             # GCP Secret Manager client
├── tests/               # Test suites
│   ├── unit/           # Unit tests
│   ├── integration/    # Integration tests
│   └── api/            # API tests
├── docs/                # Swagger/OpenAPI documentation (auto-generated)
├── main.go              # Application entry point
├── Dockerfile           # Multi-stage Docker build
├── docker-compose.yml   # Local development setup
└── start-with-gcp.sh    # GCP deployment bootstrap script
```

## Features

### Video Upload & Management
- **Video Upload** - Upload video files with metadata (title, description)
- **Multiple Format Support** - MP4, AVI, MOV, MKV, WebM, FLV
- **Large File Handling** - Support for files up to 2GB
- **Progress Tracking** - Real-time upload progress monitoring
- **Video Listing** - Get user's uploaded videos with filtering
- **Video Deletion** - Remove videos and associated storage

### Cloud Integration
- **Google Cloud Storage** - Scalable video file storage
- **Google Transcoder API** - Cloud-based video transcoding
- **Multi-Quality Output** - Automatic generation of 1080p, 720p, 480p, 360p versions
- **Adaptive Streaming** - HLS/DASH compatible outputs
- **CDN Ready** - Signed URLs for secure content delivery

### Video Processing
- **Automatic Transcoding** - Queue-based processing workflow
- **Status Tracking** - Real-time transcoding progress (queued, processing, ready, failed)
- **Webhook Support** - Transcoding completion notifications
- **Job Polling** - Background service for job status updates
- **Error Handling** - Comprehensive error recovery and retry logic

### Security Features
- **JWT Authentication** - Secure endpoint protection
- **User Isolation** - Users can only access their own videos
- **File Validation** - Type, size, and format validation
- **Signed URLs** - Time-limited access to video content
- **CORS Protection** - Configurable cross-origin resource sharing
- **Input Sanitization** - Request validation and sanitization

### Observability
- **Prometheus Metrics** - Built-in metrics endpoint for monitoring
- **Swagger/OpenAPI Docs** - Auto-generated API documentation
- **Health Check Endpoint** - Service health monitoring
- **Structured Logging** - Comprehensive logging for debugging

### Production-Ready
- **GCP Secret Manager Integration** - Secure secret management
- **PostgreSQL Database** - Production database with GORM ORM
- **Docker Support** - Multi-stage Docker builds for optimal image size
- **Kubernetes Ready** - Designed for containerized deployment
- **Environment-based Configuration** - Supports local dev, staging, and production

## Getting Started

### Prerequisites

- **Go 1.24+** - [Install Go](https://golang.org/doc/install)
- **PostgreSQL 15+** - For production/local development
- **Docker & Docker Compose** - For containerized development
- **Google Cloud Account** - For storage and transcoding services
- **gcloud CLI** - For GCP deployment (optional)

### Local Development Setup

#### Option 1: Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   cd /path/to/Group-20/7project/services/upload-service
   ```

2. **Set up Google Cloud credentials**
   ```bash
   # Create secrets directory
   mkdir -p secrets
   
   # Copy your GCP service account key
   cp /path/to/your-service-account-key.json secrets/dat-515-475115-9a1ae9f51a6e.json
   
   # Set environment variable for credentials
   export GOOGLE_APPLICATION_CREDENTIALS_JSON=$(cat secrets/dat-515-475115-9a1ae9f51a6e.json)
   ```

3. **Start the service with Docker Compose**
   ```bash
   docker-compose up --build
   ```

   This will:
   - Start a PostgreSQL database on port 5433
   - Build and run the upload service on port 8082
   - Automatically run database migrations
   - Mount GCP credentials for cloud services

4. **Access the service**
   - API: http://localhost:8082
   - Swagger UI: http://localhost:8082/swagger/index.html
   - Health Check: http://localhost:8082/api/v1/upload/healthz
   - Metrics: http://localhost:8082/metrics

#### Option 2: Running Locally (Without Docker)

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up PostgreSQL database**
   ```bash
   # Create a database
   createdb upload_db
   ```

3. **Set up Google Cloud**
   ```bash
   # Authenticate with Google Cloud
   gcloud auth application-default login
   
   # Set your project ID
   export GOOGLE_PROJECT_ID="your-project-id"
   
   # Create a GCS bucket
   gsutil mb gs://your-bucket-name
   ```

4. **Create a .env file**
   ```bash
   cp .env.example .env
   ```

   Edit `.env` with your configuration:
   ```env
   PORT=8082
   DATABASE_URL=postgres://user:password@localhost:5432/upload_db?sslmode=disable
   JWT_SECRET=your-super-secret-jwt-key
   AUTH_SERVICE_URL=http://localhost:8081
   
   # Google Cloud Configuration
   GOOGLE_PROJECT_ID=your-gcp-project-id
   GOOGLE_BUCKET_NAME=your-bucket-name
   GOOGLE_REGION=us-central1
   TRANSCODER_LOCATION=us-central1
   GOOGLE_APPLICATION_CREDENTIALS=/path/to/service-account-key.json
   
   # File Upload Configuration
   MAX_FILE_SIZE=2147483648  # 2GB
   ALLOWED_FORMATS=.mp4,.avi,.mov,.mkv,.webm,.flv
   ```

5. **Generate Swagger documentation**
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   swag init --parseDependency
   ```

6. **Run the service**
   ```bash
   go run main.go
   ```

## Configuration

The service uses a hierarchical configuration system:

1. **GCP Secret Manager** (Production) - Highest priority
2. **Environment Variables** (Development/Staging)
3. **Default Values** (Testing)

### Required Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `PORT` | HTTP server port | `8082` |
| `DATABASE_URL` | PostgreSQL connection string | `postgres://user:pass@host:5432/db?sslmode=disable` |
| `JWT_SECRET` | Secret key for JWT validation | `supersecretkey123` |
| `GOOGLE_PROJECT_ID` | GCP project ID | `my-project-12345` |
| `GOOGLE_BUCKET_NAME` | GCS bucket for video storage | `my-video-bucket` |

### Optional Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `AUTH_SERVICE_URL` | Auth service endpoint | `http://localhost:8081` |
| `GOOGLE_REGION` | GCS bucket region | `us-central1` |
| `TRANSCODER_LOCATION` | Transcoder API location | `us-central1` |
| `MAX_FILE_SIZE` | Maximum upload size in bytes | `2147483648` (2GB) |
| `ALLOWED_FORMATS` | Allowed video file extensions | `.mp4,.avi,.mov,.mkv,.webm,.flv` |
| `UPLOAD_TIMEOUT` | Upload timeout in seconds | `300` |

### GCP Secret Manager

For production deployment, secrets are stored in GCP Secret Manager:

- `upload-database-url` - Database connection string
- `jwt-secret` - JWT signing key for authentication

## API Documentation

### Base URL
```
http://localhost:8082/api/v1/upload
```

### Interactive Documentation
Access Swagger UI at: http://localhost:8082/swagger/index.html

### Endpoints Overview

#### Public Endpoints

**GET /api/v1/upload/healthz**
- Health check endpoint
- Returns: `{ "status": "ok", "service": "upload-service" }`

**GET /api/v1/upload/public-videos**
- Get all public videos
- Query params: `page`, `limit`, `sort`
- Returns: List of video metadata

**GET /api/v1/upload/video/:id/stream-urls**
- Get streaming URLs for a video (with optional auth)
- Returns: Multi-quality URLs (1080p, 720p, 480p, 360p)

#### Protected Endpoints (Require JWT Token)

**POST /api/v1/upload/video**
- Upload a new video
- Headers: `Authorization: Bearer <access_token>`
- Content-Type: `multipart/form-data`
- Body:
  ```
  video: [video file]
  title: "Video Title"
  description: "Video description"
  ```
- Returns: Video metadata with upload confirmation

**GET /api/v1/upload/videos**
- Get current user's videos
- Headers: `Authorization: Bearer <access_token>`
- Query params: `page`, `limit`, `status`
- Returns: List of user's videos

**GET /api/v1/upload/video/:id**
- Get specific video details
- Headers: `Authorization: Bearer <access_token>`
- Returns: Complete video metadata including transcode status

**DELETE /api/v1/upload/video/:id**
- Delete a video and its files
- Headers: `Authorization: Bearer <access_token>`
- Returns: Deletion confirmation

#### Monitoring Endpoints

**GET /metrics**
- Prometheus metrics endpoint

## Database Schema

### Videos Table

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `user_id` | UUID | Owner's user ID |
| `title` | VARCHAR | Video title |
| `description` | TEXT | Video description |
| `filename` | VARCHAR | Original filename |
| `original_url` | VARCHAR | GCS URL for original file |
| `status` | VARCHAR | queued, processing, ready, failed |
| `file_size` | BIGINT | File size in bytes |
| `duration` | BIGINT | Video duration in seconds |
| `format` | VARCHAR | Video format (mp4, avi, etc.) |
| `resolution` | VARCHAR | Video resolution (1920x1080, etc.) |
| `created_at` | TIMESTAMP | Creation timestamp |
| `updated_at` | TIMESTAMP | Last update timestamp |

### Transcode Jobs Table

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `video_id` | UUID | Foreign key to videos |
| `google_job_id` | VARCHAR | Google Transcoder job ID |
| `google_job_name` | VARCHAR | Full job resource name |
| `status` | VARCHAR | pending, running, succeeded, failed |
| `progress` | INTEGER | Progress percentage (0-100) |
| `error_msg` | TEXT | Error message if failed |
| `urls` | JSONB | Multi-quality output URLs |
| `location` | VARCHAR | Transcoder location |
| `created_at` | TIMESTAMP | Creation timestamp |
| `updated_at` | TIMESTAMP | Last update timestamp |

### URLs JSON Structure

```json
{
  "1080p": "https://storage.googleapis.com/bucket/video-1080p.mp4",
  "720p": "https://storage.googleapis.com/bucket/video-720p.mp4",
  "480p": "https://storage.googleapis.com/bucket/video-480p.mp4",
  "360p": "https://storage.googleapis.com/bucket/video-360p.mp4"
}
```

## Docker Deployment

### Build Docker Image

```bash
docker build -t upload-service:latest .
```

### Run Container

```bash
docker run -p 8082:8082 \
  -e DATABASE_URL="postgres://user:pass@host:5432/db" \
  -e JWT_SECRET="your-secret" \
  -e GOOGLE_PROJECT_ID="your-project" \
  -e GOOGLE_BUCKET_NAME="your-bucket" \
  -v /path/to/credentials.json:/secrets/credentials.json \
  -e GOOGLE_APPLICATION_CREDENTIALS=/secrets/credentials.json \
  upload-service:latest
```

## Kubernetes Deployment

The service is designed to run in Kubernetes with the following requirements:

1. **PostgreSQL Database** - External or in-cluster
2. **GCP Service Account** - With Storage and Transcoder permissions
3. **Secrets** - Stored in GCP Secret Manager or Kubernetes secrets
4. **Persistent Storage** - For temporary file processing (optional)

See `../../deployment/upload-service-deployment.yaml` for the Kubernetes manifest.

### Deploy to GCP Kubernetes

1. **Use the bootstrap script**
   ```bash
   ./start-with-gcp.sh
   ```

2. **Or manually apply the deployment**
   ```bash
   kubectl apply -f ../../deployment/upload-service-deployment.yaml
   ```

## Testing

### Run Unit Tests

```bash
go test ./tests/unit/... -v
```

### Run Integration Tests

```bash
go test ./tests/integration/... -v
```

### Run All Tests

```bash
go test ./... -v
```

### Test Coverage

```bash
go test ./... -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Test Video Upload

```bash
# Get auth token first from auth service
TOKEN="your-jwt-token"

# Upload a video
curl -X POST http://localhost:8082/api/v1/upload/video \
  -H "Authorization: Bearer $TOKEN" \
  -F "video=@/path/to/video.mp4" \
  -F "title=Test Video" \
  -F "description=Test description"
```

## Monitoring

### Prometheus Metrics

The service exposes Prometheus metrics at `/metrics`:

- HTTP request duration
- HTTP request count by status code
- Upload file size distribution
- Transcoding job status counts
- Active video processing jobs
- Storage operations metrics

### Example Prometheus Config

```yaml
scrape_configs:
  - job_name: 'upload-service'
    static_configs:
      - targets: ['localhost:8082']
```

### Health Checks

Health check endpoint: `GET /api/v1/upload/healthz`

Returns:
```json
{
  "status": "ok",
  "service": "upload-service",
  "database": "connected",
  "storage": "available"
}
```

## Google Cloud Setup

### Required GCP APIs

Enable the following APIs in your GCP project:

```bash
gcloud services enable storage-api.googleapis.com
gcloud services enable transcoder.googleapis.com
gcloud services enable secretmanager.googleapis.com
```

### Create GCS Bucket

```bash
# Create bucket for video storage
gsutil mb -l us-central1 gs://your-video-bucket

# Set bucket permissions (if needed)
gsutil iam ch allUsers:objectViewer gs://your-video-bucket
```

### Service Account Permissions

The service account needs the following IAM roles:

- `roles/storage.objectAdmin` - For GCS operations
- `roles/transcoder.admin` - For transcoding operations
- `roles/secretmanager.secretAccessor` - For reading secrets

```bash
# Create service account
gcloud iam service-accounts create upload-service \
  --display-name="Upload Service Account"

# Grant permissions
gcloud projects add-iam-policy-binding YOUR_PROJECT_ID \
  --member="serviceAccount:upload-service@YOUR_PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/storage.objectAdmin"

gcloud projects add-iam-policy-binding YOUR_PROJECT_ID \
  --member="serviceAccount:upload-service@YOUR_PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/transcoder.admin"

# Create and download key
gcloud iam service-accounts keys create service-account-key.json \
  --iam-account=upload-service@YOUR_PROJECT_ID.iam.gserviceaccount.com
```

## Video Processing Workflow

1. **Upload**: User uploads video file via API
2. **Storage**: Original file uploaded to GCS
3. **Queue**: Transcoding job created with status "queued"
4. **Transcode**: Google Transcoder API processes video
5. **Poll**: Background service polls job status
6. **Complete**: Multi-quality URLs stored in database
7. **Serve**: Videos available for streaming

## Troubleshooting

### Upload Fails with "File Too Large"

- Check `MAX_FILE_SIZE` environment variable
- Verify Nginx/proxy upload limits if behind a reverse proxy
- Ensure client timeout is sufficient for large files

### Transcoding Job Stuck in "Processing"

- Check Google Cloud Console for job status
- Verify Transcoder API is enabled
- Check service account permissions
- Review job poller service logs

### Database Connection Issues

```bash
# Check PostgreSQL is running
docker-compose ps

# View logs
docker-compose logs upload-db

# Connect to database manually
psql postgres://upload_user:upload_password@localhost:5433/upload_db
```

### GCS Upload Fails

- Verify `GOOGLE_APPLICATION_CREDENTIALS` is set correctly
- Check service account has Storage Object Admin role
- Ensure bucket exists and is in the correct region
- Verify bucket name in configuration

### Swagger Documentation Not Showing

```bash
# Regenerate Swagger docs
swag init --parseDependency

# Rebuild the Docker image
docker-compose up --build
```

## Performance Considerations

### Upload Performance

- Uses streaming uploads to minimize memory usage
- Supports concurrent uploads from multiple users
- Chunk-based upload for large files

### Storage Optimization

- Original files stored in GCS Standard storage
- Transcoded outputs can use Nearline/Coldline for cost savings
- Automatic cleanup of failed transcode outputs

### Scalability

- Stateless service design allows horizontal scaling
- Database connection pooling for efficient resource usage
- Background job poller can be separated into its own service

## Security Considerations

1. **Always use HTTPS in production** - Protect video content in transit
2. **Implement rate limiting** - Prevent abuse of upload endpoints
3. **Validate file content** - Check actual file type, not just extension
4. **Use signed URLs** - Time-limited access to video content
5. **Sanitize metadata** - Prevent XSS in video titles/descriptions
6. **Monitor storage costs** - Set up alerts for unusual storage growth
7. **Regular security audits** - Review IAM permissions and access logs

## Development Notes

### Generating New Endpoints

1. Add the handler to the appropriate controller
2. Add route in `api/router.go`
3. Add Swagger annotations to the handler
4. Regenerate docs: `swag init --parseDependency`

### Database Migrations

The service uses GORM AutoMigrate. To add new fields:

1. Update the model in `models/`
2. Restart the service - migrations run automatically

For complex migrations, consider using a migration tool like [golang-migrate](https://github.com/golang-migrate/migrate).

### Adding New Video Formats

1. Update `ALLOWED_FORMATS` in configuration
2. Update transcoder templates if needed
3. Add format validation in upload service
4. Update Swagger documentation

## Contributing

1. Follow Go best practices and conventions
2. Add tests for new features
3. Update Swagger documentation for API changes
4. Run `go fmt` before committing
5. Ensure all tests pass before submitting PR

## License

This project is part of the DAT515 course at Chalmers University of Technology.

## Related Services

- **Frontend**: `../../frontend/`
- **Auth Service**: `../auth-service/`
- **Comment Service**: `../comment-service/`
- **Deployment**: `../../deployment/`

## Additional Resources

- [Google Cloud Storage Documentation](https://cloud.google.com/storage/docs)
- [Google Transcoder API Documentation](https://cloud.google.com/transcoder/docs)
- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM Documentation](https://gorm.io/docs/)
