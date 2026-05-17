package processor

import (
	"context"
	"log"
	"time"
)

type wakeupSource string

const (
	wakeupNudge wakeupSource = "nudge"
	wakeupPoll  wakeupSource = "poll"
)

// OnItem registers a handler function — mirrors cqrs.OnEvent in naming.
func OnItem[T TodoItem](fn HandlerFunc[T]) HandlerFunc[T] { return fn }

// BeforeFunc modifies the context before the handler is called for each item.
// OTEL span and domain MessageMeta are already in context when these run.
type BeforeFunc func(ctx context.Context) context.Context

// SubscriberBefore registers middleware that runs before each item is handled.
// Funcs are applied in order; each receives the ctx from the previous one.
//
// Example:
//
//	proc.SubscriberBefore(
//	    func(ctx context.Context) context.Context {
//	        if jwt, found := GetJwt(ctx); found {
//	            jwt.Actor   = "Afosto <system>"
//	            jwt.Subject = "system"
//	            jwt.Type    = "SYSTEM"
//	            ctx, _      = SetJwt(ctx, jwt.String())
//	        }
//	        return ctx
//	    },
//	    func(ctx context.Context) context.Context {
//	        meta := todo.MustMetaFromContext(ctx)
//	        return SetIdempotencyKey(ctx, meta.MessageID)
//	    },
//	)
func (p *Processor[T]) SubscriberBefore(fns ...BeforeFunc) {
	p.before = append(p.before, fns...)
}

// ProcessorConfig controls polling and batch behaviour.
type ProcessorConfig struct {
	BatchSize        int           // rows claimed per DB round-trip
	PollInterval     time.Duration // fallback poll when no nudge arrives
	StuckItemTimeout time.Duration // how long before a 'processing' item is considered stuck
}

var DefaultConfig = ProcessorConfig{
	BatchSize:        10,
	PollInterval:     1 * time.Minute,
	StuckItemTimeout: 5 * time.Minute,
}

// Processor drains a todo list by calling HandlerFunc for each pending item.
type Processor[T TodoItem] struct {
	name    string
	repo    Repository[T]
	handler HandlerFunc[T]
	config  ProcessorConfig
	nudgeCh chan struct{}
	before  []BeforeFunc
}

// NewProcessor creates a Processor with OTEL metrics wired in.
// Accepts any Repository[T] implementation.
func NewProcessor[T TodoItem](
	name string,
	repo Repository[T],
	handler HandlerFunc[T],
	config ProcessorConfig,
) (*Processor[T], error) {
	return &Processor[T]{
		name:    name,
		repo:    repo,
		handler: handler,
		config:  config,
		nudgeCh: make(chan struct{}, 100),
	}, nil
}

// Nudge wakes the processor immediately to check for pending items.
func (p *Processor[T]) Nudge() {
	select {
	case p.nudgeCh <- struct{}{}:
	default:
	}
}

// Start launches Run in its own goroutine.
// Returns a channel that receives the final error when the processor stops.
func (p *Processor[T]) Start(ctx context.Context) <-chan error {
	errc := make(chan error, 1)
	go func() { errc <- p.Run(ctx) }()
	return errc
}

// Run starts the processor loop. Blocks until ctx is cancelled.
func (p *Processor[T]) Run(ctx context.Context) error {
	dbCtx := context.WithoutCancel(ctx)

	pollTicker := time.NewTicker(p.config.PollInterval)
	stuckTicker := time.NewTicker(p.config.StuckItemTimeout / 2)
	defer pollTicker.Stop()
	defer stuckTicker.Stop()

	log.Printf("[%s] processor started", p.name)
	p.process(ctx, dbCtx, wakeupPoll)

	for {
		select {
		case <-p.nudgeCh:
			p.drainNudges()
			p.process(ctx, dbCtx, wakeupNudge)
			continue
		default:
		}

		select {
		case <-ctx.Done():
			log.Printf("[%s] processor stopped", p.name)
			return ctx.Err()

		case <-p.nudgeCh:
			p.drainNudges()
			p.process(ctx, dbCtx, wakeupNudge)

		case <-pollTicker.C:
			p.process(ctx, dbCtx, wakeupPoll)

		case <-stuckTicker.C:
			rescued, err := p.repo.ReclaimStuck(dbCtx, p.config.StuckItemTimeout)
			if err != nil {
				log.Printf("[%s] reclaim stuck error: %v", p.name, err)
				continue
			}
			if rescued > 0 {
				log.Printf("[%s] reclaimed %d stuck items", p.name, rescued)
				p.Nudge()
			}
		}
	}
}

func (p *Processor[T]) process(handlerCtx, dbCtx context.Context, source wakeupSource) {

	iter := p.repo.Iterate(dbCtx, p.config.BatchSize)
	var totalProcessed int64

	for {
		select {
		case <-handlerCtx.Done():
			return
		default:
		}

		for iter.Next(dbCtx) {
			elapsed, err := p.processItem(handlerCtx, dbCtx, iter.Value())

			_ = err
			_ = elapsed
		}

		if err := iter.Err(); err != nil {
			return
		}

		totalProcessed++

	}
}

func (p *Processor[T]) processItem(runCtx, dbCtx context.Context, item T) (time.Duration, error) {
	for _, fn := range p.before {
		runCtx = fn(runCtx)
	}

	elapsed, err := p.handler(runCtx, item)

	if err != nil {
		log.Printf("[%s] handler error for item %s: %v", p.name, item.GetID(), err)
		if resetErr := p.repo.ResetItem(dbCtx, item.GetID()); resetErr != nil {
			log.Printf("[%s] reset error for item %s: %v", p.name, item.GetID(), resetErr)
		}
		return elapsed, err
	}

	return elapsed, nil
}

func (p *Processor[T]) drainNudges() {
	for {
		select {
		case <-p.nudgeCh:
		default:
			return
		}
	}
}
