package factory

import "notifier-factory/notifier"

type EmailFactory struct{}

func (f EmailFactory) CreateNotifier() notifier.Notifier {
	return notifier.EmailNotifier{}
}
