'use strict';
// IoT device, upload: a swap station reports a battery swap (AddSwapEvent).
const { Base } = require('./common');
class IotUpload extends Base {
  async initializeWorkloadModule(...a) {
    await super.initializeWorkloadModule(...a);
    this.pool = this.sharedPool('swap', this.fx.swapPool);
  }
  async submitTransaction() {
    const vehicle = this.pool.take();
    const km = vehicle.km + 50;
    const now = new Date().toISOString();
    try {
      const result = await this.request('AddSwapEvent', [vehicle.vin, now, vehicle.installed, vehicle.spare, 'STATION-1', 'Benchmark swap station', 'IOT-1', String(km), 's632', now], false);
      // Only a committed swap changes which battery is in the vehicle.
      if (Base.succeeded(result)) [vehicle.installed, vehicle.spare, vehicle.km] = [vehicle.spare, vehicle.installed, km];
    } finally {
      this.pool.give(vehicle);
    }
  }
  async cleanupWorkloadModule() {
    if (this.pool.exhausted) console.log(`[s632] ${this.tag} swap pool exhausted ${this.pool.exhausted} times`);
  }
}
module.exports.createWorkloadModule = () => new IotUpload();
