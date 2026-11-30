package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Printf("Go installation verified: %s (%s/%s)\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Println("First program: Hello, Go!")

	intA, intB := 24, 6
	floatA, floatB := 7.5, 2.5

	fmt.Printf("\nInteger values: %d and %d\n", intA, intB)
	fmt.Printf("  Addition:       %d\n", intA+intB)
	fmt.Printf("  Subtraction:    %d\n", intA-intB)
	fmt.Printf("  Multiplication: %d\n", intA*intB)

	fmt.Printf("\nFloating-point values: %.2f and %.2f\n", floatA, floatB)
	fmt.Printf("  Addition:       %.2f\n", floatA+floatB)
	fmt.Printf("  Subtraction:    %.2f\n", floatA-floatB)
	fmt.Printf("  Multiplication: %.2f\n", floatA*floatB)
}
