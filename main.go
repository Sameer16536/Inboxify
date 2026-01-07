package main

import "fmt"

type Recipient struct {
	Name  string
	Email string
}

func main() {
	fmt.Println("Welcome to Inboxify")
	loadRecipients("./emails.csv")
}
