package event

import (
	"context"

	"github.com/asaskevich/EventBus"
	"github.com/joee33/codas-contrib-go/domain"
)

var defaultBus = EventBus.New()

func On[T domain.DomainEvent](handler func(T)) (context.CancelFunc, error) {
	return Subscribe(defaultBus, handler)
}

func Emit[T domain.DomainEvent](ev T) error {
	return Publish(defaultBus, ev)
}
