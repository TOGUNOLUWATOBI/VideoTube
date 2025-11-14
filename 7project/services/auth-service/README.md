# Auth Service

A production-ready authentication and user management microservice built with Go (Golang) and the Gin framework. This service provides comprehensive authentication features including user registration, login, OAuth 2.0 integration (Google & Microsoft), email verification, password reset, and JWT-based token management.

## Architecture

The service follows a clean architecture pattern with clear separation of concerns:

```
auth-service/
├── api/                    # API routing configuration
│   └── router.go          # Route definitions and middleware setup
├── auth/                  # JWT token utilities
│   └── token.go           # Token generation and validation
├── config/                # Configuration management
│   └── config.go          # Environment and GCP Secret Manager integration
├── controllers/           # HTTP request handlers
│   ├── auth_controller.go     # Authentication endpoints
│   ├── oauth_controller.go    # OAuth 2.0 endpoints
│   └── responses.go           # Standardized API responses
├── database/              # Database connection and migrations
│   └── database.go        # GORM initialization and auto-migration
├── middleware/            # HTTP middleware
│   ├── auth.go           # JWT authentication middleware
│   └── prometheus.go     # Metrics collection middleware
├── models/               # Data models
│   ├── user.go          # User model with password hashing
│   └── test_user.go     # Test utilities
├── repositories/         # Data access layer
│   └── user_repository.go  # User CRUD operations
├── services/            # Business logic layer
│   ├── auth_service.go     # Authentication business logic
│   ├── oauth_service.go    # OAuth integration logic
│   └── email.go            # Email service (SendGrid/SMTP)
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

### Core Authentication
- **User Registration** - Sign up with username, email, and password
- **Email Verification** - Secure email verification flow with token-based confirmation
- **Login** - Email and password authentication with JWT tokens
- **Password Reset** - Forgot password flow with email-based reset tokens
- **Token Refresh** - JWT access token refresh using refresh tokens
- **Profile Management** - View and update user profile information

### OAuth 2.0 Integration
- **Google OAuth** - Sign in with Google account
- **Microsoft OAuth** - Sign in with Microsoft account
- **Automatic Account Linking** - Links OAuth accounts to existing email addresses

### Security Features
- **JWT Authentication** - Secure token-based authentication
- **Password Hashing** - Bcrypt password hashing
- **Email Verification** - Required email verification before account activation
- **CORS Protection** - Configurable cross-origin resource sharing
- **Security Headers** - XSS protection, frame deny, content type nosniff
- **Refresh Token Rotation** - Secure token refresh mechanism

### Observability
- **Prometheus Metrics** - Built-in metrics endpoint for monitoring
- **Swagger/OpenAPI Docs** - Auto-generated API documentation
- **Health Check Endpoint** - Service health monitoring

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
- **gcloud CLI** - For GCP deployment (optional)

### Local Development Setup

#### Option 1: Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   cd /path/to/Group-20/7project/services/auth-service
   ```

2. **Start the service with Docker Compose**
   ```bash
   docker-compose up --build
   ```

   This will:
   - Start a PostgreSQL database on port 5432
   - Build and run the auth service on port 8081
   - Automatically run database migrations
   - Use environment variables from docker-compose.yml

3. **Access the service**
   - API: http://localhost:8081
   - Swagger UI: http://localhost:8081/swagger/index.html
   - Health Check: http://localhost:8081/api/v1/auth/healthz
   - Metrics: http://localhost:8081/metrics

#### Option 2: Running Locally (Without Docker)

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up PostgreSQL database**
   ```bash
   # Create a database
   createdb auth_db
   ```

3. **Create a .env file**
   ```bash
   cp .env.example .env
   ```

   Edit `.env` with your configuration:
   ```env
   PORT=8081
   DATABASE_URL=postgres://user:password@localhost:5432/auth_db?sslmode=disable
   JWT_SECRET=your-super-secret-jwt-key
   
   # OAuth Configuration
   GOOGLE_CLIENT_ID=your-google-client-id
   GOOGLE_CLIENT_SECRET=your-google-client-secret
   GOOGLE_REDIRECT_URL=http://localhost:5173/oauth-callback
   
   MICROSOFT_CLIENT_ID=your-microsoft-client-id
   MICROSOFT_CLIENT_SECRET=your-microsoft-client-secret
   MICROSOFT_REDIRECT_URL=http://localhost:5173/oauth-callback
   
   # Email Configuration (SendGrid)
   SENDGRID_API_KEY=your-sendgrid-api-key
   SENDGRID_FROM=noreply@yourapp.com
   
   # Frontend URL
   FRONTEND_URL=http://localhost:5173
   ```

4. **Generate Swagger documentation**
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   swag init --parseDependency
   ```

5. **Run the service**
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
| `PORT` | HTTP server port | `8081` |
| `DATABASE_URL` | PostgreSQL connection string | `postgres://user:pass@host:5432/db?sslmode=disable` |
| `JWT_SECRET` | Secret key for JWT signing | `supersecretkey123` |

### Optional Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GOOGLE_CLIENT_ID` | Google OAuth client ID | - |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret | - |
| `GOOGLE_REDIRECT_URL` | Google OAuth redirect URL | `http://localhost:5173/oauth-callback` |
| `MICROSOFT_CLIENT_ID` | Microsoft OAuth client ID | - |
| `MICROSOFT_CLIENT_SECRET` | Microsoft OAuth client secret | - |
| `MICROSOFT_REDIRECT_URL` | Microsoft OAuth redirect URL | `http://localhost:5173/oauth-callback` |
| `SENDGRID_API_KEY` | SendGrid API key for emails | - |
| `SENDGRID_FROM` | From email address | `noreply@yourapp.com` |
| `SMTP_HOST` | SMTP server host (alternative to SendGrid) | - |
| `SMTP_PORT` | SMTP server port | `587` |
| `SMTP_USERNAME` | SMTP username | - |
| `SMTP_PASSWORD` | SMTP password | - |
| `SMTP_FROM` | SMTP from address | - |
| `FRONTEND_URL` | Frontend application URL | `http://localhost:5173` |

### GCP Secret Manager

For production deployment, secrets are stored in GCP Secret Manager:

- `auth-database-url` - Database connection string
- `jwt-secret` - JWT signing key
- `google-client-id` - Google OAuth credentials
- `google-client-secret`
- `microsoft-client-id` - Microsoft OAuth credentials
- `microsoft-client-secret`
- `sendgrid-api-key` - SendGrid API key

## API Documentation

### Base URL
```
http://localhost:8081/api/v1/auth
```

### Interactive Documentation
Access Swagger UI at: http://localhost:8081/swagger/index.html

### Endpoints Overview

#### Public Endpoints

**POST /api/v1/auth/signup**
- Register a new user
- Body: `{ "username": "john", "email": "john@example.com", "password": "password123" }`

**POST /api/v1/auth/login**
- Login with email and password
- Body: `{ "email": "john@example.com", "password": "password123" }`
- Returns: Access token and refresh token

**POST /api/v1/auth/verify-email**
- Verify email with token sent to email
- Body: `{ "token": "verification-token" }`

**POST /api/v1/auth/forgot-password**
- Request password reset email
- Body: `{ "email": "john@example.com" }`

**POST /api/v1/auth/reset-password**
- Reset password with token from email
- Body: `{ "token": "reset-token", "new_password": "newpassword123" }`

**POST /api/v1/auth/refresh**
- Refresh access token using refresh token
- Headers: `Authorization: Bearer <refresh_token>`

**GET /api/v1/auth/healthz**
- Health check endpoint

#### OAuth Endpoints

**GET /api/v1/auth/google/login**
- Initiate Google OAuth flow
- Redirects to Google consent screen

**GET /api/v1/auth/google/callback**
- Google OAuth callback handler
- Query params: `code`, `state`

**GET /api/v1/auth/microsoft/login**
- Initiate Microsoft OAuth flow

**GET /api/v1/auth/microsoft/callback**
- Microsoft OAuth callback handler

#### Protected Endpoints (Require JWT Token)

**GET /api/v1/auth/profile**
- Get current user profile
- Headers: `Authorization: Bearer <access_token>`

**PUT /api/v1/auth/profile**
- Update user profile
- Headers: `Authorization: Bearer <access_token>`
- Body: `{ "username": "newname", "avatar_url": "https://..." }`

**POST /api/v1/auth/resend-verification**
- Resend verification email
- Headers: `Authorization: Bearer <access_token>`

#### Monitoring Endpoints

**GET /metrics**
- Prometheus metrics endpoint

## Docker Deployment

### Build Docker Image

```bash
docker build -t auth-service:latest .
```

### Run Container

```bash
docker run -p 8081:8081 \
  -e DATABASE_URL="postgres://user:pass@host:5432/db" \
  -e JWT_SECRET="your-secret" \
  auth-service:latest
```


## Kubernetes Deployment

The service is designed to run in Kubernetes with the following requirements:

- A PostgreSQL database instance
- ConfigMap or Secret for environment variables
- Ingress controller for external access
- Persistent Volume for database storage

### Example Kubernetes Manifests

**Deployment**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
    spec:
      containers:
      - name: auth-service
        image: auth-service:latest
        ports:
        - containerPort: 8081
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: database_url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: jwt-secret
              key: secret
```

**Service**
```yaml
apiVersion: v1
kind: Service
metadata:
  name: auth-service
spec:
  type: ClusterIP
  ports:
  - port: 8081
    targetPort: 8081
  selector:
    app: auth-service
```

**Ingress**
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: auth-service-ingress
spec:
  rules:
  - host: auth.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: auth-service
            port:
              number: 8081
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

## Monitoring

### Prometheus Metrics

The service exposes metrics at `/metrics` endpoint for Prometheus scraping.

#### Example Prometheus Config

```yaml
scrape_configs:
  - job_name: 'auth-service'
    static_configs:
      - targets: ['localhost:8081']
```

## Security Considerations

1. **Always use HTTPS in production** - Set `SSLRedirect: true` in secure middleware
2. **Rotate JWT secrets regularly** - Store in Secret Manager
3. **Enable email verification** - Prevent fake account creation
4. **Rate limiting** - Consider adding rate limiting middleware for production
5. **Password policies** - Current minimum is 8 characters, consider strengthening
6. **OAuth secrets** - Never commit OAuth credentials to version control
7. **Database encryption** - Use encrypted connections (`sslmode=require`)

## Troubleshooting

### Database Connection Issues

```bash
# Check PostgreSQL is running
docker-compose ps

# View logs
docker-compose logs db

# Connect to database manually
psql postgres://user:pass@localhost:5432/db
```

### Swagger Documentation Not Showing

```bash
# Regenerate Swagger docs
swag init --parseDependency

# Rebuild the Docker image
docker-compose up --build
```

### Email Not Sending

- Check SendGrid API key is valid
- Verify SMTP credentials if using SMTP
- Check email service logs in application output
- Ensure firewall allows outbound SMTP connections

### OAuth Not Working

- Verify OAuth client IDs and secrets
- Check redirect URLs match exactly (including protocol)
- Ensure OAuth apps are configured in Google/Microsoft consoles
- Check CORS settings allow your frontend domain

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
- **Upload Service**: `../upload-service/`
- **Comment Service**: `../comment-service/`
- **Deployment**: `../../deployment/`
