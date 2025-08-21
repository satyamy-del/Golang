package closure

import (
	"fmt"
)

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func Closure() {
	increment1 := counter()
	fmt.Println("Increment 1:", increment1())
	fmt.Println("Increment 1:", increment1())

	increment2 := counter()
	fmt.Println("Increment 2:", increment2())
	fmt.Println("Increment 2:", increment2())
}
