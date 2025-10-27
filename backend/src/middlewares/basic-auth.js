const { ApiError } = require("../utils");

const basicAuth = (req, res, next) => {
  const authHeader = req.headers.authorization;
  
  if (!authHeader || !authHeader.startsWith('Basic ')) {
    throw new ApiError(401, "Basic authentication required");
  }

  const base64Credentials = authHeader.split(' ')[1];
  const credentials = Buffer.from(base64Credentials, 'base64').toString('ascii');
  const [username, password] = credentials.split(':');

  const expectedUsername = process.env.SERVICE_AUTH_USERNAME;
  const expectedPassword = process.env.SERVICE_AUTH_PASSWORD;

  if (!expectedUsername || !expectedPassword) {
    throw new ApiError(500, "Service authentication not configured");
  }

  if (username !== expectedUsername || password !== expectedPassword) {
    throw new ApiError(401, "Invalid service credentials");
  }

  next();
};

module.exports = { basicAuth };
