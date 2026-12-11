'use strict';
// Human operator, upload: a battery manufacturer's operator registers a battery (ManufactureBattery).
const { Base } = require('./common');
class HumanUpload extends Base {
  async submitTransaction() {
    const id = `s632-hu-${this.fx.run}-${this.tag}-${++this.seq}`;
    await this.request('ManufactureBattery', [id, id, this.fx.batteryTypeId, this.fx.manufacturerId, new Date().toISOString()], false);
  }
}
module.exports.createWorkloadModule = () => new HumanUpload();
