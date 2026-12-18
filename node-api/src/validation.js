const MAX_DIMENSION = 100;

function matrixError(name, matrix) {
  if (!Array.isArray(matrix) || matrix.length === 0 || !Array.isArray(matrix[0]) || matrix[0].length === 0) {
    return `matrix "${name}" must be a non-empty array of non-empty arrays`;
  }
  if (matrix.length > MAX_DIMENSION || matrix[0].length > MAX_DIMENSION) {
    return `matrix "${name}" cannot exceed ${MAX_DIMENSION}x${MAX_DIMENSION}`;
  }
  const columns = matrix[0].length;
  for (const row of matrix) {
    if (!Array.isArray(row) || row.length !== columns) {
      return `matrix "${name}" must be rectangular: all rows need ${columns} values`;
    }
    if (!row.every((v) => typeof v === 'number' && Number.isFinite(v))) {
      return `matrix "${name}" must contain only finite numbers`;
    }
  }
  return null;
}

/** Returns a message describing why body is invalid, or null if it is valid. */
function validateStatsRequest(body) {
  const matrices = body?.matrices;
  if (matrices === null || typeof matrices !== 'object' || Array.isArray(matrices)) {
    return 'body must be {"matrices": {"<name>": [[number, ...], ...], ...}}';
  }
  const entries = Object.entries(matrices);
  if (entries.length === 0) {
    return 'at least one matrix is required';
  }
  for (const [name, matrix] of entries) {
    const error = matrixError(name, matrix);
    if (error) return error;
  }
  return null;
}

module.exports = { validateStatsRequest, MAX_DIMENSION };
