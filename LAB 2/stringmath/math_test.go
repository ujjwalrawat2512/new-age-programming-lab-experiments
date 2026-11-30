package stringmath

import "testing"

func TestFactorial(t *testing.T) {
	for _, test := range []struct {
		input int
		want  uint64
	}{
		{input: 0, want: 1},
		{input: 5, want: 120},
	} {
		got, err := Factorial(test.input)
		if err != nil {
			t.Fatalf("Factorial(%d) returned an error: %v", test.input, err)
		}
		if got != test.want {
			t.Errorf("Factorial(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestFactorialRejectsNegativeAndOverflow(t *testing.T) {
	for _, input := range []int{-1, 21} {
		if _, err := Factorial(input); err == nil {
			t.Errorf("Factorial(%d) should return an error", input)
		}
	}
}

func TestPowerSupportsNegativeExponent(t *testing.T) {
	got := Power(2, -2)
	if got != 0.25 {
		t.Fatalf("Power(2, -2) = %g, want 0.25", got)
	}
}
