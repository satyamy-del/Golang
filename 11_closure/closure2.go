package closure

import (
	"fmt"
)

func createAdder(a int) func(int) int {
	return func(b int) int {
		return a + b
	}
}

func Closure2() {
	addTen := createAdder(10)

	fmt.Println("closure func is 10 and adder is 5 : ", addTen(5))
	fmt.Println("closure func is 20 and adder is 15 : ", createAdder(20)(15))
}
