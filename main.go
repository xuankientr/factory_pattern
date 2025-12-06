package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"notifier-factory/factory"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Choose notification type (email/sms): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	var f factory.NotifierFactory

	switch input {
	case "email":
		f = factory.EmailFactory{}
	case "sms":
		f = factory.SMSFactory{}
	default:
		fmt.Println("Invalid option")
		return
	}

	notifier := f.CreateNotifier()
	notifier.Notify("Hello from Factory Method Pattern!")
}
