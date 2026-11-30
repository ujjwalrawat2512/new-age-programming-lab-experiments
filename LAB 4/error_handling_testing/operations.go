package main

import (
	"fmt"
	"math"
	"strings"
)

func Divide(numerator, denominator float64) (float64, error) {
	if denominator == 0 {
		return 0, fmt.Errorf("division by zero: denominator must not be 0")
	}
	return numerator / denominator, nil
}

func SquareRoot(value float64) (float64, error) {
	if value < 0 {
		return 0, fmt.Errorf("cannot calculate square root of negative value %g", value)
	}
	return math.Sqrt(value), nil
}

func RequireInput(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", fmt.Errorf("input cannot be empty")
	}
	return trimmed, nil
}
