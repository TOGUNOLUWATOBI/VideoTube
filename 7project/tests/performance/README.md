# Performance Testing

Simple k6 tests for local development and deployed applications.

## Quick Start

### Local Testing

1. **Install k6:**
```bash
brew install k6  # macOS
```

2. **Start services:**
```bash
cd services/auth-service && docker-compose up -d
cd services/upload-service && docker-compose up -d
```

3. **Run test:**
```bash
cd tests/performance
./quick-test.sh
```

### Deployed Application Testing

**Stress test your deployed app:**
```bash
cd tests/performance
./stress-test-deployed.sh your-domain.com
```

See [DEPLOYED_TESTING.md](DEPLOYED_TESTING.md) for details.

## Available Tests

### Local Tests

| Test | Duration | Command |
|------|----------|---------|
| Quick | 30s | `./quick-test.sh` |
| Smoke | 1 min | `./run-tests.sh smoke` |
| Load | 3.5 min | `./run-tests.sh load` |
| Spike | 2 min | `./run-tests.sh spike` |
| Stress | 15 min | `./run-tests.sh stress` |
| Soak | 40 min | `./run-tests.sh soak` |

### Deployed Tests

| Test | Duration | Command |
|------|----------|---------|
| Stress | 15 min | `./stress-test-deployed.sh domain.com` |

## Manual Run

```bash
# Local
k6 run smoke-test.js
k6 run --vus 20 --duration 2m load-test.js

# Deployed
k6 run -e BASE_URL=https://your-domain.com stress-test-deployed.js

# Save results
k6 run --out json=results/test.json load-test.js
```

## What It Tests

**Local:** Health checks, signup, login, OAuth, upload service, error handling

**Deployed:** Health checks, signup, login, OAuth, error handling (auth service only)

## Good Results

- Response time p95 < 500ms (local) or < 2s (deployed)
- Error rate < 5% (local) or < 20% (deployed)
- Success rate > 70%

Simple and manual. Run when you need it!
