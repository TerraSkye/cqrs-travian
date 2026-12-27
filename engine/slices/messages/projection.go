package messages

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/send_message"
	"strings"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "messages"

// Message is one message as a player's box shows it.
type Message struct {
	MessageID     uuid.UUID
	WorldID       uuid.UUID
	SenderID      uuid.UUID // uuid.Nil for the system
	SenderName    string
	RecipientID   uuid.UUID
	RecipientName string
	Subject       string
	Body          string
	SentAtTick    int64
	Read          bool
	System        bool      // an IGM from the system: the "sup" row, body written by the server
	AllianceID    uuid.UUID // set for an alliance circular

	DeletedBySender    bool
	DeletedByRecipient bool
	// Archived is in the recipient's Plus archive instead of the inbox.
	Archived bool
}

type nameKey struct {
	worldID  uuid.UUID
	username string // lowercased
}

var (
	mu        sync.RWMutex
	msgs      = make(map[uuid.UUID]*Message)
	inbox     = make(map[uuid.UUID][]uuid.UUID) // recipient → messages, oldest first
	sentBox   = make(map[uuid.UUID][]uuid.UUID) // sender → messages, oldest first
	names     = make(map[uuid.UUID]string)      // player → username
	worlds    = make(map[uuid.UUID]uuid.UUID)   // player → world
	players   = make(map[nameKey]uuid.UUID)     // (world, lowercased username) → player
	worldTick = make(map[uuid.UUID]int64)
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onMessageSent),
		cqrs.OnEvent(p.onIGMSent),
		cqrs.OnEvent(p.onMessageRead),
		cqrs.OnEvent(p.onMessageDeleted),
		cqrs.OnEvent(func(_ context.Context, e *events.MessageArchived) error {
			p.archive(e.MessageID, true)
			return nil
		}),
		cqrs.OnEvent(func(_ context.Context, e *events.MessageUnarchived) error {
			p.archive(e.MessageID, false)
			return nil
		}),
		cqrs.OnEvent(p.onTick),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	msgs = make(map[uuid.UUID]*Message)
	inbox = make(map[uuid.UUID][]uuid.UUID)
	sentBox = make(map[uuid.UUID][]uuid.UUID)
	names = make(map[uuid.UUID]string)
	worlds = make(map[uuid.UUID]uuid.UUID)
	players = make(map[nameKey]uuid.UUID)
	worldTick = make(map[uuid.UUID]int64)
	return nil
}

func (p *projector) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	names[event.PlayerID] = event.Username
	worlds[event.PlayerID] = event.WorldID
	players[nameKey{event.WorldID, strings.ToLower(event.Username)}] = event.PlayerID
	return nil
}

func (p *projector) onMessageSent(_ context.Context, event *events.MessageSent) error {
	mu.Lock()
	defer mu.Unlock()
	p.add(&Message{
		MessageID:     event.MessageID,
		WorldID:       event.WorldID,
		SenderID:      event.SenderID,
		SenderName:    names[event.SenderID],
		RecipientID:   event.RecipientID,
		RecipientName: names[event.RecipientID],
		Subject:       event.Subject,
		Body:          event.Body,
		SentAtTick:    event.SentAtTick,
	})
	return nil
}

func (p *projector) onIGMSent(_ context.Context, event *events.IGMSent) error {
	mu.Lock()
	defer mu.Unlock()
	sender := send_message.SystemSenderName
	if event.SenderID != uuid.Nil {
		sender = names[event.SenderID]
	}
	p.add(&Message{
		MessageID:     event.MessageID,
		WorldID:       event.WorldID,
		SenderID:      event.SenderID,
		SenderName:    sender,
		RecipientID:   event.RecipientID,
		RecipientName: names[event.RecipientID],
		Subject:       event.Subject,
		Body:          event.Body,
		SentAtTick:    event.SentAtTick,
		System:        event.SenderID == uuid.Nil,
		AllianceID:    event.AllianceID,
	})
	return nil
}

func (p *projector) add(m *Message) {
	msgs[m.MessageID] = m
	inbox[m.RecipientID] = append(inbox[m.RecipientID], m.MessageID)
	if m.SenderID != uuid.Nil {
		sentBox[m.SenderID] = append(sentBox[m.SenderID], m.MessageID)
	}
}

func (p *projector) onMessageRead(_ context.Context, event *events.MessageRead) error {
	mu.Lock()
	defer mu.Unlock()
	if m, ok := msgs[event.MessageID]; ok {
		m.Read = true
	}
	return nil
}

func (p *projector) onMessageDeleted(_ context.Context, event *events.MessageDeleted) error {
	mu.Lock()
	defer mu.Unlock()
	m, ok := msgs[event.MessageID]
	if !ok {
		return nil
	}
	if event.PlayerID == m.SenderID {
		m.DeletedBySender = true
	}
	if event.PlayerID == m.RecipientID {
		m.DeletedByRecipient = true
		m.Read = true
	}
	return nil
}

func (p *projector) archive(message uuid.UUID, archived bool) {
	mu.Lock()
	defer mu.Unlock()
	if m, ok := msgs[message]; ok {
		m.Archived = archived
	}
}

func (p *projector) onTick(_ context.Context, event *events.Tick) error {
	mu.Lock()
	defer mu.Unlock()
	worldTick[event.WorldID] = event.TickCount
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for id, m := range msgs {
		if m.WorldID == event.WorldID {
			delete(msgs, id)
		}
	}
	for player, list := range inbox {
		inbox[player] = keep(list)
	}
	for player, list := range sentBox {
		sentBox[player] = keep(list)
	}
	for key, player := range players {
		if key.worldID == event.WorldID {
			delete(players, key)
			delete(names, player)
			delete(worlds, player)
		}
	}
	delete(worldTick, event.WorldID)
	return nil
}

// keep drops the ids of messages that are gone.
func keep(list []uuid.UUID) []uuid.UUID {
	kept := list[:0]
	for _, id := range list {
		if _, ok := msgs[id]; ok {
			kept = append(kept, id)
		}
	}
	return kept
}
