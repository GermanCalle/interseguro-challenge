const { computeStatistics } = require('../src/statistics');

describe('CA3 computeStatistics over all matrices', () => {
  const matrices = {
    q: [[0.6, -0.8], [0.8, 0.6]],
    r: [[5], [0]],
  };

  test('max, min, average and total sum across every value of every matrix', () => {
    const result = computeStatistics(matrices);
    expect(result.max).toBe(5);
    expect(result.min).toBe(-0.8);
    expect(result.sum).toBeCloseTo(6.2, 12);
    expect(result.average).toBeCloseTo(6.2 / 6, 12);
  });

  test('per-matrix detail', () => {
    const { perMatrix } = computeStatistics(matrices);
    expect(perMatrix.q).toEqual({
      max: 0.8, min: -0.8, sum: expect.closeTo(1.2, 12), average: expect.closeTo(0.3, 12), isDiagonal: false,
    });
    expect(perMatrix.r).toEqual({ max: 5, min: 0, sum: 5, average: 2.5, isDiagonal: true });
  });

  test('all-negative values', () => {
    const result = computeStatistics({ a: [[-3, -1], [-2, -4]] });
    expect(result).toMatchObject({ max: -1, min: -4, sum: -10, average: -2.5 });
  });

  test('single value', () => {
    const result = computeStatistics({ a: [[42]] });
    expect(result).toMatchObject({ max: 42, min: 42, sum: 42, average: 42, isAnyDiagonal: true });
  });

  test('large matrix does not overflow the call stack', () => {
    const big = Array.from({ length: 100 }, (_, i) => Array.from({ length: 100 }, (_, j) => i * 100 + j));
    const result = computeStatistics({ q: big, r: big });
    expect(result).toMatchObject({ max: 9999, min: 0, sum: 2 * 49995000, average: 4999.5 });
  });
});

describe('CA4 isAnyDiagonal', () => {
  test('true when at least one matrix is diagonal', () => {
    expect(computeStatistics({ q: [[0, 1], [1, 0]], r: [[2, 0], [0, 3]] }).isAnyDiagonal).toBe(true);
  });

  test('false when no matrix is diagonal', () => {
    expect(computeStatistics({ q: [[0, 1], [1, 0]], r: [[2, 1], [0, 3]] }).isAnyDiagonal).toBe(false);
  });
});
