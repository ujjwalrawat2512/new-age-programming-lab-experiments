package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestRunReadsAndPrintsTwoPeople(t *testing.T) {
	input := strings.NewReader("Alice\n30\nEngineer\n85000.5\nBob\n25\nDesigner\n62000\n")
	var output strings.Builder

	if err := run(input, &output); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}
	for _, want := range []string{
		"Person 1: Name=Alice, Age=30, Job=Engineer, Salary=$85000.50",
		"Person 2: Name=Bob, Age=25, Job=Designer, Salary=$62000.00",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestReadFromRejectsInvalidAgeWithoutChangingPerson(t *testing.T) {
	person := Person{Name: "Existing", Age: 40, Job: "Tester", Salary: 50000}
	input := bufio.NewReader(strings.NewReader("Alice\nnot-an-age\n"))
	var output strings.Builder

	if err := person.ReadFrom(input, &output); err == nil {
		t.Fatal("ReadFrom should reject a non-numeric age")
	}
	if person.Name != "Existing" || person.Age != 40 || person.Job != "Tester" || person.Salary != 50000 {
		t.Fatalf("ReadFrom changed the person after invalid input: %+v", person)
	}
}
