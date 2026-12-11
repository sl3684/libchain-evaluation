'use strict';
// Human operator, query: look up one battery by its ID (QueryBattery).
const { Base } = require('./common');
class HumanQuery extends Base {
  async submitTransaction() {
    await this.request('QueryBattery', [this.pick(this.fx.assessmentPool).batteryId], true);
  }
}
module.exports.createWorkloadModule = () => new HumanQuery();
