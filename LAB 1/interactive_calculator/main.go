package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	minIntegerInput int64 = -1_000_000
	maxIntegerInput int64 = 1_000_000
	minFloatInput         = -1_000_000.0
	maxFloatInput         = 1_000_000.0
)

func readInteger(reader *bufio.Reader, output io.Writer, label string) (int64, error) {
	for {
		fmt.Fprintf(output, "Enter %s (%d to %d): ", label, minIntegerInput, maxIntegerInput)
		input, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("read %s: %w", label, err)
		}

		input = strings.TrimSpace(input)
		if input == "" && errors.Is(err, io.EOF) {
			return 0, io.EOF
		}

		value, parseErr := strconv.ParseInt(input, 10, 64)
		if parseErr != nil {
			if isParseRangeError(parseErr) {
				fmt.Fprintf(output, "Out of range. Enter a value from %d to %d.\n", minIntegerInput, maxIntegerInput)
				continue
			}
			fmt.Fprintln(output, "Invalid integer. Enter a whole number.")
			continue
		}
		if value < minIntegerInput || value > maxIntegerInput {
			fmt.Fprintf(output, "Out of range. Enter a value from %d to %d.\n", minIntegerInput, maxIntegerInput)
			continue
		}

		return value, nil
	}
}

func readFloat(reader *bufio.Reader, output io.Writer, label string) (float64, error) {
	for {
		fmt.Fprintf(output, "Enter %s (%.0f to %.0f): ", label, minFloatInput, maxFloatInput)
		input, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("read %s: %w", label, err)
		}

		input = strings.TrimSpace(input)
		if input == "" && errors.Is(err, io.EOF) {
			return 0, io.EOF
		}

		value, parseErr := strconv.ParseFloat(input, 64)
		if parseErr != nil {
			if isParseRangeError(parseErr) {
				fmt.Fprintf(output, "Out of range. Enter a value from %.0f to %.0f.\n", minFloatInput, maxFloatInput)
				continue
			}
			fmt.Fprintln(output, "Invalid number. Enter a finite floating-point value.")
			continue
		}
		if math.IsNaN(value) || math.IsInf(value, 0) {
			fmt.Fprintln(output, "Invalid number. Enter a finite floating-point value.")
			continue
		}
		if value < minFloatInput || value > maxFloatInput {
			fmt.Fprintf(output, "Out of range. Enter a value from %.0f to %.0f.\n", minFloatInput, maxFloatInput)
			continue
		}

		return value, nil
	}
}

func isParseRangeError(err error) bool {
	var numberError *strconv.NumError
	return errors.As(err, &numberError) && errors.Is(numberError.Err, strconv.ErrRange)
}

func run(input io.Reader, output io.Writer) error {
	reader := bufio.NewReader(input)

	firstInteger, err := readInteger(reader, output, "the first integer")
	if err != nil {
		return fmt.Errorf("read the first integer: %w", err)
	}
	secondInteger, err := readInteger(reader, output, "the second integer")
	if err != nil {
		return fmt.Errorf("read the second integer: %w", err)
	}
	firstFloat, err := readFloat(reader, output, "the first floating-point number")
	if err != nil {
		return fmt.Errorf("read the first floating-point number: %w", err)
	}
	secondFloat, err := readFloat(reader, output, "the second floating-point number")
	if err != nil {
		return fmt.Errorf("read the second floating-point number: %w", err)
	}

	fmt.Fprintf(output, "\nInteger inputs: %d and %d\n", firstInteger, secondInteger)
	fmt.Fprintln(output, "Integer results:")
	fmt.Fprintf(output, "  Addition:       %d\n", firstInteger+secondInteger)
	fmt.Fprintf(output, "  Subtraction:    %d\n", firstInteger-secondInteger)
	fmt.Fprintf(output, "  Multiplication: %d\n", firstInteger*secondInteger)

	fmt.Fprintf(output, "\nFloating-point inputs: %g and %g\n", firstFloat, secondFloat)
	fmt.Fprintln(output, "Floating-point results:")
	fmt.Fprintf(output, "  Addition:       %g\n", firstFloat+secondFloat)
	fmt.Fprintf(output, "  Subtraction:    %g\n", firstFloat-secondFloat)
	fmt.Fprintf(output, "  Multiplication: %g\n", firstFloat*secondFloat)

	return nil
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		if errors.Is(err, io.EOF) {
			fmt.Fprintln(os.Stdout, "\nInput ended before all four values were entered.")
			return
		}
		fmt.Fprintf(os.Stderr, "Calculator error: %v\n", err)
		os.Exit(1)
	}
}
