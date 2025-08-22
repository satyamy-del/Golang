package channels

import (
	"fmt"
)

func reader(ch chan int) {
	recievedValue := <-ch
	fmt.Println("Receiver: received value", recievedValue)
}

func Sender(ch chan int) {
	fmt.Println("Sender: sending value 42...")
	ch <- 42
	fmt.Println("Sender: value sent.")
}

func Channels3() {
	myChannel := make(chan int)

	go Sender(myChannel)
	fmt.Println("Starting reader goroutine...")
	go reader(myChannel)
	fmt.Println("Sender: value sent.")
}
