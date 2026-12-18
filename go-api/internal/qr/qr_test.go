package qr

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"
)

const tolerance = 1e-9

func TestCA1_FactorizationProperties(t *testing.T) {
	cases := map[string][][]float64{
		"square 3x3":           {{12, -51, 4}, {6, 167, -68}, {-4, 24, -41}},
		"tall 3x2":             {{1, 2}, {3, 4}, {5, 6}},
		"wide 2x3":             {{1, 2, 3}, {4, 5, 6}},
		"single value":         {{-7}},
		"single row":           {{3, 4, 5}},
		"single column":        {{3}, {4}},
		"rank deficient":       {{1, 2}, {2, 4}},
		"zero matrix":          {{0, 0}, {0, 0}},
		"already triangular":   {{2, 1}, {0, 3}},
		"negative and decimal": {{-1.5, 2.25}, {0.5, -3.75}, {4, 0}},
	}
	for name, a := range cases {
		t.Run(name, func(t *testing.T) {
			q, r, err := Factorize(a)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertValidQR(t, a, q, r)
		})
	}
}

func TestCA1_KnownResult(t *testing.T) {
	q, r, err := Factorize([][]float64{{3}, {4}})
	if err != nil {
		t.Fatal(err)
	}
	assertClose(t, "Q", q, [][]float64{{0.6, -0.8}, {0.8, 0.6}})
	assertClose(t, "R", r, [][]float64{{5}, {0}})
}

func TestCA1_DoesNotModifyInput(t *testing.T) {
	a := [][]float64{{1, 2}, {3, 4}}
	if _, _, err := Factorize(a); err != nil {
		t.Fatal(err)
	}
	assertClose(t, "input", a, [][]float64{{1, 2}, {3, 4}})
}

func TestCA1_DiagonalOfRIsNonNegative(t *testing.T) {
	_, r, err := Factorize([][]float64{{-2, 1}, {0, -3}})
	if err != nil {
		t.Fatal(err)
	}
	for k := range r {
		if r[k][k] < 0 {
			t.Fatalf("R[%d][%d] = %v, want >= 0", k, k, r[k][k])
		}
	}
}

func TestCA1_NoiseIsCleanedToZero(t *testing.T) {
	_, r, err := Factorize([][]float64{{1, 2}, {3, 4}, {5, 6}})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(r); i++ {
		for j := 0; j < i && j < len(r[i]); j++ {
			if r[i][j] != 0 {
				t.Fatalf("R[%d][%d] = %v, want exact 0 below the diagonal", i, j, r[i][j])
			}
		}
	}
}

func TestCA5_RandomMatricesUpToMaxSize(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 2024))
	sizes := [][2]int{{5, 5}, {20, 7}, {7, 20}, {MaxDimension, MaxDimension}}
	for _, size := range sizes {
		a := make([][]float64, size[0])
		for i := range a {
			a[i] = make([]float64, size[1])
			for j := range a[i] {
				a[i][j] = rng.Float64()*200 - 100
			}
		}
		q, r, err := Factorize(a)
		if err != nil {
			t.Fatalf("%dx%d: %v", size[0], size[1], err)
		}
		assertValidQR(t, a, q, r)
	}
}

func TestCA7_InvalidInput(t *testing.T) {
	tooManyRows := make([][]float64, MaxDimension+1)
	for i := range tooManyRows {
		tooManyRows[i] = []float64{1}
	}
	cases := map[string]struct {
		matrix [][]float64
		want   error
	}{
		"nil matrix":       {nil, ErrEmptyMatrix},
		"no rows":          {[][]float64{}, ErrEmptyMatrix},
		"empty row":        {[][]float64{{}}, ErrEmptyMatrix},
		"ragged rows":      {[][]float64{{1, 2}, {3}}, ErrNotRectangular},
		"NaN value":        {[][]float64{{1, math.NaN()}}, ErrNonFiniteValue},
		"infinite value":   {[][]float64{{math.Inf(1)}}, ErrNonFiniteValue},
		"too many rows":    {tooManyRows, ErrTooLarge},
		"too many columns": {[][]float64{make([]float64, MaxDimension+1)}, ErrTooLarge},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := Factorize(tc.matrix)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got error %v, want %v", err, tc.want)
			}
		})
	}
}

func assertValidQR(t *testing.T, a, q, r [][]float64) {
	t.Helper()
	m, n := len(a), len(a[0])
	if len(q) != m || len(q[0]) != m {
		t.Fatalf("Q is %dx%d, want %dx%d", len(q), len(q[0]), m, m)
	}
	if len(r) != m || len(r[0]) != n {
		t.Fatalf("R is %dx%d, want %dx%d", len(r), len(r[0]), m, n)
	}
	assertClose(t, "Q·R", multiply(q, r), a)
	assertClose(t, "Qᵀ·Q", multiply(transpose(q), q), identity(m))
	for i := range r {
		for j := 0; j < i && j < n; j++ {
			if math.Abs(r[i][j]) > tolerance {
				t.Fatalf("R[%d][%d] = %v, want 0 (upper triangular)", i, j, r[i][j])
			}
		}
	}
}

func assertClose(t *testing.T, label string, got, want [][]float64) {
	t.Helper()
	for i := range want {
		for j := range want[i] {
			scale := math.Max(1, math.Abs(want[i][j]))
			if math.Abs(got[i][j]-want[i][j]) > tolerance*scale*100 {
				t.Fatalf("%s[%d][%d] = %v, want %v", label, i, j, got[i][j], want[i][j])
			}
		}
	}
}

func multiply(a, b [][]float64) [][]float64 {
	out := make([][]float64, len(a))
	for i := range a {
		out[i] = make([]float64, len(b[0]))
		for j := range b[0] {
			for k := range b {
				out[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return out
}
