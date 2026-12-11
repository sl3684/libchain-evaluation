// Error codes shared by every storage backend, and their HTTP status.
const STATUS = {
  REA_STATE: 409,
  REA_PATHWAY: 409,
  REA_ROLE: 409,
  DUPLICATE: 409,
  BAD_REQUEST: 400,
  NOT_FOUND: 404,
  UNAUTHENTICATED: 401,
  CONFIG_MISSING: 500,
  INTERNAL: 500,
};

class ApiError extends Error {
  constructor(code, message) {
    super(message);
    this.code = STATUS[code] ? code : 'INTERNAL';
    this.status = STATUS[this.code];
  }
}

const CODE_PATTERN = /(REA_STATE|REA_PATHWAY|REA_ROLE|DUPLICATE|BAD_REQUEST|NOT_FOUND|CONFIG_MISSING): ([^\n"]*)/;

// The chaincode prefixes every error with "<CODE>: "; anything else (timeouts, MVCC conflicts,
// endorsement failures) is reported as INTERNAL so it is never counted as an REA rejection.
function fromBackendError(error) {
  if (error instanceof ApiError) return error;
  const text = [error && error.message, ...((error && error.responses) || []).map((r) => r && r.response && r.response.message)]
    .filter(Boolean)
    .join('\n');
  const match = CODE_PATTERN.exec(text);
  if (match) return new ApiError(match[1], match[2].trim());
  // Keep the per-peer details (they follow the first line) so that a failure can be diagnosed from the run log.
  return new ApiError('INTERNAL', text.replace(/\s*\n\s*/g, ' | ').slice(0, 800) || 'unknown error');
}

module.exports = { ApiError, fromBackendError, STATUS };
