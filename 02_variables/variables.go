package variables

import (
	"fmt"
	"math"
)

func Variables() {
	a,b := 10, 20
	c := math.Min(float64(a), float64(b))
	fmt.Println("The minimum of", a, "and", b, "is", c)
}