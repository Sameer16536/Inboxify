package main

import (
	"fmt"
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {
	fmt.Println("Welcome to Inboxify")

	// Unbuffered channel for recipients
	recipientChannel := make(chan Recipient)

	//goroutine
	go func() {
		loadRecipients("./emails.csv", recipientChannel)
	}()

	//weightgroup to wait for all workers to finish
	var wg sync.WaitGroup

	workerCount := 5
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()

}
