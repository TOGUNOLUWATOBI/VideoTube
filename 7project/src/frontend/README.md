# Frontend - VideoTube

React + Vite frontend application for the VideoTube video streaming platform.

## Features

- Modern, responsive UI design
- Authentication (Traditional + SSO with Google/Microsoft)
- Video upload with drag & drop
- Multi-quality video player (1080p, 720p, 480p, 360p)
- Fully responsive (Mobile, Tablet, Desktop)
- JWT token management

## Tech Stack

- **React 19** - UI library
- **Vite** - Build tool and dev server
- **React Router** - Client-side routing
- **React Player** - Video playback

## Development

### Prerequisites

- Node.js 18+
- npm or yarn

### Installation

```bash
# Install dependencies
npm install

# Start development server
npm run dev
```

The app will be available at http://localhost:5173

### Build for Production

```bash
npm run build
```

Built files will be in the `dist` directory.

## Docker Deployment

### Build Docker Image

```bash
# Build the image
docker build -t videotube-frontend .

# Run the container
docker run -p 3000:80 videotube-frontend
```

The app will be available at http://localhost:3000

### Using Docker Compose

```bash
# Start the frontend
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the frontend
docker-compose down
```

### Multi-stage Build Benefits

The Dockerfile uses a multi-stage build:
1. **Build stage**: Compiles the React app using Node.js
2. **Production stage**: Serves static files using lightweight Nginx

This results in:
-  Small image size (~25MB vs ~1GB with Node)
-  Fast startup time
-  Production-optimized serving
-  Built-in gzip compression
-  Proper caching headers

## Environment Variables

Create a `.env` file for local development:

```env
VITE_API_URL=http://localhost:8081
VITE_UPLOAD_API_URL=http://localhost:8082
```

For production, these can be injected at build time or runtime.

## Project Structure

```
frontend/
├── src/
│   ├── utils/
│   │   └── auth.js          # Authentication utilities
│   ├── image/               # Static images
│   ├── auth.jsx             # Login page with SSO
│   ├── upload.jsx           # Video upload page
│   ├── video.jsx            # Video player page
│   ├── index.jsx            # Landing page & routes
│   ├── main.jsx             # App entry point
│   └── style.css            # Global styles
├── public/                  # Public assets
├── Dockerfile              # Multi-stage Docker build
├── docker-compose.yml      # Docker Compose config
├── nginx.conf              # Nginx configuration
├── vite.config.js          # Vite configuration
└── package.json            # Dependencies
```

## API Integration

The frontend communicates with two backend services:

- **Auth Service** (http://localhost:8081)
  - `/api/v1/auth/login` - Traditional login
  - `/api/v1/auth/google/login` - Google OAuth
  - `/api/v1/auth/microsoft/login` - Microsoft OAuth

- **Upload Service** (http://localhost:8082)
  - `/api/v1/upload/video` - Upload video
  - `/api/v1/upload/videos` - List user videos
  - `/api/v1/upload/video/:id/stream-urls` - Get video URLs

## Authentication Flow

### Traditional Login:
1. User enters username/password
2. Backend returns JWT token
3. Token saved to localStorage
4. All future requests include Authorization header

### SSO Login:
1. User clicks "Continue with Google/Microsoft"
2. Redirects to OAuth provider
3. Provider redirects back with authorization code
4. Backend exchanges code for user info
5. Backend returns JWT token in URL
6. Frontend saves token and redirects to home

## Production Deployment

### Build Optimization

The production build includes:
- Code splitting
- Tree shaking
- Minification
- Gzip compression
- Asset optimization

### Nginx Configuration

The included `nginx.conf` provides:
- React Router support (SPA routing)
- Static asset caching (1 year)
- Security headers
- Gzip compression
- Health check endpoint

### Health Check

```bash
curl http://localhost:3000/health
# Response: healthy
```

## Troubleshooting

### Port Already in Use

```bash
# Change the port in docker-compose.yml
ports:
  - "8080:80"  # Use 8080 instead of 3000
```

### Build Fails

```bash
# Clear node_modules and reinstall
rm -rf node_modules package-lock.json
npm install
```

### Docker Build Fails

```bash
# Clear Docker cache
docker builder prune

# Rebuild without cache
docker build --no-cache -t videotube-frontend .
```

## License

MIT

## Contributors

Group 20 - DAT515 Project

