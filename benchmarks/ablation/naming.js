// Configuration labels. Scripts use the manuscript's labels (C1 registry, C2 Fabric without REA checks,
// C3 Fabric with REA checks). The formal runs in legacy-naming.json were recorded under earlier labels
// (C0, C1, C2); these helpers translate between the two when such a run is read.
const LEGACY = require('./legacy-naming.json');
const TO_PAPER = LEGACY.recordedToManuscript;
const TO_RECORDED = Object.fromEntries(Object.entries(TO_PAPER).map(([r, p]) => [p, r]));

const isLegacy = (runId) => LEGACY.runs.some((p) => runId === p || runId.startsWith(`${p}-`));
// Label used in the files of a run for a manuscript configuration, and the reverse.
const recordedLabel = (runId, config) => (isLegacy(runId) ? TO_RECORDED[config] : config);
const paperLabel = (runId, label) => (isLegacy(runId) ? TO_PAPER[label] || label : label);

module.exports = { isLegacy, recordedLabel, paperLabel };
