// Storage backend for configurations C1 and C2: the reduced chaincode on Fabric.
// One Gateway connection per agent role is opened at startup and reused for every request;
// each transaction is signed with the certificate of the role that submitted it.
const fs = require('fs');
const path = require('path');
const { Gateway, DefaultEventHandlerStrategies } = require('fabric-network');

const WRITE_FUNCTIONS = {
  REGISTRATION: 'RegisterBattery',
  VEHICLE_BINDING: 'BindVehicle',
  MAINTENANCE: 'AddMaintenance',
  EOL_ASSESSMENT: 'AddEolAssessment',
  RECYCLING_CLAIM: 'AddRecyclingClaim',
};

function readIdentity(usersDir, role, domain, mspId) {
  const msp = path.join(usersDir, `${role}@${domain}`, 'msp');
  const keyDir = path.join(msp, 'keystore');
  const keyFile = fs.readdirSync(keyDir).find((name) => !name.startsWith('.'));
  return {
    credentials: {
      certificate: fs.readFileSync(path.join(msp, 'signcerts/cert.pem'), 'utf8'),
      privateKey: fs.readFileSync(path.join(keyDir, keyFile), 'utf8'),
    },
    mspId,
    type: 'X.509',
  };
}

// A write returns once it is committed on the submitter's own organization's peers ("org", the SDK
// default) or on every peer of the channel ("network"). With "network", a record submitted right after
// another one is always endorsed against the same state on both organizations.
const COMMIT_STRATEGIES = {
  org: DefaultEventHandlerStrategies.MSPID_SCOPE_ALLFORTX,
  network: DefaultEventHandlerStrategies.NETWORK_SCOPE_ALLFORTX,
};

async function createFabricStore({ connectionProfile, usersDir, domain, mspId, channel, chaincode, roles, commitScope = 'org' }) {
  if (!COMMIT_STRATEGIES[commitScope]) throw new Error(`commit scope must be one of ${Object.keys(COMMIT_STRATEGIES).join(', ')}`);
  const profile = JSON.parse(fs.readFileSync(connectionProfile, 'utf8'));
  const contracts = {};
  const gateways = [];
  for (const role of roles) {
    const gateway = new Gateway();
    await gateway.connect(profile, {
      identity: readIdentity(usersDir, role, domain, mspId),
      discovery: { enabled: true, asLocalhost: true },
      eventHandlerOptions: { strategy: COMMIT_STRATEGIES[commitScope] },
    });
    contracts[role] = (await gateway.getNetwork(channel)).getContract(chaincode);
    gateways.push(gateway);
  }
  const anyContract = contracts[roles[0]];

  return {
    name: `fabric:${chaincode}`,
    async write(role, event, batteryId, record) {
      const result = await contracts[role].submitTransaction(WRITE_FUNCTIONS[event], batteryId, JSON.stringify(record));
      return JSON.parse(result.toString());
    },
    async getBattery(batteryId) {
      return JSON.parse((await anyContract.evaluateTransaction('QueryBattery', batteryId)).toString());
    },
    async getHistory(batteryId) {
      return JSON.parse((await anyContract.evaluateTransaction('GetBatteryHistory', batteryId)).toString());
    },
    async describe() {
      return { ...JSON.parse((await anyContract.evaluateTransaction('GetConfig')).toString()), commitScope };
    },
    close() {
      gateways.forEach((gateway) => gateway.disconnect());
    },
  };
}

module.exports = { createFabricStore };
