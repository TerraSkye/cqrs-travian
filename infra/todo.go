package infra

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

// Todo is an item of a TodoList, with the chain of the event that last put
// it there, so the commands its work sends join that chain.
type Todo[T any] struct {
	Item          T
	CorrelationID string
	CausationID   string
}

// Chained returns work as an automation.WorkFunc that runs it under the
// chain of the event that put the item on the list, so the commands it
// sends continue that chain. An automation starts every item with no chain.
func Chained[T any](work func(ctx context.Context, t Todo[T]) error) automation.WorkFunc[Todo[T]] {
	return func(ctx context.Context, t Todo[T]) error {
		ctx = cqrs.WithCorrelationID(ctx, t.CorrelationID)
		ctx = cqrs.WithCausationID(ctx, t.CausationID)
		return work(ctx, t)
	}
}

type todo[T any] struct {
	Todo[T]
	claimedUntil time.Time
}

// TodoList is an in-memory todo list an automation works off: the pending
// items, keyed by K, kept up to date by a projection, and leased to the
// automation while it works on them.
type TodoList[K comparable, T any] struct {
	mu    sync.Mutex
	items map[K]*todo[T]
}

func NewTodoList[K comparable, T any]() *TodoList[K, T] {
	return &TodoList[K, T]{items: make(map[K]*todo[T])}
}

// Put adds or replaces the item under key, from the event handled in ctx.
// It releases the item's lease: the event recorded what its work did.
func (l *TodoList[K, T]) Put(ctx context.Context, key K, item T) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items[key] = &todo[T]{Todo: chained(ctx, item)}
}

// Update changes the item under key, if there is one, as Put does.
func (l *TodoList[K, T]) Update(ctx context.Context, key K, fn func(item *T)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.items[key]
	if !ok {
		return
	}
	fn(&t.Item)
	*t = todo[T]{Todo: chained(ctx, t.Item)}
}

// Items returns a snapshot of the items, in no particular order, for a
// projection that needs to look at its siblings.
func (l *TodoList[K, T]) Items() []T {
	l.mu.Lock()
	defer l.mu.Unlock()
	items := make([]T, 0, len(l.items))
	for _, t := range l.items {
		items = append(items, t.Item)
	}
	return items
}

// Delete removes the item under key.
func (l *TodoList[K, T]) Delete(key K) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.items, key)
}

// DeleteIf removes the item under key when match reports true for it.
func (l *TodoList[K, T]) DeleteIf(key K, match func(item T) bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t, ok := l.items[key]; ok && match(t.Item) {
		delete(l.items, key)
	}
}

// DeleteWhere removes every item for which match reports true.
func (l *TodoList[K, T]) DeleteWhere(match func(item T) bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, t := range l.items {
		if match(t.Item) {
			delete(l.items, key)
		}
	}
}

// Claim leases up to req.MaxPerKey items that are not leased and for which
// ready reports true, for req.Lease, as automation.TodoList.Claim does. The
// list is not segmented, so req.Segments is ignored.
func (l *TodoList[K, T]) Claim(_ context.Context, req automation.ClaimRequest, ready func(item T) bool) ([]Todo[T], error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	claimed := []Todo[T]{}
	for _, t := range l.items {
		if len(claimed) == req.MaxPerKey {
			break
		}
		if t.claimedUntil.After(now) || !ready(t.Item) {
			continue
		}
		t.claimedUntil = now.Add(req.Lease)
		claimed = append(claimed, t.Todo)
	}
	return claimed, nil
}

// Reset forgets every item, for the projection's Reset: a rebuild puts the
// pending ones back.
func (l *TodoList[K, T]) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = make(map[K]*todo[T])
}

func chained[T any](ctx context.Context, item T) Todo[T] {
	causationID := ""
	if id := cqrs.EventIDFromContext(ctx); id != uuid.Nil {
		causationID = id.String()
	}
	return Todo[T]{Item: item, CorrelationID: cqrs.CorrelationIDFromContext(ctx), CausationID: causationID}
}

// WorldTicks keeps the latest tick of every world, as a todo list's
// projection has seen it.
type WorldTicks struct {
	mu    sync.RWMutex
	ticks map[uuid.UUID]int64
}

func (w *WorldTicks) Set(worldID uuid.UUID, tick int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ticks == nil {
		w.ticks = make(map[uuid.UUID]int64)
	}
	w.ticks[worldID] = tick
}

func (w *WorldTicks) Get(worldID uuid.UUID) int64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.ticks[worldID]
}

// Reset forgets every world, for the projection's Reset.
func (w *WorldTicks) Reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ticks = nil
}

// Delete forgets a world, such as one that ended.
func (w *WorldTicks) Delete(worldID uuid.UUID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.ticks, worldID)
}
