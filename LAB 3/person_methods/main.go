package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func run(input io.Reader, output io.Writer) error {
	reader := bufio.NewReader(input)
	people := make([]Person, 2)

	for i := range people {
		if _, err := fmt.Fprintf(output, "\nEnter details for Person %d:\n", i+1); err != nil {
			return err
		}
		if err := people[i].ReadFrom(reader, output); err != nil {
			return fmt.Errorf("person %d: %w", i+1, err)
		}
	}

	if _, err := fmt.Fprintln(output, "\n--- Person details ---"); err != nil {
		return err
	}
	for i, person := range people {
		if _, err := fmt.Fprintf(output, "Person %d: ", i+1); err != nil {
			return err
		}
		if err := person.PrintDetails(output); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Person input failed: %v\n", err)
		os.Exit(1)
	}
}
