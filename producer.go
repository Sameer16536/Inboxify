package main

import (
	"encoding/csv"
	"os"
)

func loadRecipients(filepath string, ch chan Recipient) error {
	defer close(ch)
	f, err := os.Open(filepath)

	if err != nil {
		return err
	}

	//Using defer keyword here so that f.close() will run after loadRecipient function completes or even afer it throws error
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()

	if err != nil {
		return err
	}

	//Skipping header
	for _, record := range records[1:] {
		//Sending data over channel
		ch <- Recipient{
			Name:  record[0],
			Email: record[1],
		}
		//send -> consumer -> channels
	}
	return nil
}
