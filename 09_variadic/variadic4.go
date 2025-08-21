package variadic

import (
	"fmt"
)

func sumFirstElement(arrs ...[3]int) int {
	total := 0
	for _, arr := range arrs {
		total += arr[0]
	}

	return total
}

func Variadic4() {
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{4, 5, 6}
	arr3 := [3]int{7, 8, 9}
	fmt.Println("The sum of the first elements is : ", sumFirstElement(arr1, arr2, arr3))
	fmt.Println("The sum of the first elements is : ", sumFirstElement([3]int{10, 11, 12}, [3]int{13, 14, 15}))
}
