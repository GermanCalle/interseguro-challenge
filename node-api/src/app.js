const express = require('express');
const { requireToken } = require('./auth');
const { validateStatsRequest } = require('./validation');
const { computeStatistics } = require('./statistics');

/**
 * GET  /health      liveness, public
 * POST /api/stats   {matrices: {name: number[][]}} -> statistics, requires Bearer token
 */
function createApp({ jwtSecret }) {
  const app = express();
  app.disable('x-powered-by');
  // Two 100x100 matrices of full-precision doubles are ~400 KB of JSON.
  app.use(express.json({ limit: '1mb' }));

  app.get('/health', (req, res) => res.json({ status: 'ok' }));

  app.post('/api/stats', requireToken(jwtSecret), (req, res) => {
    const error = validateStatsRequest(req.body);
    if (error) return res.status(400).json({ error });
    return res.json(computeStatistics(req.body.matrices));
  });

  app.use((req, res) => res.status(404).json({ error: 'not found' }));

  app.use((err, req, res, next) => {
    const status = err.status || err.statusCode || 500;
    const message = status === 500 ? 'internal error' : 'body must be valid JSON within 1 MB';
    res.status(status).json({ error: message });
  });

  return app;
}

module.exports = { createApp };
