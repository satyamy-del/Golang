package goroutines

import (
	"fmt"
	"time"
)

func doSomeMagic() {
	for i := 0; i < 10; i++ {
		fmt.Println(i)
		time.Sleep(1 * time.Second)
	}
}

func doSomeMagic2() {
	fmt.Println("Doing some magic 2...")

	go func() {
		fmt.Println("Doing some magic in goroutine...")
	}()

	time.Sleep(2 * time.Second)
}

func Goroutines() {
	/*go doSomeMagic()
	doSomeMagic()*/
	doSomeMagic2()
}
