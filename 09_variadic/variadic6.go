package variadic

import (
	"fmt"
)

func sumMapValues(maps ...map[string]int) int {
	total := 0
	for _, mp := range maps {
		for _, val := range mp {
			total += val
		}
	}
	return total
}

func Variadic6() {
	mp1 := map[string]int{"a": 1, "b": 2, "c": 3}
	mp2 := map[string]int{"d": 4, "e": 5, "f": 6}
	mp3 := map[string]int{"g": 7, "h": 8, "i": 9}
	fmt.Println("The total sum of all values in maps is:", sumMapValues(mp1, mp2, mp3))
	fmt.Println("The total sum of all values in maps is:", sumMapValues(map[string]int{"j": 10, "k": 11}, map[string]int{"l": 12, "m": 13, "n": 14}))
}
