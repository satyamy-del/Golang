package channels

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d: started\n", id)
	time.Sleep(time.Second * 2)
	fmt.Printf("Worker %d: finished\n", id)
}

func Channels2() {
	var wg sync.WaitGroup

	numWorkers := 3

	wg.Add(numWorkers)

	for i := 1; i <= numWorkers; i++ {
		go worker(i, &wg)
	}

	fmt.Println("All workers started, waiting for them to finish...")
	wg.Wait()
	fmt.Println("All workers finished.")
}
