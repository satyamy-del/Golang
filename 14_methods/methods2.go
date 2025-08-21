package methods

import (
	"fmt"
	"math"
)

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func Methods2() {
	c := Circle{Radius: 5.0}
	fmt.Println("Area of the circle with radius 5 ", c)
}
