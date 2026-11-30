package main

import (
	"fmt"
	"sort"
)

func printMarks(label string, marks map[string]int) {
	subjects := make([]string, 0, len(marks))
	for subject := range marks {
		subjects = append(subjects, subject)
	}
	sort.Strings(subjects)

	fmt.Printf("%s: map[", label)
	for i, subject := range subjects {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("%s:%d", subject, marks[subject])
	}
	fmt.Println("]")
}

func main() {
	fmt.Println("=== Array and slice ===")
	studentArray := [3]string{"Asha", "Ben", "Cara"}
	fmt.Printf("Fixed-size array: %v\n", studentArray)

	students := studentArray[:]
	fmt.Printf("Initial slice: %v\n", students)

	students = append(students, "Dev")
	fmt.Printf("After adding Dev: %v\n", students)

	removeIndex := 1
	if removeIndex >= 0 && removeIndex < len(students) {
		students = append(students[:removeIndex], students[removeIndex+1:]...)
	}
	fmt.Printf("After removing index %d: %v\n", removeIndex, students)

	updateIndex := 1
	if updateIndex >= 0 && updateIndex < len(students) {
		students[updateIndex] = "Cora"
	}
	fmt.Printf("After updating index %d: %v\n", updateIndex, students)

	fmt.Println("\n=== Map ===")
	marks := map[string]int{
		"Math":    85,
		"Science": 92,
	}
	printMarks("Initial map", marks)

	marks["English"] = 88
	printMarks("After inserting English", marks)

	delete(marks, "Science")
	printMarks("After deleting Science", marks)

	mark, found := marks["Math"]
	if found {
		fmt.Printf("Lookup Math: %d\n", mark)
	} else {
		fmt.Println("Math was not found")
	}
	printMarks("Map after lookup", marks)
}
