const DIAGONAL_TOLERANCE = 1e-10;

/**
 * A matrix, square or rectangular, is diagonal when every value outside
 * i === j is zero within DIAGONAL_TOLERANCE (floating-point noise from QR).
 */
function isDiagonal(matrix) {
  return matrix.every((row, i) =>
    row.every((value, j) => i === j || Math.abs(value) < DIAGONAL_TOLERANCE));
}

module.exports = { isDiagonal, DIAGONAL_TOLERANCE };
