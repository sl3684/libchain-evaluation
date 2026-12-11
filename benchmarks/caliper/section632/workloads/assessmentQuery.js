'use strict';
// Assessment service, query: read a battery's assessment and maintenance records (QueryMaintenanceEventsByBattery).
const { Base } = require('./common');
class AssessmentQuery extends Base {
  async submitTransaction() {
    await this.request('QueryMaintenanceEventsByBattery', [this.pick(this.fx.assessmentPool).batteryId], true);
  }
}
module.exports.createWorkloadModule = () => new AssessmentQuery();
