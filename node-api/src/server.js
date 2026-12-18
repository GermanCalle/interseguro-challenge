const { createApp } = require('./app');

const jwtSecret = process.env.JWT_SECRET;
if (!jwtSecret) {
  console.error('missing required environment variable JWT_SECRET');
  process.exit(1);
}

const port = Number(process.env.PORT) || 3000;
createApp({ jwtSecret }).listen(port, () => {
  console.log(`stats-api listening on port ${port}`);
});
