package main

import (
	"fmt"
	"time"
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

	workerCount := 5
	for i := 1; i <= workerCount; i++ {
		go emailWorker(i, recipientChannel)
	}
	time.Sleep(3 * time.Second)
}
