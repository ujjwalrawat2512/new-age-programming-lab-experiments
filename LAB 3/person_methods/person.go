package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Person stores a person's name, age, job, and salary.
type Person struct {
	Name   string
	Age    int
	Job    string
	Salary float64
}

// ReadFrom reads and validates the person's fields from input.
func (p *Person) ReadFrom(input *bufio.Reader, output io.Writer) error {
	name, err := readLine(input, output, "Name")
	if err != nil {
		return fmt.Errorf("read name: %w", err)
	}
	if name == "" {
		return errors.New("name cannot be empty")
	}

	ageText, err := readLine(input, output, "Age")
	if err != nil {
		return fmt.Errorf("read age: %w", err)
	}
	age, err := strconv.Atoi(ageText)
	if err != nil {
		return fmt.Errorf("age must be an integer: %w", err)
	}
	if age < 0 {
		return errors.New("age cannot be negative")
	}

	job, err := readLine(input, output, "Job")
	if err != nil {
		return fmt.Errorf("read job: %w", err)
	}
	if job == "" {
		return errors.New("job cannot be empty")
	}

	salaryText, err := readLine(input, output, "Salary")
	if err != nil {
		return fmt.Errorf("read salary: %w", err)
	}
	salary, err := strconv.ParseFloat(salaryText, 64)
	if err != nil {
		return fmt.Errorf("salary must be a number: %w", err)
	}
	if math.IsNaN(salary) || math.IsInf(salary, 0) || salary < 0 {
		return errors.New("salary must be a finite, non-negative number")
	}

	*p = Person{
		Name:   name,
		Age:    age,
		Job:    job,
		Salary: salary,
	}
	return nil
}

// PrintDetails writes the person's fields in a formatted line.
func (p Person) PrintDetails(output io.Writer) error {
	_, err := fmt.Fprintf(output, "Name=%s, Age=%d, Job=%s, Salary=$%.2f\n", p.Name, p.Age, p.Job, p.Salary)
	return err
}

func readLine(input *bufio.Reader, output io.Writer, label string) (string, error) {
	if _, err := fmt.Fprintf(output, "%s: ", label); err != nil {
		return "", err
	}

	line, err := input.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if errors.Is(err, io.EOF) && line == "" {
		return "", io.EOF
	}
	return strings.TrimSpace(line), nil
}
