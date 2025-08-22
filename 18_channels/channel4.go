package channels

import (
	"fmt"
	"sync"
	"time"
)

type Job struct {
	PostId int
}

func Worker(id int, Jobs <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range Jobs {
		fmt.Printf("Worker %d: processing post %d\n", id, job.PostId)
		time.Sleep(time.Second * 1) // Simulate some work
		fmt.Printf("Worker %d: finished processing post %d\n", id, job.PostId)
	}
}

func Channels4() {
	fmt.Println("starting post processing....")

	jobs := make(chan Job, 100)

	var wg sync.WaitGroup
	numWorkers := 3
	wg.Add(numWorkers)

	for i := 1; i <= numWorkers; i++ {
		go Worker(i, jobs, &wg)
	}

	close(jobs)

	wg.Wait()

	fmt.Println("All posts processed!")
}
