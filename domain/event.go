package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type DomainEvent interface {
	Ctx() context.Context
	EventID() string
	String() string
	OccurredAt() time.Time
	AggregateRootID() any
}

// BaseDomainEvent 领域事件
type domainEvent struct {
	ctx             context.Context
	id              string
	aggregateRootID any
	occurredAt      time.Time
}

// NewBaseDomainEvent 创建新的基础领域事件
func NewDomainEvent(ctx context.Context, aggregateRootID any) DomainEvent {
	return &domainEvent{
		ctx:             ctx,
		id:              uuid.New().String(),
		aggregateRootID: aggregateRootID,
		occurredAt:      time.Now(),
	}
}

// String() is a placeholder method that should be overridden by derived domain events to provide a meaningful string representation of the event.
func (e *domainEvent) String() string {
	return "Derived DomainEvent not implemented"
}

func (e *domainEvent) Ctx() context.Context {
	return e.ctx
}

// EventID 返回事件ID
func (e *domainEvent) EventID() string {
	return e.id
}

// OccurredAt 返回事件发生时间
func (e *domainEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// AggregateID 返回聚合根ID
func (e *domainEvent) AggregateRootID() any {
	return e.aggregateRootID
}
