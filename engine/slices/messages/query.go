package messages

import (
	"context"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/infra"
	"strings"

	"github.com/google/uuid"
)

// Query asks for a player's boxes.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is a player's inbox and sent list, newest first, as
// Database::getMessage modes 9 and 10 returned them: without what the
// player deleted from that side.
type ReadModel struct {
	Inbox []Message
	Sent  []Message
	// Archive is the received messages in the Plus archive (getMessage
	// mode 11), newest first.
	Archive []Message
	// Unread is the number of unread received messages, archived ones
	// included (Database::getUnreadMessagesCount counted every viewed =
	// 0), for the header icon.
	Unread int
	// SentLastMinute is how many messages the player sent in the last
	// send_message.FloodWindowTicks, deleted or not, for
	// send_message.Command.RecentlySent.
	SentLastMinute int
	CurrentTick    int64
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	out := &ReadModel{}
	for _, id := range inbox[query.PlayerID] {
		m := msgs[id]
		if m.DeletedByRecipient {
			continue
		}
		if m.Archived {
			out.Archive = append(out.Archive, *m)
		} else {
			out.Inbox = append(out.Inbox, *m)
		}
		if !m.Read {
			out.Unread++
		}
	}
	out.CurrentTick = worldTick[worlds[query.PlayerID]]
	for _, id := range sentBox[query.PlayerID] {
		m := msgs[id]
		if !m.DeletedBySender {
			out.Sent = append(out.Sent, *m)
		}
		if m.SentAtTick > out.CurrentTick-send_message.FloodWindowTicks {
			out.SentLastMinute++
		}
	}
	reverse(out.Inbox)
	reverse(out.Sent)
	reverse(out.Archive)
	return out, nil
}

func reverse(list []Message) {
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
}

// MessageQuery asks for one message as the player sees it.
type MessageQuery struct {
	PlayerID  uuid.UUID
	MessageID uuid.UUID
}

func (q MessageQuery) ID() []byte { return []byte(q.PlayerID.String() + "|" + q.MessageID.String()) }

// MessageReadModel is the message, when the player has it in the inbox or
// the sent list (Message::loadMessage only finds it there).
type MessageReadModel struct {
	Found   bool
	Message Message
}

func HandleMessageQuery(ctx context.Context, query MessageQuery) (*MessageReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	m, ok := msgs[query.MessageID]
	if !ok {
		return &MessageReadModel{}, nil
	}
	inInbox := m.RecipientID == query.PlayerID && !m.DeletedByRecipient
	inSent := m.SenderID == query.PlayerID && !m.DeletedBySender
	if !inInbox && !inSent {
		return &MessageReadModel{}, nil
	}
	return &MessageReadModel{Found: true, Message: *m}, nil
}

// PlayerQuery resolves a username in a world to the player, for the
// recipient of a message (Message::sendMessage: getUserField(name, "id")),
// or, with PlayerID, a player to the name (the "Write message" link's
// nachrichten.php?t=1&id=).
type PlayerQuery struct {
	WorldID  uuid.UUID
	Username string
	PlayerID uuid.UUID
}

func (q PlayerQuery) ID() []byte {
	return []byte(q.WorldID.String() + "|" + strings.ToLower(q.Username) + "|" + q.PlayerID.String())
}

type PlayerReadModel struct {
	Found    bool
	PlayerID uuid.UUID
	Username string // as the player spelled it
}

func HandlePlayerQuery(ctx context.Context, query PlayerQuery) (*PlayerReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	if query.PlayerID != uuid.Nil {
		name, ok := names[query.PlayerID]
		if !ok {
			return &PlayerReadModel{}, nil
		}
		return &PlayerReadModel{Found: true, PlayerID: query.PlayerID, Username: name}, nil
	}
	id, ok := players[nameKey{query.WorldID, strings.ToLower(strings.TrimSpace(query.Username))}]
	if !ok {
		return &PlayerReadModel{}, nil
	}
	return &PlayerReadModel{Found: true, PlayerID: id, Username: names[id]}, nil
}
