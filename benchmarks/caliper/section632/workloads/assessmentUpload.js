'use strict';
// Assessment service, upload: the SoH estimation service records an assessment (AddSohAssessment).
const crypto = require('crypto');
const { Base } = require('./common');
class AssessmentUpload extends Base {
  async initializeWorkloadModule(...a) {
    await super.initializeWorkloadModule(...a);
    this.pool = this.sharedPool('assessment', this.fx.assessmentPool);
  }
  async submitTransaction() {
    const target = this.pool.take();
    // Each assessment covers the next stretch of mileage, as the chaincode requires.
    const startKm = target.km;
    const endKm = startKm + 100;
    const detail = { sohPct: 90, dataSha256: crypto.randomBytes(32).toString('hex'), modelName: 'benchmark', modelVersion: '1', windowStartKm: startKm, windowEndKm: endKm };
    const now = new Date().toISOString();
    try {
      const result = await this.request('AddSohAssessment', [target.batteryId, target.vin, now, 'SVC-1', 'SoH service', 'assessment-service', JSON.stringify(detail), '', 's632', now], false);
      if (Base.succeeded(result)) target.km = endKm;
    } finally {
      this.pool.give(target);
    }
  }
  async cleanupWorkloadModule() {
    if (this.pool.exhausted) console.log(`[s632] ${this.tag} assessment pool exhausted ${this.pool.exhausted} times`);
  }
}
module.exports.createWorkloadModule = () => new AssessmentUpload();
