package mathx_test

import (
	"testing"

	"example.com/pz15-tests/internal/mathx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This table deliberately uses only the standard testing package.
func TestSum_Table(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	tests := []struct {
		name       string
		a, b, want int
	}{
		{"positive", 2, 3, 5},
		{"mixed_signs", 10, -5, 5},
		{"both_negative", -2, -3, -5},
		{"zero", 0, 0, 0},
		{"zero_left", 0, 9, 9},
		{"cancel", 42, -42, 0},
		{"max_int_plus_zero", maxInt, 0, maxInt},
		{"min_int_plus_zero", minInt, 0, minInt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mathx.Sum(tt.a, tt.b); got != tt.want {
				t.Errorf("Sum(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestDivide_OkAndError(t *testing.T) {
	tests := []struct {
		name       string
		a, b, want int
		wantErr    error
	}{
		{"exact", 10, 2, 5, nil},
		{"truncate_positive", 7, 3, 2, nil},
		{"negative_numerator", -7, 3, -2, nil},
		{"negative_divisor", 7, -3, -2, nil},
		{"both_negative", -7, -3, 2, nil},
		{"zero_numerator", 0, 5, 0, nil},
		{"smaller_numerator", 2, 5, 0, nil},
		{"divide_by_zero", 10, 0, 0, mathx.ErrDivideByZero},
		{"zero_by_zero", 0, 0, 0, mathx.ErrDivideByZero},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mathx.Divide(tt.a, tt.b)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Zero(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMustDivide(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		assert.Equal(t, 5, mathx.MustDivide(10, 2))
	})
	t.Run("zero_divisor_panics", func(t *testing.T) {
		require.Panics(t, func() { mathx.MustDivide(10, 0) })
	})
}

var benchmarkSumResult int

// B.Loop keeps the benchmark body from being eliminated as dead code.
// Inputs change during the run, and the final result is observable.
func BenchmarkSum(b *testing.B) {
	a, right := 123, 456
	var result int
	for b.Loop() {
		result = mathx.Sum(a, right)
		a = result & 1023
	}
	benchmarkSumResult = result
}
