// Storage backend for configuration C1: a standalone MongoDB registry.
// It stores the same battery document as the reduced chaincode and applies the same basic
// validation (existence, duplicates, malformed input). It has no lifecycle checks, no endorsement
// and no history: a document holds only its current content.
const crypto = require('crypto');
const { MongoClient } = require('mongodb');
const { ApiError } = require('./errors');

const RECORD_ARRAY = {
  VEHICLE_BINDING: 'vehicleBindings',
  MAINTENANCE: 'maintenance',
  EOL_ASSESSMENT: 'eolAssessments',
  RECYCLING_CLAIM: 'recyclingClaims',
};
const RECORD_ID_PATHS = ['registration.recordId', ...Object.values(RECORD_ARRAY).map((name) => `${name}.recordId`)];

// Same transitions as statusAfter() in the chaincode; maintenance leaves the status unchanged.
function statusAfter(event, outcome) {
  switch (event) {
    case 'REGISTRATION': return 'REGISTERED';
    case 'VEHICLE_BINDING': return 'IN_SERVICE';
    case 'EOL_ASSESSMENT': return outcome === 'SECOND_LIFE' ? 'ASSESSED_FOR_SECOND_LIFE' : 'ASSESSED_FOR_RECYCLING';
    case 'RECYCLING_CLAIM': return 'RECYCLED';
    default: return null;
  }
}

// Same basic validation as the chaincode, in the same order.
function validate(event, record) {
  if (typeof record.recordId !== 'string' || !record.recordId.trim()) throw new ApiError('BAD_REQUEST', 'recordId is required');
  record.recordId = record.recordId.trim();
  if (event === 'VEHICLE_BINDING' && !(typeof record.vin === 'string' && record.vin.trim())) throw new ApiError('BAD_REQUEST', 'vin is required');
  if (event === 'EOL_ASSESSMENT' && record.outcome !== 'RECYCLING' && record.outcome !== 'SECOND_LIFE') {
    throw new ApiError('BAD_REQUEST', 'outcome must be RECYCLING or SECOND_LIFE');
  }
}

const strip = ({ _id, ...doc }) => doc;

async function createMongoStore({ url }) {
  // A write is acknowledged only once it is journaled on a majority of the replica set.
  const client = new MongoClient(url, { writeConcern: { w: 'majority', journal: true }, maxPoolSize: 100 });
  await client.connect();
  const db = client.db();
  const batteries = db.collection('batteries');

  return {
    name: `mongodb:${db.databaseName}`,
    async write(role, event, batteryId, record) {
      validate(event, record);
      const now = new Date().toISOString();
      const stamped = { ...record, submittedBy: role, submitterMsp: 'C1', submitterRole: role, txId: crypto.randomUUID(), txTimestamp: now };

      if (event === 'REGISTRATION') {
        const doc = {
          _id: batteryId, docType: 'Battery', batteryId, status: statusAfter(event), registration: stamped,
          vehicleBindings: [], maintenance: [], eolAssessments: [], recyclingClaims: [], createdAt: now, updatedAt: now,
        };
        try {
          await batteries.insertOne(doc);
        } catch (error) {
          if (error.code === 11000) throw new ApiError('DUPLICATE', `battery ${batteryId} already exists`);
          throw error;
        }
        return strip(doc);
      }

      // One atomic update: append the record unless its ID is already used on this battery.
      const status = statusAfter(event, record.outcome);
      const unused = Object.fromEntries(RECORD_ID_PATHS.map((path) => [path, { $ne: record.recordId }]));
      const updated = await batteries.findOneAndUpdate(
        { _id: batteryId, ...unused },
        { $push: { [RECORD_ARRAY[event]]: stamped }, $set: { updatedAt: now, ...(status ? { status } : {}) } },
        { returnDocument: 'after' },
      );
      if (updated) return strip(updated);
      if (await batteries.findOne({ _id: batteryId }, { projection: { _id: 1 } })) {
        throw new ApiError('DUPLICATE', `record ${record.recordId} already exists on battery ${batteryId}`);
      }
      throw new ApiError('NOT_FOUND', `battery ${batteryId} does not exist`);
    },
    async getBattery(batteryId) {
      const doc = await batteries.findOne({ _id: batteryId });
      if (!doc) throw new ApiError('NOT_FOUND', `battery ${batteryId} does not exist`);
      return strip(doc);
    },
    // MongoDB keeps no version history, so the only entry is the current document.
    async getHistory(batteryId) {
      const doc = await this.getBattery(batteryId);
      return [{ txId: null, timestamp: doc.updatedAt, isDelete: false, value: doc }];
    },
    async describe() {
      const info = await db.admin().command({ buildInfo: 1 }).catch(() => ({}));
      return { reaEnabled: false, mongodbVersion: info.version || null, writeConcern: { w: 'majority', journal: true }, history: false };
    },
    close() {
      return client.close();
    },
  };
}

module.exports = { createMongoStore };
