# Project Report


## Project Overview

**Project Name**: Video Streaming

**Group Members**:

- Student number, Romain Auchet, RomainAuchet
- 292832, Oluwatobi Togun, TOGUNOLUWATOBI
- 292667, Kedirdin Keyser, kedikeys

**Brief Description**:

Nowadays its common to spent most of our free time to watch videos online. 
We get used to the confort of video streaming services like youtube, netflix, twitch... But there is some flow in theses services : too many adds, most of the content is driven by the money more thant the passion. 

We want to build a video streaming services where people can share their passion and have a greater community experience than in usual website.
We want to provide the flexibility of discord channel directly in the comment section of videos. Users can share their thoughts and interact with each other.

Our objective is to get a cloud based video streaming platform that allows users to upload, process, and stream videos seamlessly from anywhere. It automatically handles video transcoding, storage, and delivery through a CDN ensuring fast and reliable playback. The platform also enables community interaction through comments, likes, and user profiles creating an engaging viewing experience. 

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

 - web UI (user interface) : it's the frontend, we can see ou website with videos, login option, comments, search option, the possibilty to upload..;
 - Auth service: users identity verification and profile management
 - Comment service: Service for comments and subcomments, we decided to use discord for this component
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
Video Intelligence API, Transcoder API, Cloud Armor, Secret Manager, Cloud Logging, Cloud Monitoring, Cloud Trace.
- **Container Orchestration**: Docker Hub, GCR, Terraform
- **Other**: JavaScript(React), Microservices Architecture, Github, SonarQube, SonarCloud

All theses technologies come with some requirements. The next section will provide more detail about system requirement.

## Prerequisites

### System Requirements

- Operating System: [Linux, macOS]
- Minimum RAM: [8GB]
- Storage: [10GB free space]

### Required Software

- [...] ()
- [..;] (version X.X or higher)
- [etc.]

### Dependencies

```bash
#
# Docker Engine 20.10+
# Node.js 18+
# Go 1.25+
```
To get our project working on any computer : we provide all the build instructions =>

## Build Instructions

### 1. Clone the Repository

```bash
git clone https://github.com/dat515-2025/Group-20.git
cd Group-20
```

### 2. Install Dependencies

```bash
# Install dependencies
npm install

# Start development server
npm run dev
```

### 3. Build the Application
```bash
npm run build
```

Built files will be in the `dist` directory.

```bash
# Build the image
docker build -t videotube-frontend .

# Run the container
docker run -p 3000:80 videotube-frontend
```

The app will be available at http://localhost:3000

### 4. Configuration

```bash
# Any configuration steps needed
# Environment variables to set
# Configuration files to create
```

## Deployment Instructions

### Local Deployment

```bash
# Start the frontend
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the frontend
docker-compose down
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
# Login to the website => call auth api
# Upload a video => call video api
# Comment => Discord api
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

| Task/Component                                                      | Assigned To | Status         | Time Spent | Difficulty | Notes       |
| ------------------------------------------------------------------- | ----------- |----------------| ---------- | ---------- | ----------- |
| [Project Setup & Repository]                                         | All members | ✅ Complete     | [1 hours]  | Easy    | [Any notes] |
| [Design Document](https://github.com/dat515-2025/group-name)         | All members | ✅ Complete     | [9 hours]  | Medium     | [Any notes] |
| [Backend API Development](https://github.com/dat515-2025/group-name) | Togun/Romain| 🔄 In Progress | [X hours]  | Hard       | [Any notes] |
| [Database Setup & Models](https://github.com/dat515-2025/group-name) | [Name]      | 🔄 In Progress | [X hours]  | Medium     | [Any notes] |
| [Frontend Development](https://github.com/dat515-2025/group-name)    | Romain/Togun| 🔄 In Progress | [X hours]  | Medium     | [Any notes] |
| [Docker Configuration](https://github.com/dat515-2025/group-name)    | [Name]      | 🔄 In Progress | [X hours]  | Easy       | [Any notes] |
| [Cloud Deployment](https://github.com/dat515-2025/group-name)        | [Name]      | 🔄 In Progress | [X hours]  | Hard       | [Any notes] |
| [Testing Implementation](https://github.com/dat515-2025/group-name)  | [Name]      | 🔄 In Progress | [X hours]  | Medium     | [Any notes] |
| [Documentation](https://github.com/dat515-2025/group-name)           | [Name]      | 🔄 In Progress | [X hours]  | Easy       | [Any notes] |
| [Presentation Video](https://github.com/dat515-2025/group-name)      | [Name]      | ❌ Not Started  | [X hours]  | Medium     | [Any notes] |

**Legend**: ✅ Complete | 🔄 In Progress | ⏳ Pending | ❌ Not Started

## Hour Sheet

> Link to the specific commit on GitHub for each contribution.

### [Romain]

| Date      | Activity                            | Hours      | Description                         |
| --------- |-------------------------------------| ---------- | ----------------------------------- |
| [19/09]    | Group creation and design docuent   | [4.0] | Repository setup, project idea |
| [30/09]    | Design document and database design | [4.0]    | First version of the design doc finished    |
| [09/10]    | Frontend                            | [3.0]      | Started working on website design on figma     |
| [13/10]    | Frontend                            | [6.0]      | Frontend design and react pages     |
| [14/10]    | Frontend                            | [2.0]      | Frontend design and react pages     |
| [15/10]    | Frontend                            | [6.0]      | Frontend design and react pages     |
| [16/10]    | Frontend                            | [1.0]      | minor changes     |
|   [20/10]    | report                              | [1.0]      | introduction and minor addition    |
|   [21/10]    | report                              | [2.0]      | sentence for subsection, tables, and installment    |
|   [21/10]    | Backend                             | [7.0]      | Discord Api    |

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
How to manage and deploy a cloud project, how to work with others.

### Challenges Faced



### If We Did This Again

[What would you do differently? What worked well that you'd keep?]

### Individual Growth

#### [Romain]


#### [Team Member 2 Name]

[Personal reflection on growth, challenges, and learning]

#### [Team Member 3 Name] (if applicable)

[Personal reflection on growth, challenges, and learning]

---

**Report Completion Date**: [Date]
**Last Updated**: 22/10/2025
