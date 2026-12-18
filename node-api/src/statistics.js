const { isDiagonal } = require('./diagonal');

function summarize(matrix) {
  let max = -Infinity;
  let min = Infinity;
  let sum = 0;
  let count = 0;
  for (const row of matrix) {
    for (const value of row) {
      if (value > max) max = value;
      if (value < min) min = value;
      sum += value;
      count += 1;
    }
  }
  return { max, min, sum, count };
}

/**
 * @param {Record<string, number[][]>} matrices validated, non-empty matrices
 * @returns global max, min, average, sum and isAnyDiagonal over every value
 *   of every matrix, plus the same figures per matrix in perMatrix.
 */
function computeStatistics(matrices) {
  const total = { max: -Infinity, min: Infinity, sum: 0, count: 0 };
  const perMatrix = {};

  for (const [name, matrix] of Object.entries(matrices)) {
    const s = summarize(matrix);
    perMatrix[name] = {
      max: s.max,
      min: s.min,
      average: s.sum / s.count,
      sum: s.sum,
      isDiagonal: isDiagonal(matrix),
    };
    total.max = Math.max(total.max, s.max);
    total.min = Math.min(total.min, s.min);
    total.sum += s.sum;
    total.count += s.count;
  }

  return {
    max: total.max,
    min: total.min,
    average: total.sum / total.count,
    sum: total.sum,
    isAnyDiagonal: Object.values(perMatrix).some((m) => m.isDiagonal),
    perMatrix,
  };
}

module.exports = { computeStatistics };
