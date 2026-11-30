package main

import (
	"fmt"
	"os"

	"example.com/lab2/customutilsdemo/stringmath"
)

func main() {
	text := "Go Language"
	fmt.Printf("Original text: %q\n", text)
	fmt.Printf("Reversed text: %q\n", stringmath.Reverse(text))
	fmt.Printf("Vowel count: %d\n", stringmath.CountVowels(text))

	const factorialInput = 5
	factorial, err := stringmath.Factorial(factorialInput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "calculate factorial: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%d! = %d\n", factorialInput, factorial)
	fmt.Printf("2^5 = %.0f\n", stringmath.Power(2, 5))
}
