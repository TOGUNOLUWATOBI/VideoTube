# Video Streaming Platform

Group 20 - DAT515 2025

## Team
- Romain Auchet
- Oluwatobi Togun

## Structure
- `6design/` - Design documentation drafts and assets
- `7project/` - Project implementation and Documentation
- `meetings/` - Minutes of Weekly meetings

## 7project Structure
- `services/` - Microservices (auth, upload, video, comment)
- `frontend/` - React frontend
- `database/` - Schema and migrations
- `terraform/` - Infrastructure as Code
- `tests/` - Test cases **Might be removed

## Setup
Coming soon as we develop...

# Group 20 — Cloud Video Streaming Platform  
Includes Video Upload, Transcoding, Streaming, and Discord-Synced Comment System

This project contains several Go microservices and a React frontend.  
It supports video uploads, GCP transcoding, adaptive streaming, user authentication, and a comment system synced with Discord channels.

---

# 📦 Project Structure

```
/auth-service
/upload-service
/video-service
/comment-service
/frontend
/infra
```

---

# ⚙️ Environment Setup

Before running the project, you **must** create a `.env` file for each service.

## Root `.env` (for frontend configuration only)

```
API_BASE_URL=http://localhost:8080
```

This value is used in the frontend JS config:

```js
window.ENV = { API_BASE_URL: "http://localhost:8080" };
```

If not provided, the frontend will fallback to the current browser origin:
- `window.location.origin`

---

# 💬 Discord Comment System Setup

Our comment service uses Discord as a backend for storing and syncing comments.

## 1. Create a Discord Application

1. Go to https://discord.com/developers/applications  
2. **Create a new application**  
3. Go to **Bot → Add Bot**
4. Enable:
   - Message Content Intent  
   - Server Members Intent  
   - Presence Intent (optional)

Copy the bot token → put it in the `.env` of comment-service:

```
DISCORD_BOT_TOKEN=YOUR_TOKEN
```

---

## 2. Create Your Discord Server

1. On Discord → “Create Server”
2. Create these channels:
   - `#sports`
   - `#art`
   - `#gaming`

Right-click each → **Copy Channel ID**  
Right-click the server name → **Copy Server ID**

Add them to `comment-service/.env`:

```
DISCORD_GUILD_ID=...
DISCORD_SPORTS_CHANNEL_ID=...
DISCORD_ART_CHANNEL_ID=...
DISCORD_GAMING_CHANNEL_ID=...
```

These IDs correspond exactly to the endpoints defined in the frontend:

```js
API_ENDPOINTS.COMMENT.MESSAGES
API_ENDPOINTS.COMMENT.MESSAGES_BY_TOPIC(topic)
API_ENDPOINTS.COMMENT.CREATE_CHANNEL
API_ENDPOINTS.COMMENT.SEND_MESSAGE
```

---

# 📝 comment-service `.env` Example

```
PORT=8083

DISCORD_BOT_TOKEN=your_discord_bot_token
DISCORD_GUILD_ID=your_server_id

DISCORD_SPORTS_CHANNEL_ID=123
DISCORD_ART_CHANNEL_ID=456
DISCORD_GAMING_CHANNEL_ID=789

DATABASE_URL=postgres://user:password@localhost:5432/commentdb
```

---

# ▶️ Running Go Services

Install dependencies:

```bash
go mod tidy
```

Start each service (example):

```bash
cd auth-service
go run main.go
```

Repeat for:

- `upload-service`
- `video-service`
- `comment-service`

You can also use Docker Compose (if provided):

```bash
docker compose up --build
```

---

# ▶️ Running the Frontend

Install:

```bash
cd frontend
npm install
```

Start:

```bash
npm run dev
```

Make sure the root `.env` has:

```
API_BASE_URL=http://localhost:8080
```

The frontend code automatically loads it using:

```js
if (window.ENV.API_BASE_URL) BASE_URL = window.ENV.API_BASE_URL
```

---

# 🔗 API Endpoints (Frontend Reference)

Your frontend uses these endpoints:

## Auth
```
POST /api/v1/auth/login
POST /api/v1/auth/signup
GET  /api/v1/auth/profile
...
```

## Upload Service
```
POST /api/v1/upload/video
GET  /api/v1/upload/videos
GET  /api/v1/upload/video/:id/stream-urls
DELETE /api/v1/upload/video/:id
```

## Comment Service
```
GET  /api/v1/comment/messages
GET  /api/v1/comment/messages?topic={topic}
POST /api/v1/comment/send-message
POST /api/v1/comment/create-channel
GET  /api/v1/comment/health
```

These match exactly the config you provided:

```js
API_ENDPOINTS.COMMENT.SEND_MESSAGE
API_ENDPOINTS.COMMENT.CREATE_CHANNEL
API_ENDPOINTS.COMMENT.MESSAGES
API_ENDPOINTS.COMMENT.MESSAGES_BY_TOPIC(topic)
```

---

# 🛂 Authentication

JWT-based authentication.  
Tokens are stored in `localStorage`.  
Refresh tokens handled via:

```
/api/v1/auth/refresh
```

---

# 🔐 Security Notes

- Never commit `.env` files  
- Store production secrets in **GCP Secret Manager**  
- Discord bot token = password, treat with care  
- CORS enabled in dev mode  

---

# 🧪 Tests

Run Go tests:

```bash
go test ./...
```

---

# 📄 License

MIT License

