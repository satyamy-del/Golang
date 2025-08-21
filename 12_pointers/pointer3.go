package pointers

import (
	"fmt"
)

func changeValue(val *int) {
	*val = 30
}

func Pointer3() {
	a := 10
	fmt.Println("Value of a before function call:", a)
	changeValue(&a)
	fmt.Println("Value of a after function call:", a)
}
