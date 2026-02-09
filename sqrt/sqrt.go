package sqrt

import (
	"errors"
)

var (
	ErrNegSqrt    = errors.New("cannot compute square root of a negative number")
	ErrNoSolution = errors.New("no solution exists for the given input")
)

func Abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func Sqrt(x float64) (float64, error) {
	if x < 0.0 {
		return 0, ErrNegSqrt
	}
	if x == 0.0 {
		return 0, nil
	}
	z := x / 2.0
	for i := 0; i < 10; i++ {
		z -= (z*z - x) / (2 * z)
	}
	if Abs(z*z-x) > 0.001 {
		return 0, ErrNoSolution
	}
	return z, nil
}
