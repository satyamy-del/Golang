package structs

import (
	"fmt"
)

type Book struct {
	Title  string
	Author string
	Pages  int
}

func updatePages(b *Book, newPages int) {
	b.Pages = newPages
}

func Structs3() {
	myBook := Book{
		Title:  "Go Programming",
		Author: "John Doe",
		Pages:  300,
	}

	fmt.Println("Before updates:", myBook.Pages)
	updatePages(&myBook, 150)
	fmt.Println("After updates:", myBook.Pages)
}
