package infra

import (
	"context"
	"sync"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

var (
	probesMu        sync.Mutex
	projectionStore projection.Store
	probes          = make(map[string]*projection.Probe)
)

// SetProjectionStore sets the store the projection runners publish their
// progress to, which WaitForProjection follows.
func SetProjectionStore(store projection.Store) {
	probesMu.Lock()
	defer probesMu.Unlock()
	projectionStore = store
	probes = make(map[string]*projection.Probe)
}

// WaitForProjection blocks until the named projection has processed the log
// up to the event being handled in ctx, so an automation querying a read model
// sees the effects of every event before the one it reacts to. Outside an event
// handler it returns at once.
func WaitForProjection(ctx context.Context, name string) error {
	return WaitForProjectionAt(ctx, name, cqrs.GlobalPositionFromContext(ctx))
}

// WaitForProjectionAt blocks until the named projection has processed the
// log up to position, so a page can show the effect of a command it just
// sent (its AppendResult.GlobalPosition). Position 0 returns at once.
func WaitForProjectionAt(ctx context.Context, name string, position uint64) error {
	if position == 0 {
		return nil
	}

	probesMu.Lock()
	if projectionStore == nil {
		probesMu.Unlock()
		return nil
	}
	probe, ok := probes[name]
	if !ok {
		probe = projection.NewProbe(projection.ProbeDefinition{Name: name}, projectionStore)
		probes[name] = probe
	}
	probesMu.Unlock()

	return probe.WaitUntil(ctx, position)
}
