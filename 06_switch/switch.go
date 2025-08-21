package Switch

import (
	"fmt"
)

func Switch() {
	finger := 4
	fmt.Println("The value of finger is:", finger)
	switch finger {
	case 1:
		fmt.Println("Thumb")
	case 2:
		fmt.Println("Index finger")
	case 3:
		fmt.Println("Middle finger")
	case 4:
		fmt.Println("Ring finger")
	case 5:
		fmt.Println("Little finger")
	default:
		fmt.Println("Invalid finger number")
	}
}
