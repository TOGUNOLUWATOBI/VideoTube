import http from 'k6/http';
import { check, group, sleep } from 'k6';
import { Rate, Counter, Trend } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');
const requestCount = new Counter('requests');
const authLatency = new Trend('auth_latency');

// Soak Test Configuration - Extended duration at moderate load
export const options = {
  stages: [
    { duration: '5m', target: 50 },   // Ramp up to 50 users
    { duration: '30m', target: 50 },  // Stay at 50 users for 30 minutes
    { duration: '5m', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<1000'], // 95% of requests under 1s
    errors: ['rate<0.05'],              // Error rate under 5%
    auth_latency: ['p(95)<800'],        // Auth operations under 800ms
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const UPLOAD_URL = __ENV.UPLOAD_URL || 'http://localhost:8081';

function generateEmail() {
  return `soak_${Date.now()}_${Math.random().toString(36).substring(7)}@example.com`;
}

function generateUsername() {
  return `user_${Date.now()}_${Math.random().toString(36).substring(7)}`;
}

export default function () {
  requestCount.add(1);

  // Simulate realistic user behavior
  group('User Session', () => {
    // Check health
    const healthRes = http.get(`${BASE_URL}/api/v1/auth/healthz`);
    check(healthRes, {
      'health check ok': (r) => r.status === 200,
    }) || errorRate.add(1);

    sleep(2);

    // Create account
    const email = generateEmail();
    const password = 'SoakTest123!';

    const signupPayload = JSON.stringify({
      username: generateUsername(),
      email: email,
      password: password,
    });

    const signupStart = Date.now();
    const signupRes = http.post(`${BASE_URL}/api/v1/auth/signup`, signupPayload, {
      headers: { 'Content-Type': 'application/json' },
    });
    authLatency.add(Date.now() - signupStart);

    check(signupRes, {
      'signup successful': (r) => r.status === 201,
    }) || errorRate.add(1);

    sleep(3);

    // Login
    const loginPayload = JSON.stringify({
      email: email,
      password: password,
    });

    const loginStart = Date.now();
    const loginRes = http.post(`${BASE_URL}/api/v1/auth/login`, loginPayload, {
      headers: { 'Content-Type': 'application/json' },
    });
    authLatency.add(Date.now() - loginStart);

    check(loginRes, {
      'login successful': (r) => r.status === 200,
    }) || errorRate.add(1);

    sleep(5);

    // Check upload service
    const uploadHealthRes = http.get(`${UPLOAD_URL}/health`);
    check(uploadHealthRes, {
      'upload service healthy': (r) => r.status === 200,
    }) || errorRate.add(1);

    sleep(3);
  });

  // Random think time between user actions
  sleep(Math.random() * 10 + 5); // 5-15 seconds
}

