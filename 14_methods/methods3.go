package methods

import (
	"fmt"
)

type Circle1 struct {
	Radius float64
}

func (c *Circle1) UpdateRadius(newRadius float64) {
	c.Radius = newRadius * c.Radius
}

func Methods3() {
	c := Circle1{Radius: 5.0}
	fmt.Println("Initial radius of the circle:", c.Radius)
	c.UpdateRadius(2.0)
	fmt.Println("Updated radius of the circle:", c.Radius)
}
