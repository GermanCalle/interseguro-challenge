// Package qr computes the full QR factorization of a rectangular matrix
// using Givens rotations.
package qr

import (
	"errors"
	"fmt"
	"math"
)

// MaxDimension caps rows and columns so one request cannot exhaust the
// service: Givens is O(m²·n).
const MaxDimension = 100

const cleanupThreshold = 1e-12

var (
	ErrEmptyMatrix    = errors.New("matrix must have at least one row and one column")
	ErrNotRectangular = errors.New("all rows must have the same number of columns")
	ErrNonFiniteValue = errors.New("matrix values must be finite numbers")
	ErrTooLarge       = fmt.Errorf("matrix cannot exceed %dx%d", MaxDimension, MaxDimension)
)

// Factorize returns Q (m×m, orthogonal) and R (m×n, upper triangular) such
// that Q·R = A. The diagonal of R is non-negative, which makes the result
// unique for full-rank input, and values with |x| < 1e-12 are returned as 0.
// The input is not modified.
func Factorize(a [][]float64) (q, r [][]float64, err error) {
	if err := Validate(a); err != nil {
		return nil, nil, err
	}
	m, n := len(a), len(a[0])

	r = clone(a)
	qt := identity(m)

	for j := 0; j < n && j < m-1; j++ {
		for i := m - 1; i > j; i-- {
			if r[i][j] == 0 {
				continue
			}
			c, s := givens(r[j][j], r[i][j])
			rotateRows(r, j, i, c, s)
			rotateRows(qt, j, i, c, s)
			r[i][j] = 0
		}
	}

	for k := 0; k < m && k < n; k++ {
		if r[k][k] < 0 {
			negateRow(r, k)
			negateRow(qt, k)
		}
	}

	q = transpose(qt)
	cleanup(q)
	cleanup(r)
	return q, r, nil
}

// Validate reports why a matrix cannot be factorized, or nil if it can.
func Validate(a [][]float64) error {
	if len(a) == 0 || len(a[0]) == 0 {
		return ErrEmptyMatrix
	}
	if len(a) > MaxDimension || len(a[0]) > MaxDimension {
		return ErrTooLarge
	}
	for _, row := range a {
		if len(row) != len(a[0]) {
			return ErrNotRectangular
		}
		for _, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return ErrNonFiniteValue
			}
		}
	}
	return nil
}

// givens returns the rotation that maps (a, b) to (hypot(a, b), 0).
func givens(a, b float64) (c, s float64) {
	h := math.Hypot(a, b)
	return a / h, b / h
}

func rotateRows(mat [][]float64, top, bottom int, c, s float64) {
	for k := range mat[top] {
		x, y := mat[top][k], mat[bottom][k]
		mat[top][k] = c*x + s*y
		mat[bottom][k] = -s*x + c*y
	}
}

func negateRow(mat [][]float64, row int) {
	for k := range mat[row] {
		mat[row][k] = -mat[row][k]
	}
}

func cleanup(mat [][]float64) {
	for i := range mat {
		for j := range mat[i] {
			if math.Abs(mat[i][j]) < cleanupThreshold {
				mat[i][j] = 0
			}
		}
	}
}

func clone(a [][]float64) [][]float64 {
	out := make([][]float64, len(a))
	for i := range a {
		out[i] = append([]float64(nil), a[i]...)
	}
	return out
}

func identity(n int) [][]float64 {
	out := make([][]float64, n)
	for i := range out {
		out[i] = make([]float64, n)
		out[i][i] = 1
	}
	return out
}

func transpose(a [][]float64) [][]float64 {
	out := make([][]float64, len(a[0]))
	for j := range out {
		out[j] = make([]float64, len(a))
		for i := range a {
			out[j][i] = a[i][j]
		}
	}
	return out
}
