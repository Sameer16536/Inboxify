package main

import "fmt"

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

	go emailWorker(1, recipientChannel)
}
