package main

import (
	"bytes"
	"html/template"
)

func executeTemplate(r Recipient) (string, error) {
	t, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}

	var tplBuffer bytes.Buffer
	err = t.Execute(&tplBuffer, r)
	if err != nil {
		return "", err
	}
	return tplBuffer.String(), nil
}
