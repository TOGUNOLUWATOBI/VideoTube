import http from 'k6/http';
import { check, group, sleep } from 'k6';
import { Rate, Counter } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');
const requestCount = new Counter('total_requests');

// Stress Test for Deployed Application - NO SIGNUP (saves SendGrid quota)
export const options = {
  stages: [
    { duration: '1m', target: 20 },   // Warm up
    { duration: '2m', target: 50 },   // Ramp to 50
    { duration: '2m', target: 100 },  // Ramp to 100
    { duration: '3m', target: 150 },  // Ramp to 150
    { duration: '5m', target: 150 },  // Hold at 150
    { duration: '2m', target: 0 },    // Cool down
  ],
  thresholds: {
    http_req_duration: ['p(95)<2000'], // 95% under 2s
    errors: ['rate<0.20'],              // Error rate under 20%
    http_req_failed: ['rate<0.20'],     // Failed requests under 20%
  },
};

// Your deployed application URL
const BASE_URL = __ENV.BASE_URL || 'https://your-domain.com';

export default function () {
  requestCount.add(1);

  // Random scenario selection - ONLY health checks and OAuth (no signup/login)
  const scenario = Math.floor(Math.random() * 2);

  switch (scenario) {
    case 0:
      // Health check
      group('Health Check', () => {
        const res = http.get(`${BASE_URL}/api/v1/auth/healthz`);
        const passed = check(res, {
          'health check ok': (r) => r.status === 200,
        });
        if (!passed) errorRate.add(1);
      });
      break;

    case 1:
      // OAuth redirects (no email sending)
      group('OAuth', () => {
        const res = http.get(`${BASE_URL}/api/v1/auth/google/login`, {
          redirects: 0
        });
        const passed = check(res, {
          'oauth redirects': (r) => r.status === 307 || r.status === 302,
        });
        if (!passed) errorRate.add(1);
      });
      break;
  }

  // Think time between requests
  sleep(Math.random() * 2);
}

// Summary at the end
export function handleSummary(data) {
  console.log('\n=== Stress Test Summary ===\n');

  const metrics = data.metrics;

  console.log('Response Times:');
  console.log(`  p50: ${metrics.http_req_duration?.values?.['p(50)']?.toFixed(2) || 'N/A'}ms`);
  console.log(`  p95: ${metrics.http_req_duration?.values?.['p(95)']?.toFixed(2) || 'N/A'}ms`);
  console.log(`  p99: ${metrics.http_req_duration?.values?.['p(99)']?.toFixed(2) || 'N/A'}ms`);
  console.log('');

  console.log('Results:');
  console.log(`  Total Requests: ${metrics.http_reqs?.values?.count || 'N/A'}`);
  console.log(`  Failed Requests: ${metrics.http_req_failed?.values?.count || 0}`);
  console.log(`  Success Rate: ${((1 - (metrics.http_req_failed?.values?.rate || 0)) * 100).toFixed(2)}%`);
  console.log(`  Error Rate: ${((metrics.errors?.values?.rate || 0) * 100).toFixed(2)}%`);
  console.log(`  Requests/sec: ${metrics.http_reqs?.values?.rate?.toFixed(2) || 'N/A'}`);
  console.log('');

  return {
    'stdout': '',
  };
}
