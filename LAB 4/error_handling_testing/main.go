package main

import "fmt"

func reportNumber(label string, value float64, err error) {
	if err != nil {
		fmt.Printf("%s error: %v\n", label, err)
		return
	}
	fmt.Printf("%s: %.2f\n", label, value)
}

func main() {
	quotient, err := Divide(12, 3)
	reportNumber("Divide 12 / 3", quotient, err)
	_, err = Divide(12, 0)
	reportNumber("Division", 0, err)

	root, err := SquareRoot(49)
	reportNumber("Square root of 49", root, err)
	_, err = SquareRoot(-9)
	reportNumber("Square root", 0, err)

	input, err := RequireInput(" Go ")
	if err != nil {
		fmt.Printf("Input error: %v\n", err)
	} else {
		fmt.Printf("Validated input: %q\n", input)
	}
	_, err = RequireInput("   ")
	if err != nil {
		fmt.Printf("Input error: %v\n", err)
	}
}
