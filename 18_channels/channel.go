package channels

import (
	"fmt"
)

func sender(ch chan int) {
	fmt.Println("Sender : sendiong value 42...")
	ch <- 42
}

func Channels() {
	myChannel := make(chan int)

	go sender(myChannel)

	recievedValue := <-myChannel
	fmt.Println("Receiver : received value", recievedValue)
}
