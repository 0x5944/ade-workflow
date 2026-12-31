package mathutil

import (
	"errors"
	"math"
)

// Divide computes a / b and returns an error if either operand is NaN or Inf,
// or if b is zero.
func Divide(a, b float64) (float64, error) {
	if math.IsNaN(a) || math.IsNaN(b) {
		return 0, errors.New("invalid operand: NaN")
	}
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return 0, errors.New("invalid operand: Inf")
	}
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}
