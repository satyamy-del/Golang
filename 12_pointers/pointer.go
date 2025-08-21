package pointers

import (
	"fmt"
)

func Pointer() {
	var a int = 10
	var b *int = &a
	fmt.Println("Value of a:", a)
	fmt.Println("Address of a:", &a)
	fmt.Println("Value of b (address of a):", b)
	fmt.Println("Value at address b (value of a):", *b)
	*b = 20
	fmt.Println("New value of a after changing through b:", a)
}
