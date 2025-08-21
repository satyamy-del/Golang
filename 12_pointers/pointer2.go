package pointers

import (
	"fmt"
)

func Pointer2() {
	a := 25
	var b *int

	if b == nil {
		fmt.Println("b is ", b)
		b = &a
		fmt.Println("b is now pointing to a, value of b:", *b)
	}
}
