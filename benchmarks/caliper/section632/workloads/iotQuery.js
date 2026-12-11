'use strict';
// IoT device, query: read a battery's swap records (QuerySwapEventsByBattery).
const { Base } = require('./common');
class IotQuery extends Base {
  async submitTransaction() {
    await this.request('QuerySwapEventsByBattery', [this.pick(this.fx.swapPool).installed], true);
  }
}
module.exports.createWorkloadModule = () => new IotQuery();
