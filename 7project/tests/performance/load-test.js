import http from 'k6/http';
import { check, group, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Test configuration
export const options = {
  stages: [
    { duration: '30s', target: 10 },  // Ramp up to 10 users
    { duration: '1m', target: 10 },   // Stay at 10 users
    { duration: '30s', target: 50 },  // Ramp up to 50 users
    { duration: '1m', target: 50 },   // Stay at 50 users
    { duration: '30s', target: 0 },   // Ramp down to 0 users
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'], // 95% of requests should be below 500ms
    errors: ['rate<0.1'],              // Error rate should be less than 10%
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const UPLOAD_URL = __ENV.UPLOAD_URL || 'http://localhost:8081';

// Generate unique test data
function generateEmail() {
  return `loadtest_${Date.now()}_${Math.random().toString(36).substring(7)}@example.com`;
}

function generateUsername() {
  return `user_${Date.now()}_${Math.random().toString(36).substring(7)}`;
}

// Test scenarios
export default function () {
  // Test 1: Health Check
  group('Health Checks', () => {
    const authHealthRes = http.get(`${BASE_URL}/api/v1/auth/healthz`);
    check(authHealthRes, {
      'auth health status is 200': (r) => r.status === 200,
      'auth health response time < 200ms': (r) => r.timings.duration < 200,
    }) || errorRate.add(1);

    const uploadHealthRes = http.get(`${UPLOAD_URL}/health`);
    check(uploadHealthRes, {
      'upload health status is 200': (r) => r.status === 200,
      'upload health response time < 200ms': (r) => r.timings.duration < 200,
    }) || errorRate.add(1);
  });

  sleep(1);

  // Test 2: User Registration
  group('User Registration', () => {
    const signupPayload = JSON.stringify({
      username: generateUsername(),
      email: generateEmail(),
      password: 'LoadTest123!',
    });

    const signupRes = http.post(`${BASE_URL}/api/v1/auth/signup`, signupPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(signupRes, {
      'signup status is 201': (r) => r.status === 201,
      'signup returns user_id': (r) => {
        try {
          const body = JSON.parse(r.body);
          return body.user_id !== undefined;
        } catch (e) {
          return false;
        }
      },
      'signup response time < 1s': (r) => r.timings.duration < 1000,
    }) || errorRate.add(1);
  });

  sleep(1);

  // Test 3: User Login
  group('User Login', () => {
    // First create a user
    const email = generateEmail();
    const password = 'LoadTest123!';

    const signupPayload = JSON.stringify({
      username: generateUsername(),
      email: email,
      password: password,
    });

    http.post(`${BASE_URL}/api/v1/auth/signup`, signupPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    sleep(0.5);

    // Then login
    const loginPayload = JSON.stringify({
      email: email,
      password: password,
    });

    const loginRes = http.post(`${BASE_URL}/api/v1/auth/login`, loginPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(loginRes, {
      'login status is 200': (r) => r.status === 200,
      'login returns access_token': (r) => {
        try {
          const body = JSON.parse(r.body);
          return body.access_token !== undefined;
        } catch (e) {
          return false;
        }
      },
      'login response time < 500ms': (r) => r.timings.duration < 500,
    }) || errorRate.add(1);
  });

  sleep(2);

  // Test 4: OAuth Redirects
  group('OAuth Redirects', () => {
    const googleRes = http.get(`${BASE_URL}/api/v1/auth/google/login`, {
      redirects: 0,
    });

    check(googleRes, {
      'google oauth redirects correctly': (r) => r.status === 307 || r.status === 302,
      'google oauth response time < 200ms': (r) => r.timings.duration < 200,
    }) || errorRate.add(1);

    const microsoftRes = http.get(`${BASE_URL}/api/v1/auth/microsoft/login`, {
      redirects: 0,
    });

    check(microsoftRes, {
      'microsoft oauth redirects correctly': (r) => r.status === 307 || r.status === 302,
      'microsoft oauth response time < 200ms': (r) => r.timings.duration < 200,
    }) || errorRate.add(1);
  });

  sleep(1);

  // Test 5: Concurrent Requests
  group('Concurrent Requests', () => {
    const requests = [
      ['GET', `${BASE_URL}/api/v1/auth/healthz`],
      ['GET', `${UPLOAD_URL}/health`],
      ['GET', `${BASE_URL}/api/v1/auth/google/login`],
    ];

    const responses = http.batch(requests.map(([method, url]) => ({
      method,
      url,
    })));

    check(responses, {
      'all concurrent requests successful': (rs) =>
        rs.every((r) => r.status === 200 || r.status === 307 || r.status === 302),
    }) || errorRate.add(1);
  });

  sleep(1);

  // Test 6: Error Handling
  group('Error Handling', () => {
    // Invalid login
    const invalidLoginPayload = JSON.stringify({
      email: 'nonexistent@example.com',
      password: 'wrongpassword',
    });

    const invalidLoginRes = http.post(`${BASE_URL}/api/v1/auth/login`, invalidLoginPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(invalidLoginRes, {
      'invalid login returns 401 or 404': (r) => r.status === 401 || r.status === 404,
      'invalid login response time < 500ms': (r) => r.timings.duration < 500,
    });

    // Invalid signup (short password)
    const invalidSignupPayload = JSON.stringify({
      username: generateUsername(),
      email: generateEmail(),
      password: 'short',
    });

    const invalidSignupRes = http.post(`${BASE_URL}/api/v1/auth/signup`, invalidSignupPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(invalidSignupRes, {
      'invalid signup returns 400': (r) => r.status === 400,
      'invalid signup response time < 500ms': (r) => r.timings.duration < 500,
    });
  });

  sleep(1);
}

// Summary handler
export function handleSummary(data) {
  return {
    'performance-report.json': JSON.stringify(data, null, 2),
    'performance-report.html': htmlReport(data),
    stdout: textSummary(data, { indent: ' ', enableColors: true }),
  };
}

function htmlReport(data) {
  const successRate = ((1 - data.metrics.errors.values.rate) * 100).toFixed(2);
  const avgDuration = data.metrics.http_req_duration.values.avg.toFixed(2);
  const p95Duration = data.metrics.http_req_duration.values['p(95)'].toFixed(2);

  return `
<!DOCTYPE html>
<html>
<head>
    <title>VideoTube Performance Test Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { background: white; padding: 30px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        h1 { color: #333; border-bottom: 3px solid #4CAF50; padding-bottom: 10px; }
        .metric { margin: 20px 0; padding: 15px; background: #f9f9f9; border-left: 4px solid #4CAF50; }
        .metric-title { font-weight: bold; color: #666; }
        .metric-value { font-size: 24px; color: #4CAF50; margin-top: 5px; }
        .status-ok { color: #4CAF50; }
        .status-warn { color: #ff9800; }
        .status-error { color: #f44336; }
    </style>
</head>
<body>
    <div class="container">
        <h1>VideoTube Performance Test Report</h1>
        <p>Generated: ${new Date().toISOString()}</p>
        
        <div class="metric">
            <div class="metric-title">Success Rate</div>
            <div class="metric-value status-${successRate >= 90 ? 'ok' : successRate >= 70 ? 'warn' : 'error'}">
                ${successRate}%
            </div>
        </div>
        
        <div class="metric">
            <div class="metric-title">Average Response Time</div>
            <div class="metric-value status-${avgDuration < 500 ? 'ok' : avgDuration < 1000 ? 'warn' : 'error'}">
                ${avgDuration} ms
            </div>
        </div>
        
        <div class="metric">
            <div class="metric-title">95th Percentile Response Time</div>
            <div class="metric-value status-${p95Duration < 500 ? 'ok' : p95Duration < 1000 ? 'warn' : 'error'}">
                ${p95Duration} ms
            </div>
        </div>
        
        <div class="metric">
            <div class="metric-title">Total Requests</div>
            <div class="metric-value">${data.metrics.http_reqs.values.count}</div>
        </div>
        
        <div class="metric">
            <div class="metric-title">Virtual Users (Peak)</div>
            <div class="metric-value">${data.metrics.vus_max.values.max}</div>
        </div>
    </div>
</body>
</html>
  `;
}

function textSummary(data, options) {
  // Simple text summary for console output
  return `
╔══════════════════════════════════════════════════════╗
║         Performance Test Summary                     ║
╚══════════════════════════════════════════════════════╝

Total Requests: ${data.metrics.http_reqs.values.count}
Success Rate: ${((1 - data.metrics.errors.values.rate) * 100).toFixed(2)}%
Avg Response Time: ${data.metrics.http_req_duration.values.avg.toFixed(2)}ms
95th Percentile: ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms
Max Virtual Users: ${data.metrics.vus_max.values.max}
  `;
}

