package Map

import (
	"fmt"
)

func fun1() {
	mp1 := make(map[string]string)
	fmt.Println("Map mp1:", mp1)
}

func fun2() {
	currencyCode := map[string]string{
		"USD": "US Dollar",
		"GBP": "Pound Sterling",
		"EUR": "Euro",
	}
	currencyCode["INR"] = "Indian Rupee"
	fmt.Println("currencyCode map contents:", currencyCode)
}
func Map() {
	fun1()
	fun2()
}
