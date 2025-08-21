package Interface

import (
	"fmt"
	"math"
)

type Shape1 interface {
	Area1() float64
}

type Rectangle1 struct {
	Width  float64
	Height float64
}

func (r Rectangle1) Area1() float64 {
	return r.Width * r.Height
}

type Circle1 struct {
	Radius float64
}

func (c Circle1) Area1() float64 {
	return math.Pi * c.Radius * c.Radius
}
func PrintArea(s Shape1) {
	fmt.Println("Area of shape:", s.Area1())
}

func Interface2() {
	rect := Rectangle1{Width: 10, Height: 5}
	circ := Circle1{Radius: 7}

	PrintArea(rect)
	PrintArea(circ)
}
