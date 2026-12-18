// Package mathx contains small arithmetic functions for unit-testing exercises.
package mathx

import "errors"

var ErrDivideByZero = errors.New("divide by zero")

// Sum adds two machine-sized integers using Go's standard int arithmetic.
func Sum(a, b int) int { return a + b }

// Divide performs integer division, truncating toward zero.
// A zero divisor returns 0 and ErrDivideByZero.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}

// MustDivide is the panic-based variant of Divide.
// Use Divide when invalid input should be handled as an ordinary error.
func MustDivide(a, b int) int {
	result, err := Divide(a, b)
	if err != nil {
		panic(err)
	}
	return result
}
