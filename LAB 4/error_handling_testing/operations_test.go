package main

import (
	"strings"
	"testing"
)

func TestDivideValidAndZeroDenominator(t *testing.T) {
	got, err := Divide(12, 3)
	if err != nil {
		t.Fatalf("Divide returned an error for valid inputs: %v", err)
	}
	if got != 4 {
		t.Fatalf("Divide(12, 3) = %g, want 4", got)
	}

	if _, err := Divide(12, 0); err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Fatalf("Divide(12, 0) error = %v, want a division-by-zero error", err)
	}
}

func TestSquareRootValidAndNegativeInput(t *testing.T) {
	got, err := SquareRoot(49)
	if err != nil {
		t.Fatalf("SquareRoot returned an error for valid input: %v", err)
	}
	if got != 7 {
		t.Fatalf("SquareRoot(49) = %g, want 7", got)
	}

	if _, err := SquareRoot(-9); err == nil || !strings.Contains(err.Error(), "negative value") {
		t.Fatalf("SquareRoot(-9) error = %v, want a negative-input error", err)
	}
}

func TestRequireInputValidAndEmpty(t *testing.T) {
	got, err := RequireInput(" Go ")
	if err != nil {
		t.Fatalf("RequireInput returned an error for valid input: %v", err)
	}
	if got != "Go" {
		t.Fatalf("RequireInput() = %q, want %q", got, "Go")
	}

	if _, err := RequireInput("   "); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("RequireInput with whitespace error = %v, want an empty-input error", err)
	}
}
