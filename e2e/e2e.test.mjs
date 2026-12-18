// End-to-end tests against running services (docker compose or Cloud Run).
// Configure with QR_API_URL, STATS_API_URL, DEMO_USER and DEMO_PASSWORD.
import { test, before } from 'node:test';
import assert from 'node:assert/strict';

const QR_API_URL = (process.env.QR_API_URL || 'http://localhost:8080').replace(/\/$/, '');
const STATS_API_URL = (process.env.STATS_API_URL || 'http://localhost:3000').replace(/\/$/, '');
const TOLERANCE = 1e-9;

let token;

async function call(url, { method = 'POST', body, bearer = token } = {}) {
  const headers = { 'Content-Type': 'application/json' };
  if (bearer) headers.Authorization = `Bearer ${bearer}`;
  const res = await fetch(url, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await res.text();
  return { status: res.status, body: text ? JSON.parse(text) : null };
}

const multiply = (a, b) => a.map((row) => b[0].map((_, j) => row.reduce((acc, v, k) => acc + v * b[k][j], 0)));
const transpose = (a) => a[0].map((_, j) => a.map((row) => row[j]));
const identity = (n) => Array.from({ length: n }, (_, i) => Array.from({ length: n }, (_, j) => (i === j ? 1 : 0)));

function assertMatrixClose(actual, expected, label) {
  assert.equal(actual.length, expected.length, `${label}: row count`);
  expected.forEach((row, i) => row.forEach((value, j) => {
    assert.ok(Math.abs(actual[i][j] - value) < TOLERANCE, `${label}[${i}][${j}] = ${actual[i][j]}, want ${value}`);
  }));
}

before(async () => {
  const res = await call(`${QR_API_URL}/api/auth/login`, {
    bearer: null,
    body: { username: process.env.DEMO_USER, password: process.env.DEMO_PASSWORD },
  });
  assert.equal(res.status, 200, `login failed: ${JSON.stringify(res.body)}`);
  token = res.body.token;
});

test('both services are healthy', async () => {
  for (const base of [QR_API_URL, STATS_API_URL]) {
    const res = await call(`${base}/health`, { method: 'GET', bearer: null });
    assert.equal(res.status, 200, base);
  }
});

test('CA1 + CA8: Go API returns a valid QR of a rectangular matrix', async () => {
  const matrix = [[1, 2], [3, 4], [5, 6]];
  const res = await call(`${QR_API_URL}/api/qr`, { body: { matrix } });

  assert.equal(res.status, 200, JSON.stringify(res.body));
  const { q, r } = res.body;
  assertMatrixClose(multiply(q, r), matrix, 'Q·R');
  assertMatrixClose(multiply(transpose(q), q), identity(3), 'QᵀQ');
  r.forEach((row, i) => row.forEach((v, j) => {
    if (j < i) assert.equal(v, 0, `R[${i}][${j}] must be 0`);
  }));
});

test('CA2 + CA3 + CA8: statistics come from Node over HTTP and match Q and R', async () => {
  const res = await call(`${QR_API_URL}/api/qr`, { body: { matrix: [[12, -51, 4], [6, 167, -68], [-4, 24, -41]] } });

  assert.equal(res.status, 200, JSON.stringify(res.body));
  const values = [...res.body.q.flat(), ...res.body.r.flat()];
  const sum = values.reduce((a, b) => a + b, 0);
  const { statistics } = res.body;
  assert.equal(statistics.max, Math.max(...values));
  assert.equal(statistics.min, Math.min(...values));
  assert.ok(Math.abs(statistics.sum - sum) < TOLERANCE);
  assert.ok(Math.abs(statistics.average - sum / values.length) < TOLERANCE);
  assert.deepEqual(Object.keys(statistics.perMatrix), ['q', 'r']);
});

test('CA4 + CA8: a diagonal input yields a diagonal R', async () => {
  const diagonal = await call(`${QR_API_URL}/api/qr`, { body: { matrix: [[2, 0], [0, 3]] } });
  assert.equal(diagonal.status, 200);
  assert.equal(diagonal.body.statistics.isAnyDiagonal, true);

  const general = await call(`${QR_API_URL}/api/qr`, { body: { matrix: [[1, 2], [3, 4]] } });
  assert.equal(general.status, 200);
  assert.equal(general.body.statistics.isAnyDiagonal, false);
});

test('CA6: both APIs reject requests without a valid token', async () => {
  const qr = await call(`${QR_API_URL}/api/qr`, { bearer: null, body: { matrix: [[1]] } });
  const stats = await call(`${STATS_API_URL}/api/stats`, { bearer: 'not-a-jwt', body: { matrices: { q: [[1]] } } });
  const badLogin = await call(`${QR_API_URL}/api/auth/login`, { bearer: null, body: { username: 'x', password: 'y' } });

  assert.equal(qr.status, 401);
  assert.equal(stats.status, 401);
  assert.equal(badLogin.status, 401);
});

test('CA6: the token issued by Go is accepted by Node', async () => {
  const res = await call(`${STATS_API_URL}/api/stats`, { body: { matrices: { a: [[1, 0], [0, 2]] } } });
  assert.equal(res.status, 200, JSON.stringify(res.body));
  assert.equal(res.body.isAnyDiagonal, true);
});

test('CA7: invalid matrices are rejected with 400 and a message', async () => {
  const qr = await call(`${QR_API_URL}/api/qr`, { body: { matrix: [[1, 2], [3]] } });
  const stats = await call(`${STATS_API_URL}/api/stats`, { body: { matrices: { q: [[1, 'x']] } } });

  assert.equal(qr.status, 400);
  assert.equal(typeof qr.body.error, 'string');
  assert.equal(stats.status, 400);
  assert.equal(typeof stats.body.error, 'string');
});

test('CA10: the Go API serves the frontend', async () => {
  const res = await fetch(`${QR_API_URL}/`);
  const html = await res.text();
  assert.equal(res.status, 200);
  assert.match(html, /Factorización QR/);
});
