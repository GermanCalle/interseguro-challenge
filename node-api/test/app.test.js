const request = require('supertest');
const jwt = require('jsonwebtoken');
const { createApp } = require('../src/app');

const secret = 'test-secret';
const app = createApp({ jwtSecret: secret });
const token = jwt.sign({ sub: 'tester' }, secret, { algorithm: 'HS256', expiresIn: '1h' });

const qrResult = {
  matrices: {
    q: [[0.6, -0.8], [0.8, 0.6]],
    r: [[5], [0]],
  },
};

function postStats(body, bearer = token) {
  const req = request(app).post('/api/stats');
  if (bearer) req.set('Authorization', `Bearer ${bearer}`);
  return req.send(body);
}

describe('POST /api/stats', () => {
  test('CA3 returns max, min, average and sum of the QR result', async () => {
    const res = await postStats(qrResult);
    expect(res.status).toBe(200);
    expect(res.body).toMatchObject({ max: 5, min: -0.8 });
    expect(res.body.sum).toBeCloseTo(6.2, 12);
    expect(res.body.average).toBeCloseTo(6.2 / 6, 12);
    expect(Object.keys(res.body.perMatrix)).toEqual(['q', 'r']);
  });

  test('CA4 reports whether any matrix is diagonal', async () => {
    const res = await postStats(qrResult);
    expect(res.body.isAnyDiagonal).toBe(true);
    expect(res.body.perMatrix.q.isDiagonal).toBe(false);
    expect(res.body.perMatrix.r.isDiagonal).toBe(true);
  });
});

describe('CA6 JWT protection', () => {
  const cases = {
    'missing token': null,
    'malformed token': 'not-a-jwt',
    'expired token': jwt.sign({ sub: 'tester', exp: Math.floor(Date.now() / 1000) - 60 }, secret),
    'wrong signing secret': jwt.sign({ sub: 'tester' }, 'another-secret', { expiresIn: '1h' }),
    'token without expiration': jwt.sign({ sub: 'tester' }, secret),
    'unsigned token': jwt.sign({ sub: 'tester' }, null, { algorithm: 'none', expiresIn: '1h' }),
  };

  test.each(Object.entries(cases))('%s is rejected with 401', async (_, bearer) => {
    const res = await postStats(qrResult, bearer);
    expect(res.status).toBe(401);
    expect(res.body.error).toEqual(expect.any(String));
  });

  test('token issued by the Go API format (HS256, sub, exp) is accepted', async () => {
    const res = await postStats(qrResult);
    expect(res.status).toBe(200);
  });
});

describe('CA7 input validation', () => {
  const tooLarge = { matrices: { q: [Array.from({ length: 101 }, () => 1)] } };
  const cases = {
    'missing matrices': {},
    'matrices is an array': { matrices: [[[1]]] },
    'no matrices': { matrices: {} },
    'empty matrix': { matrices: { q: [] } },
    'empty row': { matrices: { q: [[]] } },
    'ragged rows': { matrices: { q: [[1, 2], [3]] } },
    'string value': { matrices: { q: [[1, '2']] } },
    'null value': { matrices: { q: [[1, null]] } },
    'flat array': { matrices: { q: [1, 2] } },
    'more than 100 columns': tooLarge,
  };

  test.each(Object.entries(cases))('%s returns 400 with a message', async (_, body) => {
    const res = await postStats(body);
    expect(res.status).toBe(400);
    expect(res.body.error).toEqual(expect.any(String));
  });

  test('malformed JSON returns 400 with a message', async () => {
    const res = await request(app)
      .post('/api/stats')
      .set('Authorization', `Bearer ${token}`)
      .set('Content-Type', 'application/json')
      .send('{"matrices":');
    expect(res.status).toBe(400);
    expect(res.body.error).toEqual(expect.any(String));
  });
});

describe('GET /health', () => {
  test('is public', async () => {
    const res = await request(app).get('/health');
    expect(res.status).toBe(200);
    expect(res.body).toEqual({ status: 'ok' });
  });
});
