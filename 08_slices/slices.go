package slices

import (
	"fmt"
)

func fun1() {
	fruitarray := [...]string{"apple", "orange", "grape", "mango", "water melon", "pine apple", "chikoo"}
	fruitslice := fruitarray[1:3]
	fmt.Println("length of slice is : ", len(fruitslice), " and capacity is : ", cap(fruitslice))
}

func Slices() {
	a := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	a = append(a, []int{10, 11, 12})

	fmt.Println("Slice a:", a)

	fun1()
}
