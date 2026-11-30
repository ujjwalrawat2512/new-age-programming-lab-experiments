package stringmath

import (
	"fmt"
	"math"
)

// Factorial returns n! and an error for negative inputs or uint64 overflow.
func Factorial(n int) (uint64, error) {
	if n < 0 {
		return 0, fmt.Errorf("factorial is undefined for negative input %d", n)
	}

	result := uint64(1)
	for i := 2; i <= n; i++ {
		if result > ^uint64(0)/uint64(i) {
			return 0, fmt.Errorf("factorial of %d overflows uint64", n)
		}
		result *= uint64(i)
	}
	return result, nil
}

// Power returns base raised to the signed integer exponent.
func Power(base float64, exponent int) float64 {
	return math.Pow(base, float64(exponent))
}
