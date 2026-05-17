package processor

import (
	"context"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// TodoItem is the constraint for items managed by any Repository.
// Your domain structs must implement this interface.
//
// Example:
//
//	type PaymentTodoItem struct {
//	    ID      string
//	    OrderID string
//	    Amount  float64
//	    Meta    todo.MessageMeta
//	}
//
//	func (p PaymentTodoItem) GetID() string             { return p.ID }
//	func (p PaymentTodoItem) GetMeta() todo.MessageMeta { return p.Meta }
type TodoItem interface {
	GetID() string
	GetMeta() MessageMeta
}

// Repository[T] is the interface both the SQL and in-memory implementations satisfy.
// Depend on this interface in your Processor and tests — never on a concrete type.
type Repository[T TodoItem] interface {
	// Iterate returns a lazy Iterator[T] that claims and yields pending items
	// in batches. Signals io.EOF when the todo list is empty.
	Iterate(ctx context.Context, batchSize int) *cqrs.Iterator[T]

	// ResetItem releases a claimed item back to 'pending' after a failure.
	// The item will be retried on the next Run().
	ResetItem(ctx context.Context, id string) error

	// ReclaimStuck resets items that have been in 'processing' longer than
	// olderThan. Used to recover from crashed workers.
	// Returns the number of items rescued.
	ReclaimStuck(ctx context.Context, olderThan time.Duration) (int64, error)

	// queryPendingCount returns the current number of pending items.
	// Used internally by OTEL metrics for the queue depth gauge.
	queryPendingCount(ctx context.Context) (int64, error)
}

// MessageMeta carries tracing IDs through the event-driven system.
// Every command, event and todo item carries these IDs so that a full
// business transaction can be reconstructed across async boundaries.
type MessageMeta struct {
	MessageID     string // unique ID of this specific message
	TraceID       string // constant across the entire business transaction
	CausationID   string // ID of the message that directly caused this one
	CorrelationID string // ties all messages in one flow together (often == TraceID)
}

// NewRootMeta creates metadata for the first message in a trace,
// e.g. originating from an HTTP request.
func NewRootMeta(correlationID string) MessageMeta {
	id := uuid.NewString()
	return MessageMeta{
		MessageID:     id,
		TraceID:       id,
		CausationID:   id,
		CorrelationID: correlationID,
	}
}

// NewChildMeta creates metadata for a message caused by a parent.
// TraceID and CorrelationID are carried forward unchanged.
// CausationID points to the parent message.
func NewChildMeta(parent MessageMeta) MessageMeta {
	return MessageMeta{
		MessageID:     uuid.NewString(),
		TraceID:       parent.TraceID,
		CausationID:   parent.MessageID,
		CorrelationID: parent.CorrelationID,
	}
}

// ─────────────────────────────────────────
//  CONTEXT HELPERS
// ─────────────────────────────────────────

type contextKey string

const metaKey contextKey = "todo.message_meta"

// ContextWithMeta stores MessageMeta in ctx.
func ContextWithMeta(ctx context.Context, meta MessageMeta) context.Context {
	return context.WithValue(ctx, metaKey, meta)
}

// MetaFromContext retrieves MessageMeta from ctx.
func MetaFromContext(ctx context.Context) (MessageMeta, bool) {
	meta, ok := ctx.Value(metaKey).(MessageMeta)
	return meta, ok
}

// MustMetaFromContext retrieves MessageMeta from ctx or panics.
// Use in handlers where meta is always expected to be present.
func MustMetaFromContext(ctx context.Context) MessageMeta {
	meta, ok := MetaFromContext(ctx)
	if !ok {
		panic("todo: MessageMeta not found in context — was the processor set up correctly?")
	}
	return meta
}
