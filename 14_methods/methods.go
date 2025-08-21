package methods

import (
	"fmt"
)

type Employee struct {
	firstName string
	lastName  string
	age       int
	salary    int
}

func (e Employee) displaySalary() {
	fmt.Println("Salary of", e.firstName, e.lastName, "is", e.salary)
}

func Methods() {
	emp1 := Employee{
		firstName: "John",
		lastName:  "Doe",
		age:       30,
		salary:    50000,
	}

	emp1.displaySalary()
}
