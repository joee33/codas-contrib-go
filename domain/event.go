package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type DomainEvent interface {
	Ctx() context.Context
	EventID() string
	String() string
	OccurredAt() time.Time
	AggregateRootID() any
	Payload() any
}

// BaseDomainEvent 领域事件
type domainEvent struct {
	ctx             context.Context
	id              string
	aggregateRootID any
	payload         any
	occurredAt      time.Time
}

// NewBaseDomainEvent 创建新的基础领域事件
func NewDomainEvent(ctx context.Context, aggregateRootID any, payload any) DomainEvent {
	return &domainEvent{
		ctx:             ctx,
		id:              uuid.New().String(),
		aggregateRootID: aggregateRootID,
		payload:         payload,
		occurredAt:      time.Now(),
	}
}

func (e *domainEvent) String() string {
	return fmt.Sprintf("DomainEvent[%s][%s]:AggregateRootID=%v:OccurredAt=%s", e.String(), e.id, e.aggregateRootID, e.occurredAt.Format(time.RFC3339))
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

func (e *domainEvent) Payload() any {
	return e.payload
}
