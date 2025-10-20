# Project Report


## Project Overview

**Project Name**: Video Streaming

**Group Members**:

- Student number, Romain Auchet, RomainAuchet
- Student number, Oluwatobi Togun, TOGUNOLUWATOBI
- 292667, Kedirdin Keyser, kedikeys

**Brief Description**:
Nowadays its common to spent most of our free time to watch videos online. We get used to the confort of video streaming services like youtube, netflix, twitch... But there is some flow in theses services : too many adds, most of the content is driven by the money more thant the passion. We want to build a video streaming services where people can share their passion and have a greater community experience than in usual website. We went to provide the flexibility of discord channel directly in the comment section of videos. Users can share their thoughts and interact with each other in real time.

Our objective is to get a cloud based video streaming platform that allows users to upload, process, and stream videos seamlessly from anywhere. It automatically handles video transcoding, storage, and delivery through a CDN ensuring fast and reliable playback. The platform also enables community interaction through comments, likes, and user profiles creating an engaging viewing experience. We can get a idea of our project with following section that provide a architecture overview of the project.

## Architecture Overview

### High-Level Architecture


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
This is a simplified version of our architecture.
### Components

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

### Technologies Used

- **Backend**: Go
- **Database**: PostgreSQL
- **Cloud Services**: Google Cloud Platform, Google Cloud Storage, Cloud Run, Cloud Load Balancer
Video Intelligence API, Transcoder API, Cloud Armor, Secret Manager, Cloud Logging, Cloud Monitoring, Cloud Trace.
- **Container Orchestration**: Docker Hub, GCR, Terraform
- **Other**: JavaScript(React), Microservices Architecture, Github, SonarQube, SonarCloud

## Prerequisites

### System Requirements

- Operating System: [e.g., Linux, macOS, Windows]
- Minimum RAM: [e.g., 8GB]
- Storage: [e.g., 10GB free space]

### Required Software

- [Software 1] (version X.X or higher)
- [Software 2] (version X.X or higher)
- [etc.]

### Dependencies

```bash
# List key dependencies that need to be installed
# For example:
# Docker Engine 20.10+
# Node.js 18+
# Go 1.25+
```

## Build Instructions

### 1. Clone the Repository

```bash
git clone https://github.com/dat515-2025/Group-20.git
cd Group-20
```

### 2. Install Dependencies

```bash
# Provide step-by-step commands
# For example:
# npm install
# go mod download
```

### 3. Build the Application

```bash
# Provide exact build commands
# For example:
# make build
# docker build -t myapp .
```

### 4. Configuration

```bash
# Any configuration steps needed
# Environment variables to set
# Configuration files to create
```

## Deployment Instructions

### Local Deployment

```bash
# Step-by-step commands for local deployment
# For example:
# docker-compose up -d
# kubectl apply -f manifests/
```

### Cloud Deployment

```bash
# Commands for cloud deployment
# Include any cloud-specific setup
```

### Verification

```bash
# Commands to verify deployment worked
# How to check if services are running
# Example health check endpoints
```

## Testing Instructions

### Unit Tests

```bash
# Commands to run unit tests
# For example:
# go test ./...
# npm test
```

### Integration Tests

```bash
# Commands to run integration tests
# Any setup required for integration tests
```

### End-to-End Tests

```bash
# Commands to run e2e tests
# How to set up test environment
```

## Usage Examples

### Basic Usage

```bash
# Examples of how to use the application
# Common commands or API calls
# Sample data or test scenarios
```

### Advanced Features

```bash
# Examples showcasing advanced functionality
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

**Symptoms**: [What the user sees]
**Solution**: [Step-by-step fix]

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

| Task/Component                                                      | Assigned To | Status        | Time Spent | Difficulty | Notes       |
| ------------------------------------------------------------------- | ----------- | ------------- | ---------- | ---------- | ----------- |
| Project Setup & Repository                                          | All members      | ✅ Complete    | [8 hours]  | Medium     | [Any notes] |
| [Design Document](https://github.com/dat515-2025/group-name)         | [Name]      | ✅ Complete    | [X hours]  | Easy       | [Any notes] |
| [Backend API Development](https://github.com/dat515-2025/group-name) | [Name]      | ✅ Complete    | [X hours]  | Hard       | [Any notes] |
| [Database Setup & Models](https://github.com/dat515-2025/group-name) | [Name]      | ✅ Complete    | [X hours]  | Medium     | [Any notes] |
| [Frontend Development](https://github.com/dat515-2025/group-name)    | [Name]      | 🔄 In Progress | [X hours]  | Medium     | [Any notes] |
| [Docker Configuration](https://github.com/dat515-2025/group-name)    | [Name]      | ✅ Complete    | [X hours]  | Easy       | [Any notes] |
| [Cloud Deployment](https://github.com/dat515-2025/group-name)        | [Name]      | ✅ Complete    | [X hours]  | Hard       | [Any notes] |
| [Testing Implementation](https://github.com/dat515-2025/group-name)  | [Name]      | ⏳ Pending     | [X hours]  | Medium     | [Any notes] |
| [Documentation](https://github.com/dat515-2025/group-name)           | [Name]      | ✅ Complete    | [X hours]  | Easy       | [Any notes] |
| [Presentation Video](https://github.com/dat515-2025/group-name)      | [Name]      | ✅ Complete    | [X hours]  | Medium     | [Any notes] |

**Legend**: ✅ Complete | 🔄 In Progress | ⏳ Pending | ❌ Not Started

## Hour Sheet

> Link to the specific commit on GitHub for each contribution.

### [Team Member 1 Name]

| Date      | Activity            | Hours      | Description                         |
| --------- | ------------------- | ---------- | ----------------------------------- |
| [Date]    | Initial Setup       | [X.X]      | Repository setup, project structure |
| [Date]    | Backend Development | [X.X]      | Implemented user authentication     |
| [Date]    | Testing             | [X.X]      | Unit tests for API endpoints        |
| [Date]    | Documentation       | [X.X]      | Updated README and design doc       |
| **Total** |                     | **[XX.X]** |                                     |

### [Team Member 2 Name]

| Date      | Activity             | Hours      | Description                               |
| --------- | -------------------- | ---------- | ----------------------------------------- |
| [Date]    | Frontend Development | [X.X]      | Created user interface mockups            |
| [Date]    | Integration          | [X.X]      | Connected frontend to backend API         |
| [Date]    | Deployment           | [X.X]      | Docker configuration and cloud deployment |
| [Date]    | Testing              | [X.X]      | End-to-end testing                        |
| **Total** |                      | **[XX.X]** |                                           |

### [Team Member 3 Name] (if applicable)

| Date      | Activity                 | Hours      | Description                      |
| --------- | ------------------------ | ---------- | -------------------------------- |
| [Date]    | Database Design          | [X.X]      | Schema design and implementation |
| [Date]    | Cloud Configuration      | [X.X]      | AWS/GCP setup and configuration  |
| [Date]    | Performance Optimization | [X.X]      | Caching and query optimization   |
| [Date]    | Monitoring               | [X.X]      | Logging and monitoring setup     |
| **Total** |                          | **[XX.X]** |                                  |

### Group Total: [XXX.X] hours

---

## Final Reflection

### What We Learned

We learned a lot on how to implement services to use for our project.

### Challenges Faced



### If We Did This Again

[What would you do differently? What worked well that you'd keep?]

### Individual Growth

#### [Team Member 1 Name]

[Personal reflection on growth, challenges, and learning]

#### [Team Member 2 Name]

[Personal reflection on growth, challenges, and learning]

#### [Team Member 3 Name] (if applicable)

[Personal reflection on growth, challenges, and learning]

---

**Report Completion Date**: [Date]
**Last Updated**: 21/10/2025
