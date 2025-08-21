package structs

import (
	"fmt"
)

type Employee2 struct {
	firstName string
	lastName  string
	age       int
	salary    int
}

func Structs2() {
	emp1 := &Employee2{
		firstName: "Alice",
		lastName:  "Johnson",
		age:       35,
		salary:    70000,
	}

	fmt.Println("Employee 1:", *emp1)
	fmt.Println("Employee 1's first name:", (*emp1).firstName)
}
