package goroutines

import (
	"fmt"
	"sync"
	"time"
)

func sendEmail(email string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Println("Sending email to:", email)

	time.Sleep(1 * time.Second)

	fmt.Println("Email sent to:", email)
}

func Goroutines2() {
	fmt.Println("starting email blast....")

	var wg sync.WaitGroup

	emails := []string{
		"user1@example.com",
		"user2@example.com",
		"user3@example.com",
		"user4@example.com",
		"user5@example.com",
		"user6@example.com",
		"user7@example.com",
		"user8@example.com",
		"user9@example.com",
		"user10@example.com",
	}

	wg.Add(len(emails))

	for _, email := range emails {
		go sendEmail(email, &wg)
	}

	wg.Wait()

	fmt.Println("All emails sent!")
}
