package main

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

func TestReadIntegerRetriesInvalidAndOutOfRangeInput(t *testing.T) {
	var output strings.Builder
	reader := bufio.NewReader(strings.NewReader("abc\n999999999999999999999999\n1000001\n-7\n"))

	value, err := readInteger(reader, &output, "test integer")
	if err != nil {
		t.Fatalf("readInteger returned an error: %v", err)
	}
	if value != -7 {
		t.Fatalf("readInteger returned %d, want -7", value)
	}
	if !strings.Contains(output.String(), "Invalid integer") {
		t.Fatal("expected a message for non-numeric input")
	}
	if !strings.Contains(output.String(), "Out of range") {
		t.Fatal("expected a message for out-of-range input")
	}
}

func TestReadFloatRejectsNonFiniteAndOutOfRangeInput(t *testing.T) {
	var output strings.Builder
	reader := bufio.NewReader(strings.NewReader("NaN\n+Inf\n1e309\n1000000.1\n3.75\n"))

	value, err := readFloat(reader, &output, "test float")
	if err != nil {
		t.Fatalf("readFloat returned an error: %v", err)
	}
	if value != 3.75 {
		t.Fatalf("readFloat returned %g, want 3.75", value)
	}
	if strings.Count(output.String(), "Invalid number") != 2 {
		t.Fatal("expected NaN and infinity to be rejected")
	}
	if strings.Count(output.String(), "Out of range") != 2 {
		t.Fatal("expected a message for each out-of-range input")
	}
}

func TestRunCalculatesIntegerAndFloatingPointResults(t *testing.T) {
	var output strings.Builder
	input := strings.NewReader("10\n4\n2.5\n0.5\n")

	if err := run(input, &output); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}
	for _, result := range []string{
		"Addition:       14",
		"Subtraction:    6",
		"Multiplication: 40",
		"Addition:       3",
		"Subtraction:    2",
		"Multiplication: 1.25",
	} {
		if !strings.Contains(output.String(), result) {
			t.Errorf("output does not contain %q", result)
		}
	}
}

func TestRunReportsPrematureEndOfInput(t *testing.T) {
	err := run(strings.NewReader("10\n"), io.Discard)
	if err == nil {
		t.Fatal("run should return an error when input ends early")
	}
}
