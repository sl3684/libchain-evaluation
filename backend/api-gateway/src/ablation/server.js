// REST gateway of the reduced prototype used in the ablation study (manuscript Section 6.4).
// The routes, request bodies and responses are the same for every configuration; only the storage
// backend differs. Start one process per configuration:
//   ABLATION_CONFIG=C1|C2|C3  PORT=...  node src/ablation/server.js
const fs = require('fs');
const path = require('path');
const express = require('express');
const { ApiError, fromBackendError } = require('./errors');
const { createFabricStore } = require('./fabricStore');
const { createMongoStore } = require('./mongoStore');

const ROLES = ['battery-manufacturer', 'ev-manufacturer', 'maintainer', 'recycler'];
const CHAINCODES = { C2: 'libchain-c2', C3: 'libchain-c3' };
// Fields the storage backend sets itself; a client cannot supply them.
const SERVER_FIELDS = ['submittedBy', 'submitterMsp', 'submitterRole', 'txId', 'txTimestamp'];

function requireEnv(name) {
  if (!process.env[name]) throw new Error(`${name} is not set`);
  return process.env[name];
}

async function createStore(config) {
  if (config === 'C1') return createMongoStore({ url: requireEnv('MONGO_URL') });
  if (CHAINCODES[config]) {
    const adminMsp = requireEnv('FABRIC_MSP_PATH'); // .../users/Admin@<domain>/msp
    const usersDir = path.dirname(path.dirname(adminMsp));
    const domain = path.basename(path.dirname(adminMsp)).split('@')[1];
    return createFabricStore({
      connectionProfile: requireEnv('FABRIC_CONNECTION_PROFILE'),
      usersDir,
      domain,
      mspId: requireEnv('FABRIC_MSP_ID'),
      channel: process.env.FABRIC_CHANNEL || 'mychannel',
      chaincode: CHAINCODES[config],
      roles: ROLES,
      commitScope: process.env.ABLATION_COMMIT_SCOPE || 'org',
    });
  }
  throw new Error(`ABLATION_CONFIG must be one of C1, ${Object.keys(CHAINCODES).join(', ')}`);
}

// Every request must carry "Authorization: Bearer <token>"; the token decides the submitter's role.
function authenticator(tokenFile) {
  const roleByToken = new Map(Object.entries(JSON.parse(fs.readFileSync(tokenFile, 'utf8'))).map(([role, token]) => [token, role]));
  return (req, res, next) => {
    const match = /^Bearer (.+)$/.exec(req.headers.authorization || '');
    const role = match && roleByToken.get(match[1]);
    if (!role) return next(new ApiError('UNAUTHENTICATED', 'a valid bearer token is required'));
    req.role = role;
    return next();
  };
}

function recordFrom(body) {
  if (!body || typeof body !== 'object' || Array.isArray(body)) throw new ApiError('BAD_REQUEST', 'request body must be a JSON object');
  const record = { ...body };
  SERVER_FIELDS.forEach((field) => delete record[field]);
  delete record.batteryId;
  return record;
}

async function main() {
  const config = (process.env.ABLATION_CONFIG || '').toUpperCase();
  const store = await createStore(config);
  const app = express();
  app.use(express.json({ limit: '100kb' }));
  app.use('/api/v1', authenticator(requireEnv('ABLATION_TOKEN_FILE')));

  const route = (handler) => (req, res, next) => Promise.resolve(handler(req, res)).catch(next);
  const write = (event, batteryIdOf) => route(async (req, res) => {
    const batteryId = String(batteryIdOf(req) || '').trim();
    if (!batteryId) throw new ApiError('BAD_REQUEST', 'batteryId is required');
    const record = recordFrom(req.body);
    const battery = await store.write(req.role, event, batteryId, record);
    res.status(201).json({ batteryId, recordId: record.recordId, status: battery.status });
  });

  app.post('/api/v1/batteries', write('REGISTRATION', (req) => req.body && req.body.batteryId));
  app.post('/api/v1/batteries/:batteryId/vehicle-binding', write('VEHICLE_BINDING', (req) => req.params.batteryId));
  app.post('/api/v1/batteries/:batteryId/maintenance', write('MAINTENANCE', (req) => req.params.batteryId));
  app.post('/api/v1/batteries/:batteryId/eol-assessment', write('EOL_ASSESSMENT', (req) => req.params.batteryId));
  app.post('/api/v1/batteries/:batteryId/recycling-claim', write('RECYCLING_CLAIM', (req) => req.params.batteryId));
  app.get('/api/v1/batteries/:batteryId', route(async (req, res) => res.json(await store.getBattery(req.params.batteryId))));
  app.get('/api/v1/batteries/:batteryId/history', route(async (req, res) => res.json(await store.getHistory(req.params.batteryId))));
  app.get('/healthz', route(async (req, res) => res.json({ config, store: store.name, settings: await store.describe() })));

  app.use((req, res) => res.status(404).json({ code: 'NOT_FOUND', message: `no route for ${req.method} ${req.originalUrl}` }));
  // eslint-disable-next-line no-unused-vars
  app.use((error, req, res, next) => {
    const apiError = error.type === 'entity.parse.failed' ? new ApiError('BAD_REQUEST', 'request body is not valid JSON') : fromBackendError(error);
    res.status(apiError.status).json({ code: apiError.code, message: apiError.message });
  });

  const port = Number(process.env.PORT || 3102);
  const server = app.listen(port, () => console.log(`ablation gateway ${config} (${store.name}) listening on http://localhost:${port}`));
  const stop = () => { server.close(); store.close(); process.exit(0); };
  process.on('SIGINT', stop);
  process.on('SIGTERM', stop);
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
