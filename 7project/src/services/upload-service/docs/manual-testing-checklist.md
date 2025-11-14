# Upload Service — Manual Testing Checklist

This is a concise, runnable checklist for manually testing the upload service (happy path and negative cases). Use this while exercising the API with Swagger UI, Postman, or curl.

Preconditions
- Service reachable at: `http://localhost:8082` (adjust `{{baseUrl}}` as needed).
- If protected endpoints require auth: have a test JWT available as `{{authToken}}`.
- If testing storage/transcoder integrations use a dedicated test GCP project and test GCS bucket.
- Database: use a test database or docker-compose local DB (docker-compose.yml is provided).

Checklist (execute in order)

1) Health & Basic Connectivity
- [ ] GET /health returns 200 and JSON with `status` (e.g. `healthy`).
  - curl: `curl -i {{baseUrl}}/health`

2) Upload (happy path)
- Preconditions: `Authorization: Bearer {{authToken}}` if required.
- [ ] POST /v1/videos (multipart/form-data) with a small mp4 and metadata.
  - Expect HTTP 201 (or 200) and response contains `id`, `filename`, `status` (`queued` or similar).
  - Verify DB row exists and references the expected filename/metadata.
  - Verify file present in GCS bucket if service writes directly to storage.

3) Retrieve & List
- [ ] GET /v1/videos returns list that includes uploaded video.
- [ ] GET /v1/videos/{id} returns full metadata for the uploaded video.
- [ ] Pagination (if supported): verify `limit`/`page`/`offset` behavior.

4) Transcoding lifecycle
- [ ] Confirm transcode job created for uploaded video (DB entry or via transcode endpoint).
- [ ] Observe status progression: `pending` -> `running` -> `finished` or `failed`.
- [ ] When finished, DB contains output URLs (HD1080/HD720/SD480) and URLs are reachable or stored in GCS.

5) Webhook handling
- [ ] POST a synthetic transcoder webhook payload to the webhook endpoint.
  - Verify service authenticates the webhook (signature/secret) if enabled.
  - Verify job status and video metadata are updated accordingly.

6) Negative tests & error handling
- [ ] Upload an unsupported file type (e.g., .exe) -> expect 400/415.
- [ ] Upload a file larger than `MAX_FILE_SIZE` -> expect 413 or clear error.
- [ ] Missing fields (e.g., no file, no title) -> expect 400 with validation errors.
- [ ] GET /v1/videos/{invalid-id} -> expect 404.

7) Security checks
- [ ] Call protected endpoints with no Authorization -> expect 401.
- [ ] Call with an invalid/expired token -> expect 401.
- [ ] CORS header checks: request from allowed and disallowed origins.

8) Data integrity & idempotency
- [ ] Re-send identical upload (with same idempotency key if supported) -> ensure no duplicate records.
- [ ] If storage write fails mid-flow, DB should either rollback or mark the video as errored (no orphaned records without file references).

9) Concurrency & performance basics
- [ ] Upload several small files concurrently (10–50) and observe latency/failures.
- [ ] Upload a large file near `MAX_FILE_SIZE` to confirm streaming/timeouts.

10) Observability & cleanup
- [ ] Verify logs contain the video ID / request ID for tracing.
- [ ] Delete test objects from GCS and database rows after test run.

Notes
- Use a dedicated test bucket (prefix test/manual/<timestamp>) so you can safely clean up.
- When testing webhooks locally, tools like ngrok can expose your local webhook endpoint to an external service.

Exit criteria
- All happy-path items pass reliably.
- Negative tests return correct status codes and do not corrupt DB/state.
- Artifacts cleaned up or clearly labeled for manual cleanup later.

References
- OpenAPI spec: `docs/swagger.yaml` (import into Postman or Swagger UI)
- Local compose file: `docker-compose.yml` (provides a Postgres DB for local runs)


