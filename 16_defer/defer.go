package Defer

import (
	"fmt"
	"sync"
)

var (
	balance int = 1000
	mutex   sync.Mutex
)

func withdraw(amount int) {
	mutex.Lock()

	defer mutex.Unlock()

	if amount > balance {
		fmt.Println("Insufficient balance")
		return
	}
	balance -= amount
	fmt.Printf("Withdrawn: %d, Remaining balance: %d\n", amount, balance)
}

func Defer() {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		withdraw(500)
	}()

	go func() {
		defer wg.Done()
		withdraw(700)
	}()

	wg.Wait()
}
