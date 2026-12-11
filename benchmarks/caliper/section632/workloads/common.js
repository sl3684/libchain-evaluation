'use strict';
// Shared pieces of the Section 6.3.2 workloads.
const fs = require('fs');
const path = require('path');
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');

let cached = null;
const pools = {};
function fixtures() {
  if (!cached) cached = JSON.parse(fs.readFileSync(path.join(__dirname, '../fixtures.json'), 'utf8'));
  return cached;
}

// A pool of ledger objects that must not be written by two transactions at once. take() hands out
// an idle entry; give() returns it once its transaction has finished. If every entry is busy the
// oldest one is reused, which may cause a conflict; `exhausted` counts how often that happened.
class Pool {
  constructor(entries) {
    this.idle = entries.slice();
    this.busy = [];
    this.exhausted = 0;
  }
  take() {
    let entry = this.idle.shift();
    if (!entry) { entry = this.busy.shift(); this.exhausted++; }
    this.busy.push(entry);
    return entry;
  }
  give(entry) {
    const at = this.busy.indexOf(entry);
    if (at >= 0) this.busy.splice(at, 1);
    if (!this.idle.includes(entry)) this.idle.push(entry);
  }
}

class Base extends WorkloadModuleBase {
  async initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext) {
    await super.initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext);
    this.fx = fixtures();
    this.seq = 0;
    this.tag = `r${roundIndex}w${workerIndex}`;
    // Each worker owns its own share of a pool, so workers never write the same object. The pool
    // lives for the whole benchmark: a later round must see what earlier rounds did to the ledger
    // (which battery is in which vehicle, how far each battery's assessments have progressed).
    this.sharedPool = (name, list) => {
      if (!pools[name]) pools[name] = new Pool(list.filter((_, i) => i % totalWorkers === workerIndex).map((e) => ({ ...e, km: 0 })));
      return pools[name];
    };
  }
  request(contractFunction, contractArguments, readOnly) {
    return this.sutAdapter.sendRequests({ contractId: 'ev-lifecycle', contractFunction, contractArguments, invokerIdentity: 'User1', readOnly });
  }
  static succeeded(result) {
    const status = Array.isArray(result) ? result[0] : result;
    return Boolean(status && status.GetStatus && status.GetStatus() === 'success');
  }
  pick(list) { return list[Math.floor(Math.random() * list.length)]; }
}

module.exports = { Base, Pool };
