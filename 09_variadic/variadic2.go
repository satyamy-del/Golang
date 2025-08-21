package variadic

import (
	"fmt"
)

func sumAll(nums ...int) int {
	total := 0
	for _, val := range nums {
		total += val
	}

	return total
}

func Variadic2() {
	fmt.Println("The total sum of all numbers is:", sumAll(1, 2, 3, 4, 5))
	fmt.Println("The total sum of all numbers is:", sumAll(10, 20, 30))
}
