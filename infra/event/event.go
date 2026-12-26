package event

import (
	"context"
	"fmt"
	"reflect"

	"github.com/asaskevich/EventBus"
	"github.com/joee33/codas-contrib-go/domain"
)

func Subscribe[T domain.DomainEvent](bus EventBus.Bus, handler func(T)) (context.CancelFunc, error) {
	t := reflect.TypeFor[T]()
	if t.Kind() == reflect.Interface {
		return nil, fmt.Errorf("event.Subscribe: T must be a concrete type, got interface %s", t.String())
	}

	var topic = t.String()
	if err := bus.SubscribeAsync(topic, handler, false); err != nil {
		return nil, err
	}

	return func() {
		if err := bus.Unsubscribe(topic, handler); err != nil {
			_ = err
		}
	}, nil
}

func Publish[T domain.DomainEvent](bus EventBus.Bus, ev T) error {
	rt := reflect.TypeOf(ev)
	if rt == nil {
		return fmt.Errorf("event.Publish: event is a nil interface value")
	}

	bus.Publish(rt.String(), ev)
	return nil
}
