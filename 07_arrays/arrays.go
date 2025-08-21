package arrays

import (
	"fmt"
)

func fun1() {
	var a [3]int
	a[0] = 10
	a[1] = 20
	a[2] = 30
	fmt.Println("Array a:", a)
	fmt.Println("Length of array a:", len(a))
	fmt.Println("Capacity of array a:", cap(a))
}

func fun2() {
	b := [...]string{
		"apple", "banana", "cherry",
		"date", "elderberry", "fig",
		"grape", "honeydew", "kiwi",
	}

	fmt.Println("Array b:", b)

	for _, v := range b {
		fmt.Println(v)
	}
}

func Arrays() {
	fmt.Println("Starting the Arrays function...")
	fun1()
	fun2()
	fmt.Println("Arrays function has ended.")
}
