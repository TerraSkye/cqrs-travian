package debug_console

import (
	"context"
	"encoding/json"
	"fmt"
)

// Action is a single command or query that the debug console can list and
// fire. Example is the JSON encoding of the zero value of its concrete
// payload type, shown as an editable starting point in the console UI. Run
// unmarshals a caller-supplied JSON payload into that type and invokes the
// handler directly — the console never goes through a shared command/query
// bus, so an Action works whether or not its type happens to be registered
// on one.
type Action struct {
	Name    string
	Kind    string // "command" or "query"
	Example string
	Run     func(ctx context.Context, payload []byte) (any, error)
}

// Registry collects Actions for the debug console to list and fire.
type Registry struct {
	actions []Action
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Actions() []Action {
	return r.actions
}

// RegisterCommand adds handler to the registry under name, fireable as a
// command. C and R are inferred from handler's signature, e.g.:
//
//	RegisterCommand(reg, "create_world.Command", create_world.NewCommandHandler(eventStore))
func RegisterCommand[C any, R any](r *Registry, name string, handler func(ctx context.Context, cmd C) (R, error)) {
	register(r, "command", name, handler)
}

// RegisterQuery adds handler to the registry under name, fireable as a
// query. Q and R are inferred from handler's signature, e.g.:
//
//	RegisterQuery(reg, "world_listing.Query", world_listing.HandleQuery)
func RegisterQuery[Q any, R any](r *Registry, name string, handler func(ctx context.Context, qry Q) (R, error)) {
	register(r, "query", name, handler)
}

func register[T any, R any](r *Registry, kind, name string, handler func(ctx context.Context, in T) (R, error)) {
	var zero T
	example, _ := json.MarshalIndent(zero, "", "  ")

	r.actions = append(r.actions, Action{
		Name:    name,
		Kind:    kind,
		Example: string(example),
		Run: func(ctx context.Context, payload []byte) (any, error) {
			in := zero
			if len(payload) > 0 {
				if err := json.Unmarshal(payload, &in); err != nil {
					return nil, fmt.Errorf("invalid JSON payload: %w", err)
				}
			}
			return handler(ctx, in)
		},
	})
}
