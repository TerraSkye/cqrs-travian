package send_message

import (
	"context"
	"cqrs-travian/engine/events"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

const (
	// MaxSubjectLength is the subject field's maxlength in
	// Templates/Message/write.tpl.
	MaxSubjectLength = 35
	// MaxRecipientLength is the recipient field's maxlength there.
	MaxRecipientLength = 20
	// NoSubject replaces an empty subject (Message::sendMessage).
	NoSubject = "No subject"
	// FloodLimit and FloodWindowTicks: Message::sendMessage refuses a
	// message when the sender already sent more than five in the last 60
	// seconds of real time; the port's tick is one real second.
	FloodLimit       = 5
	FloodWindowTicks = 60
	// SystemSenderName is how the system's messages are signed: the
	// legacy user id 1, "Support", which Message::sendWelcome sent as.
	SystemSenderName = "Support"
)

var (
	ErrMessageExists   = errors.New("message already exists")
	ErrMessageNotFound = errors.New("message not found")
	ErrNoRecipient     = errors.New("name does not exist")
	ErrSubjectTooLong  = errors.New("subject is too long")
	ErrTooManyMessages = errors.New("too many messages sent in the last minute")
	ErrNotParticipant  = errors.New("message does not belong to this player")
	ErrNoPlus          = errors.New("the archive needs a Plus account")
)

var _ cqrs.Command = (*Command)(nil)

// Command sends a message from SenderID to RecipientID. MessageID names the
// new message's stream, so the caller generates it. RecipientID is
// side-loaded by the page from the recipient's username
// (messages.PlayerQuery), and RecentlySent from the sender's box
// (messages.ReadModel.SentLastMinute), as CurrentTick is.
type Command struct {
	WorldID      uuid.UUID
	MessageID    uuid.UUID
	SenderID     uuid.UUID
	RecipientID  uuid.UUID
	Subject      string
	Body         string
	RecentlySent int // messages the sender sent in the last FloodWindowTicks
	CurrentTick  int64
}

func (c Command) CommandType() string { return "send_message.Command" }

func (c Command) AggregateID() string { return c.MessageID.String() }

type state struct {
	exists      bool
	senderID    uuid.UUID
	recipientID uuid.UUID
	read        bool
	archived    bool
	deletedBy   map[uuid.UUID]bool
}

func initialState() state {
	return state{deletedBy: make(map[uuid.UUID]bool)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.MessageSent:
		s.exists = true
		s.senderID = event.SenderID
		s.recipientID = event.RecipientID
	case *events.IGMSent:
		s.exists = true
		s.senderID = event.SenderID
		s.recipientID = event.RecipientID
	case *events.MessageRead:
		s.read = true
	case *events.MessageDeleted:
		s.deletedBy[event.PlayerID] = true
	case *events.MessageArchived:
		s.archived = true
	case *events.MessageUnarchived:
		s.archived = false
	}
	return s
}

// Subject returns the subject as it is sent: trimmed, "No subject" when
// empty.
func Subject(subject string) string {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return NoSubject
	}
	return subject
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if s.exists {
		return nil, ErrMessageExists
	}
	if cmd.RecipientID == uuid.Nil {
		return nil, ErrNoRecipient
	}
	if cmd.RecentlySent > FloodLimit {
		return nil, ErrTooManyMessages
	}
	subject := Subject(cmd.Subject)
	if utf8.RuneCountInString(subject) > MaxSubjectLength {
		return nil, ErrSubjectTooLong
	}
	return []cqrs.Event{
		&events.MessageSent{
			WorldID:     cmd.WorldID,
			MessageID:   cmd.MessageID,
			SenderID:    cmd.SenderID,
			RecipientID: cmd.RecipientID,
			Subject:     subject,
			Body:        cmd.Body,
			SentAtTick:  cmd.CurrentTick,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.NoStream{}))
}

var _ cqrs.Command = (*ReadCommand)(nil)

// ReadCommand marks a message read by the player opening it.
type ReadCommand struct {
	WorldID     uuid.UUID
	MessageID   uuid.UUID
	PlayerID    uuid.UUID
	CurrentTick int64
}

func (c ReadCommand) CommandType() string { return "send_message.ReadCommand" }

func (c ReadCommand) AggregateID() string { return c.MessageID.String() }

func decideRead(s state, cmd ReadCommand) ([]cqrs.Event, error) {
	if !s.exists {
		return nil, ErrMessageNotFound
	}
	if cmd.PlayerID != s.senderID && cmd.PlayerID != s.recipientID {
		return nil, ErrNotParticipant
	}
	// Only the recipient's reading counts (getMessage mode 4 updates
	// where target is the reader); a sender looking at a sent message
	// leaves it "(unread)".
	if cmd.PlayerID != s.recipientID || s.read {
		return nil, nil
	}
	return []cqrs.Event{
		&events.MessageRead{WorldID: cmd.WorldID, MessageID: cmd.MessageID, ReaderID: cmd.PlayerID, ReadAtTick: cmd.CurrentTick},
	}, nil
}

func NewReadCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ReadCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideRead, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*DeleteCommand)(nil)

// DeleteCommand removes a message from the player's side of it: the
// recipient's inbox, the sender's sent list, or both for a message to
// oneself.
type DeleteCommand struct {
	WorldID     uuid.UUID
	MessageID   uuid.UUID
	PlayerID    uuid.UUID
	CurrentTick int64
}

func (c DeleteCommand) CommandType() string { return "send_message.DeleteCommand" }

func (c DeleteCommand) AggregateID() string { return c.MessageID.String() }

func decideDelete(s state, cmd DeleteCommand) ([]cqrs.Event, error) {
	if !s.exists {
		return nil, ErrMessageNotFound
	}
	if cmd.PlayerID != s.senderID && cmd.PlayerID != s.recipientID {
		return nil, ErrNotParticipant
	}
	if s.deletedBy[cmd.PlayerID] {
		return nil, nil
	}
	var evts []cqrs.Event
	// Deleting from the inbox marks the message read as well (getMessage
	// mode 5 sets deltarget and viewed), so the sender's "(unread)" goes.
	if cmd.PlayerID == s.recipientID && !s.read {
		evts = append(evts, &events.MessageRead{WorldID: cmd.WorldID, MessageID: cmd.MessageID, ReaderID: cmd.PlayerID, ReadAtTick: cmd.CurrentTick})
	}
	return append(evts, &events.MessageDeleted{WorldID: cmd.WorldID, MessageID: cmd.MessageID, PlayerID: cmd.PlayerID}), nil
}

func NewDeleteCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd DeleteCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideDelete, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ArchiveCommand)(nil)

// ArchiveCommand moves a received message into the Plus archive
// (Archive true, the inbox's Archive button) or back into the inbox
// (false, the archive's Back button).
type ArchiveCommand struct {
	WorldID   uuid.UUID
	MessageID uuid.UUID
	PlayerID  uuid.UUID
	Archive   bool
	// Plus is whether the player's Plus account runs (plus_features,
	// side-loaded: the message's stream does not see it). Archiving
	// needs it; moving back does not, so a lapsed Plus locks nothing in.
	Plus bool
}

func (c ArchiveCommand) CommandType() string { return "send_message.ArchiveCommand" }

func (c ArchiveCommand) AggregateID() string { return c.MessageID.String() }

func decideArchive(s state, cmd ArchiveCommand) ([]cqrs.Event, error) {
	if !s.exists || s.deletedBy[cmd.PlayerID] {
		return nil, ErrMessageNotFound
	}
	// Only the inbox has an archive (getMessage mode 6: target = uid).
	if cmd.PlayerID != s.recipientID {
		return nil, ErrNotParticipant
	}
	if cmd.Archive == s.archived {
		return nil, nil
	}
	if !cmd.Archive {
		return []cqrs.Event{&events.MessageUnarchived{WorldID: cmd.WorldID, MessageID: cmd.MessageID, PlayerID: cmd.PlayerID}}, nil
	}
	if !cmd.Plus {
		return nil, ErrNoPlus
	}
	return []cqrs.Event{&events.MessageArchived{WorldID: cmd.WorldID, MessageID: cmd.MessageID, PlayerID: cmd.PlayerID}}, nil
}

func NewArchiveCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ArchiveCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideArchive, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*SendIGMCommand)(nil)

// SendIGMCommand sends a player a message from the system, as
// Message::sendWelcome did from the "Support" user: no flood limit, the
// subject as given. An alliance circular (massmessage.php) is the same
// message to every member with SenderID the writer and AllianceID set.
type SendIGMCommand struct {
	WorldID     uuid.UUID
	MessageID   uuid.UUID
	SenderID    uuid.UUID // uuid.Nil for the system
	AllianceID  uuid.UUID // set for an alliance circular
	RecipientID uuid.UUID
	Subject     string
	Body        string
	CurrentTick int64
}

func (c SendIGMCommand) CommandType() string { return "send_message.SendIGMCommand" }

func (c SendIGMCommand) AggregateID() string { return c.MessageID.String() }

func decideIGM(s state, cmd SendIGMCommand) ([]cqrs.Event, error) {
	if s.exists {
		return nil, ErrMessageExists
	}
	if cmd.RecipientID == uuid.Nil {
		return nil, ErrNoRecipient
	}
	return []cqrs.Event{
		&events.IGMSent{
			WorldID:     cmd.WorldID,
			MessageID:   cmd.MessageID,
			SenderID:    cmd.SenderID,
			AllianceID:  cmd.AllianceID,
			RecipientID: cmd.RecipientID,
			Subject:     Subject(cmd.Subject),
			Body:        cmd.Body,
			SentAtTick:  cmd.CurrentTick,
		},
	}, nil
}

func NewSendIGMCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd SendIGMCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideIGM, cqrs.WithStreamState(cqrs.NoStream{}))
}
