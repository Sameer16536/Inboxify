package main

import (
	"fmt"
	"log"
	"net/smtp"
	"sync"
	"time"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	for recipient := range ch {
		smtpHost := "localhost"
		smtpPort := "1025"
		emailBody := "This is a test email."
		formattedMsg := fmt.Sprintf("To: %s\r\nSubject: Test Email\r\n\r\n%s\r\n", recipient.Email, emailBody)
		msg := []byte(formattedMsg)

		err := smtp.SendMail(smtpHost+":"+smtpPort, nil, "test@gmail.com", []string{recipient.Email}, msg)
		if err != nil {
			log.Fatal(err)
			fmt.Printf("Worker %d: Failed to send email to %s: %v\n", id, recipient.Email, err)
		}

		//For delay
		time.Sleep(50 * time.Millisecond)

		fmt.Printf("Worker %d: Email sent to %s\n", id, recipient.Email)
	}
}
