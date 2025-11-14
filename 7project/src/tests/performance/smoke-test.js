import http from 'k6/http';
import { check, group, sleep } from 'k6';

// Smoke Test Configuration - Quick validation
export const options = {
  vus: 1,
  duration: '1m',
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.01'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const UPLOAD_URL = __ENV.UPLOAD_URL || 'http://localhost:8081';

export default function () {
  group('Smoke Test - Basic Functionality', () => {
    // Test 1: Auth service health
    const authHealth = http.get(`${BASE_URL}/api/v1/auth/healthz`);
    check(authHealth, {
      'auth service is up': (r) => r.status === 200,
    });

    // Test 2: Upload service health
    const uploadHealth = http.get(`${UPLOAD_URL}/health`);
    check(uploadHealth, {
      'upload service is up': (r) => r.status === 200,
    });

    // Test 3: OAuth endpoints respond
    const googleOAuth = http.get(`${BASE_URL}/api/v1/auth/google/login`, {
      redirects: 0,
    });
    check(googleOAuth, {
      'google oauth redirects': (r) => r.status === 307 || r.status === 302,
    });

    const microsoftOAuth = http.get(`${BASE_URL}/api/v1/auth/microsoft/login`, {
      redirects: 0,
    });
    check(microsoftOAuth, {
      'microsoft oauth redirects': (r) => r.status === 307 || r.status === 302,
    });

    // Test 4: Basic signup/login flow
    const email = `smoke_${Date.now()}@example.com`;
    const username = `smoketest_${Date.now()}`;
    const password = 'SmokeTest123!';

    const signupPayload = JSON.stringify({
      username: username,
      email: email,
      password: password,
    });

    const signupRes = http.post(`${BASE_URL}/api/v1/auth/signup`, signupPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(signupRes, {
      'signup works': (r) => r.status === 201,
    });

    sleep(1);

    const loginPayload = JSON.stringify({
      email: email,
      password: password,
    });

    const loginRes = http.post(`${BASE_URL}/api/v1/auth/login`, loginPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(loginRes, {
      'login works': (r) => r.status === 200,
      'returns token': (r) => {
        try {
          const body = JSON.parse(r.body);
          return body.access_token !== undefined;
        } catch (e) {
          return false;
        }
      },
    });
  });

  sleep(1);
}

