package factory

import "notifier-factory/notifier"

type NotifierFactory interface {
	CreateNotifier() notifier.Notifier
}
