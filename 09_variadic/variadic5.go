package variadic

import (
	"fmt"
)

func sumSlices(slices ...[]int) int {
	total := 0
	for _, slice := range slices {
		for _, val := range slice {
			total += val
		}
	}
	return total
}

func Variadic5() {
	slice1 := []int{1, 2, 3}
	slice2 := []int{4, 5, 6}
	slice3 := []int{7, 8, 9}

	fmt.Println("The total sum of all numbers in slices is:", sumSlices(slice1, slice2, slice3))
	fmt.Println("The total sum of all numbers in slices is:", sumSlices([]int{10, 11}, []int{12, 13, 14}))
}
