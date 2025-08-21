package structs

import (
	"fmt"
)

type Employee struct {
	firstName string
	lastName  string
	age       int
	salary    int
}

func Structs() {
	emp1 := Employee{
		firstName: "John",
		lastName:  "Doe",
		age:       30,
		salary:    50000,
	}

	emp2 := Employee{
		firstName: "Jane",
		lastName:  "Smith",
		age:       28,
		salary:    60000,
	}

	fmt.Println("Employee 1:", emp1)
	fmt.Println("Employee 2:", emp2)
}
