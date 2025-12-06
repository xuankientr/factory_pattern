package notifier

import "fmt"

type Notifier interface {
	Notify(message string)
}

type EmailNotifier struct{}

func (e EmailNotifier) Notify(message string) {
	fmt.Println("Sending Email:", message)
}

type SMSNotifier struct{}

func (s SMSNotifier) Notify(message string) {
	fmt.Println("Sending SMS:", message)
}
