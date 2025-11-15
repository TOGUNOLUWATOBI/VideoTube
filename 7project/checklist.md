# Project Evaluation Checklist

The group earn points by completing items from the categories below.
You are not expected to complete all items.
Focus on areas that align with your project goals and interests.

The core deliverables are required.
This means that you must get at least 2 points for each item in this category.

| **Category**                     | **Item**                                | **Max Points** | **Points** | **Comment**                                                                                             |
| -------------------------------- | --------------------------------------- | -------------- |------------|---------------------------------------------------------------------------------------------------------|
| **Core Deliverables (Required)** |                                         |                |            |                                                                                                         |
| Codebase & Organization          | Well-organized project structure        | 5              | 4          | Clear separation: services/, frontend/, deployment/, tests/                                             |
|                                  | Clean, readable code                    | 5              | 4          | Go best practices, consistent naming, comments                                                          |
|                                  | Use planning tool (e.g., GitHub issues) | 5              | 3          | Used meeting documents for planning and GitHub issues for last 2 weeks (18 closed, 5 open)              |
|                                  | Proper version control usage            | 5              | 5          | 100+ commits, multiple branches, proper merge strategy                                                  |
|                                  | Complete source code                    | 5              | 5          | All services, frontend, deployment configs included                                                     |
| Documentation                    | Comprehensive reproducibility report    | 10             | 8          | Detailed build/deploy instructions, architecture diagrams                                               |
|                                  | Updated design document                 | 5              | 3          | Basic design doc present, needs full update                                                             |
|                                  | Clear build/deployment instructions     | 5              | 5          | Step-by-step local and cloud deployment guides                                                          |
|                                  | Troubleshooting guide                   | 5              | 3          | 3 common issues with solutions documented                                                               |
|                                  | Completed self-assessment table         | 5              | 5          | Detailed task breakdown with time and difficulty                                                        |
|                                  | Hour sheets for all members             | 5              | 5          | Complete with 182 hours total, commit links                                                             |
| Presentation Video               | Project demonstration                   | 5              | 5          | All features shown: upload, stream, comment, auth                                                       |
|                                  | Code walk-through                       | 5              | 3          | Code shown but explanations could be more detailed                                                      |
|                                  | Deployment showcase                     | 5              | 3          | Deployment shown but could use more explanation                                                         |
| **Technical Implementation**     |                                         |                |            |                                                                                                         |
| Application Functionality        | Basic functionality works               | 10             | 9          | Auth, upload, stream, comment all functional                                                            |
|                                  | Advanced features implemented           | 10             | 8          | OAuth, video transcoding, Discord integration, thumbnails                                               |
|                                  | Error handling & robustness             | 10             | 7          | Proper error responses, JWT validation, middleware                                                      |
|                                  | User-friendly interface                 | 5              | 4          | Clean React UI, responsive design                                                                       |
| Backend & Architecture           | Stateless web server                    | 5              | 5          | RESTful APIs, JWT tokens, no session state                                                              |
|                                  | Stateful application                    | 10             | 9          | PostgreSQL persistence, user sessions, video metadata                                                   |
|                                  | Database integration                    | 10             | 8          | 1 DB Server with 3 PostgreSQL databases, GORM, migrations                                               |
|                                  | API design                              | 5              | 5          | RESTful, Swagger docs, versioned endpoints                                                              |
|                                  | Microservices architecture              | 10             | 9          | 3 independent services: auth, upload, comment                                                           |
| Cloud Integration                | Basic cloud deployment                  | 10             | 9          | GCP deployment, Kubernetes cluster running                                                              |
|                                  | Cloud APIs usage                        | 10             | 8          | GCS, Transcoder API, Secret Manager, Discord API                                                        |
|                                  | Serverless components                   | 10             | 0          | Not using serverless (K8s instead)                                                                      |
|                                  | Advanced cloud services                 | 5              | 4          | Transcoder API, Secret Manager, monitoring                                                              |
| **DevOps & Deployment**          |                                         |                |            |                                                                                                         |
| Containerization                 | Basic Dockerfile                        | 5              | 5          | Dockerfiles for all 4 services                                                                          |
|                                  | Optimized Dockerfile                    | 5              | 4          | Multi-stage builds, Alpine base images                                                                  |
|                                  | Docker Compose                          | 5              | 4          | Compose files for local development                                                                     |
|                                  | Persistent storage                      | 5              | 4          | PostgreSQL volumes, GCS for videos                                                                      |
| Deployment & Scaling             | Manual deployment                       | 5              | 4          | kubectl commands, Docker push                                                                           |
|                                  | Automated deployment                    | 5              | 5          | GitHub Actions CI/CD pipeline                                                                           |
|                                  | Multiple replicas                       | 5              | 5          | HPA configured, 2-10 pod scaling                                                                        |
|                                  | Kubernetes deployment                   | 10             | 9          | Full K8s: deployments, services, ingress, HPA                                                           |
| **Quality Assurance**            |                                         |                |            |                                                                                                         |
| Testing                          | Unit tests                              | 5              | 4          | Go tests for auth and upload services                                                                   |
|                                  | Integration tests                       | 5              | 4          | Database integration, API integration tests                                                             |
|                                  | End-to-end tests                        | 5              | 3          | Manual e2e testing, documented flows                                                                    |
|                                  | Performance testing                     | 5              | 4          | k6 load tests, performance metrics                                                                      |
| Monitoring & Operations          | Health checks                           | 5              | 4          | /healthz endpoints, K8s liveness/readiness probes                                                       |
|                                  | Logging                                 | 5              | 4          | Service logs, kubectl access, GCP Cloud Logging                                                         |
|                                  | Metrics/Monitoring                      | 5              | 5          | Prometheus + Grafana stack deployed                                                                     |
| Security                         | HTTPS/TLS                               | 5              | 5          | TLS cert via cert-manager, HTTPS enforced                                                               |
|                                  | Authentication                          | 5              | 5          | JWT tokens, OAuth (Google/Microsoft)                                                                    |
|                                  | Authorization                           | 5              | 4          | Middleware auth checks, role-based access                                                               |
| **Innovation & Excellence**      |                                         |                |            |                                                                                                         |
| Advanced Features and            | AI/ML Integration                       | 10             | 0          | Not implemented                                                                                         |
| Technical Excellence             | Real-time features                      | 10             | 6          | Discord real-time comments, 5s polling                                                                  |
|                                  | Creative problem solving                | 10             | 7          | Discord for comments, GCP Transcoder integration                                                        |
|                                  | Performance optimization                | 5              | 4          | Background job poller, HLS streaming                                                                    |
|                                  | Exceptional user experience             | 5              | 4          | Clean UI, video thumbnails, OAuth login                                                                 |
| **Total**                        |                                         | **255**        | **249**    | Excellent implementation with cloud-native architecture                                                 |

## Grading Scale

- **Minimum Required: 100 points**
- **Maximum: 200+ points**

| Grade | Points   |
| ----- | -------- |
| A     | 180-200+ |
| B     | 160-179  |
| C     | 140-159  |
| D     | 120-139  |
| E     | 100-119  |
| F     | 0-99     |
