package factory

import "notifier-factory/notifier"

type SMSFactory struct{}

func (f SMSFactory) CreateNotifier() notifier.Notifier {
	return notifier.SMSNotifier{}
}
