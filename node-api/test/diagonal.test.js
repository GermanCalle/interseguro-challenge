const { isDiagonal } = require('../src/diagonal');

describe('CA4 isDiagonal', () => {
  test.each([
    ['identity', [[1, 0], [0, 1]]],
    ['diagonal with negatives and zeros', [[-2, 0, 0], [0, 0, 0], [0, 0, 3.5]]],
    ['single value', [[7]]],
    ['zero matrix', [[0, 0], [0, 0]]],
    ['tall rectangular diagonal', [[5], [0], [0]]],
    ['wide rectangular diagonal', [[1, 0, 0], [0, 2, 0]]],
    ['off-diagonal noise below 1e-10', [[1, 1e-11], [-5e-11, 1]]],
  ])('%s is diagonal', (_, matrix) => {
    expect(isDiagonal(matrix)).toBe(true);
  });

  test.each([
    ['upper triangular', [[1, 2], [0, 3]]],
    ['lower triangular', [[1, 0], [2, 3]]],
    ['tall with value below the diagonal', [[5], [0], [1]]],
    ['wide with value off the diagonal', [[1, 0, 4], [0, 2, 0]]],
    ['off-diagonal value at 1e-9', [[1, 1e-9], [0, 1]]],
  ])('%s is not diagonal', (_, matrix) => {
    expect(isDiagonal(matrix)).toBe(false);
  });
});
