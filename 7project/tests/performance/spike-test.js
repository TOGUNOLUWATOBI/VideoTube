import http from 'k6/http';
import { check, group, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Spike Test Configuration - Sudden traffic spikes
export const options = {
  stages: [
    { duration: '10s', target: 10 },   // Normal load
    { duration: '30s', target: 200 },  // Sudden spike!
    { duration: '1m', target: 200 },   // Hold spike
    { duration: '10s', target: 10 },   // Recovery
    { duration: '20s', target: 10 },   // Normal load
  ],
  thresholds: {
    http_req_duration: ['p(95)<2000'], // More lenient for spike test
    errors: ['rate<0.15'],              // Allow slightly higher error rate during spike
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const UPLOAD_URL = __ENV.UPLOAD_URL || 'http://localhost:8081';

function generateEmail() {
  return `spike_${Date.now()}_${Math.random().toString(36).substring(7)}@example.com`;
}

function generateUsername() {
  return `user_${Date.now()}_${Math.random().toString(36).substring(7)}`;
}

export default function () {
  group('Spike Test - Auth Service', () => {
    const healthRes = http.get(`${BASE_URL}/api/v1/auth/healthz`);
    check(healthRes, {
      'health check successful': (r) => r.status === 200,
    }) || errorRate.add(1);

    const signupPayload = JSON.stringify({
      username: generateUsername(),
      email: generateEmail(),
      password: 'SpikeTest123!',
    });

    const signupRes = http.post(`${BASE_URL}/api/v1/auth/signup`, signupPayload, {
      headers: { 'Content-Type': 'application/json' },
    });

    check(signupRes, {
      'signup handles spike': (r) => r.status === 201 || r.status === 503,
    }) || errorRate.add(1);
  });

  sleep(Math.random() * 2); // Random sleep between 0-2s
}

