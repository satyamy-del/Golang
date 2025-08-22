package function

import (
	"fmt"
)

func sum(num []int) int {
	total := 0

	for _, val := range num {
		total += val
	}

	return total
}
func Function() {
	num := []int{1, 2, 3, 4, 5}
	Total := sum(num)
	fmt.Println("The total sum of num is:", Total)
}
