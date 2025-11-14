import http from 'k6/http';
import { check, group, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Stress Test Configuration - Find breaking point
export const options = {
  stages: [
    { duration: '2m', target: 50 },   // Ramp up to 50 users
    { duration: '2m', target: 100 },  // Ramp up to 100 users
    { duration: '2m', target: 200 },  // Ramp up to 200 users
    { duration: '2m', target: 300 },  // Ramp up to 300 users
    { duration: '5m', target: 300 },  // Hold at 300 users
    { duration: '2m', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<3000'], // More lenient for stress test
    errors: ['rate<0.25'],              // Higher error tolerance
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const UPLOAD_URL = __ENV.UPLOAD_URL || 'http://localhost:8081';

function generateEmail() {
  return `stress_${Date.now()}_${Math.random().toString(36).substring(7)}@example.com`;
}

function generateUsername() {
  return `user_${Date.now()}_${Math.random().toString(36).substring(7)}`;
}

export default function () {
  // Mix of different operations
  const scenario = Math.floor(Math.random() * 4);

  switch (scenario) {
    case 0:
      group('Health Checks', () => {
        http.get(`${BASE_URL}/api/v1/auth/healthz`);
        http.get(`${UPLOAD_URL}/health`);
      });
      break;

    case 1:
      group('User Registration', () => {
        const payload = JSON.stringify({
          username: generateUsername(),
          email: generateEmail(),
          password: 'StressTest123!',
        });
        http.post(`${BASE_URL}/api/v1/auth/signup`, payload, {
          headers: { 'Content-Type': 'application/json' },
        });
      });
      break;

    case 2:
      group('User Login Flow', () => {
        const email = generateEmail();
        const password = 'StressTest123!';

        // Signup
        const signupPayload = JSON.stringify({
          username: generateUsername(),
          email: email,
          password: password,
        });
        http.post(`${BASE_URL}/api/v1/auth/signup`, signupPayload, {
          headers: { 'Content-Type': 'application/json' },
        });

        sleep(0.5);

        // Login
        const loginPayload = JSON.stringify({
          email: email,
          password: password,
        });
        http.post(`${BASE_URL}/api/v1/auth/login`, loginPayload, {
          headers: { 'Content-Type': 'application/json' },
        });
      });
      break;

    case 3:
      group('OAuth Redirects', () => {
        http.get(`${BASE_URL}/api/v1/auth/google/login`, { redirects: 0 });
        http.get(`${BASE_URL}/api/v1/auth/microsoft/login`, { redirects: 0 });
      });
      break;
  }

  sleep(Math.random() * 3); // Random sleep between 0-3s
}

