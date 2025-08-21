package condition

import (
	"fmt"
)

func Condition() {
	ticketprice := 0

	if age := 10; age < 5 {
		ticketprice = 0
	} else if age >= 5 && age <= 22 {
		ticketprice = 10
	} else {
		ticketprice = 20
	}
	fmt.Println("The ticket price is:", ticketprice)
}
