package main

import "fmt"

type Student struct {
	Name string
	Age  int
}

func updateValue(value *int, newValue int) {
	*value = newValue
}

func main() {
	value := 10
	fmt.Println("Initial value:", value)
	fmt.Printf("Address of value: %p\n", &value)

	valuePointer := &value
	fmt.Println("Value through pointer:", *valuePointer)

	fmt.Println("Before function call:", value)
	updateValue(&value, 25)
	fmt.Println("After function call:", value)

	student := new(Student)
	student.Name = "Asha"
	student.Age = 20
	fmt.Printf("Struct allocated with new(): Name=%s, Age=%d\n", student.Name, student.Age)

	student.Age = 21
	fmt.Printf("After modifying through pointer: Name=%s, Age=%d\n", student.Name, student.Age)
}
