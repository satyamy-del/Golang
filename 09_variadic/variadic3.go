package variadic

import (
	"fmt"
	"strings"
)

func joinStrings(sep string, s ...string) string {
	return strings.Join(s, sep)
}

func Variadic3() {
	result1 := joinStrings(", ", "apple", "banana", "cherry")
	fmt.Println("Joined strings with comma:", result1)
}
