const jwt = require('jsonwebtoken');

const INVALID_TOKEN = 'missing, invalid or expired token';

/** Accepts only HS256 Bearer tokens signed with secret that carry exp. */
function requireToken(secret) {
  return (req, res, next) => {
    const [scheme, token] = (req.get('Authorization') || '').split(' ');
    if (scheme !== 'Bearer' || !token) {
      return res.status(401).json({ error: INVALID_TOKEN });
    }
    try {
      const payload = jwt.verify(token, secret, { algorithms: ['HS256'] });
      if (typeof payload.exp !== 'number') {
        return res.status(401).json({ error: INVALID_TOKEN });
      }
      req.user = payload.sub;
      return next();
    } catch {
      return res.status(401).json({ error: INVALID_TOKEN });
    }
  };
}

module.exports = { requireToken };
