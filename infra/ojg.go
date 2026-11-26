package infra

import (
	"context"
	"sync/atomic"

	cqrs "github.com/terraskye/eventsourcing"
)

func OnEventWithCheckpoint[T any, PT interface {
	*T
	cqrs.Event
}](fn func(ctx context.Context, ev PT) error, pointer *atomic.Uint64) cqrs.EventHandler {
	wrapped := func(ctx context.Context, ev PT) error {
		if err := fn(ctx, ev); err != nil {
			return err
		}

		version := cqrs.GlobalPositionFromContext(ctx)
		pointer.Store(version)
		return nil
	}
	return cqrs.OnEvent[T, PT](wrapped)
}
