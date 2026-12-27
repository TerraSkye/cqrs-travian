package messages

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/send_message"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func handle(t *testing.T, handler *cqrs.EventGroupProcessor, evts ...cqrs.Event) {
	t.Helper()
	for _, e := range evts {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBoxesAndUnread(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, alice, bob := uuid.New(), uuid.New(), uuid.New()
	m1, m2, welcome := uuid.New(), uuid.New(), send_message.WelcomeMessageID(bob)
	handle(t, handler,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: alice, Username: "Alice"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: bob, Username: "Bob"},
		&events.IGMSent{WorldID: world, MessageID: welcome, RecipientID: bob, Subject: send_message.WelcomeSubject, Body: "<b>hi</b>", SentAtTick: 1},
		&events.MessageSent{WorldID: world, MessageID: m1, SenderID: alice, RecipientID: bob, Subject: "first", Body: "one", SentAtTick: 10},
		&events.MessageSent{WorldID: world, MessageID: m2, SenderID: alice, RecipientID: bob, Subject: "second", Body: "two", SentAtTick: 50},
		&events.Tick{WorldID: world, TickCount: 60},
	)
	bobs, _ := HandleQuery(t.Context(), Query{PlayerID: bob})
	if len(bobs.Inbox) != 3 || bobs.Unread != 3 || len(bobs.Sent) != 0 {
		t.Fatalf("bob = %+v", bobs)
	}
	// Newest first; the welcome is from the system.
	if bobs.Inbox[0].Subject != "second" || bobs.Inbox[0].SenderName != "Alice" || bobs.Inbox[2].SenderName != send_message.SystemSenderName || !bobs.Inbox[2].System {
		t.Errorf("inbox = %+v", bobs.Inbox)
	}
	alices, _ := HandleQuery(t.Context(), Query{PlayerID: alice})
	// At tick 60 both sends (ticks 10 and 50) are within the last 60.
	if len(alices.Sent) != 2 || alices.Sent[0].RecipientName != "Bob" || alices.SentLastMinute != 2 || alices.CurrentTick != 60 || alices.Unread != 0 {
		t.Fatalf("alice = %+v", alices)
	}
	handle(t, handler, &events.Tick{WorldID: world, TickCount: 71})
	alices, _ = HandleQuery(t.Context(), Query{PlayerID: alice})
	if alices.SentLastMinute != 1 {
		t.Errorf("sent in the last minute at 71 = %d, want 1", alices.SentLastMinute)
	}

	// Reading clears the mark on both sides.
	handle(t, handler, &events.MessageRead{WorldID: world, MessageID: m1, ReaderID: bob, ReadAtTick: 70})
	bobs, _ = HandleQuery(t.Context(), Query{PlayerID: bob})
	alices, _ = HandleQuery(t.Context(), Query{PlayerID: alice})
	if bobs.Unread != 2 || !alices.Sent[1].Read || alices.Sent[0].Read {
		t.Errorf("after reading: bob %+v, alice sent %+v", bobs.Unread, alices.Sent)
	}

	// Bob deletes the unread second message: gone from his inbox, read
	// for Alice, still in her sent list.
	handle(t, handler, &events.MessageDeleted{WorldID: world, MessageID: m2, PlayerID: bob})
	bobs, _ = HandleQuery(t.Context(), Query{PlayerID: bob})
	alices, _ = HandleQuery(t.Context(), Query{PlayerID: alice})
	if len(bobs.Inbox) != 2 || bobs.Unread != 1 || len(alices.Sent) != 2 || !alices.Sent[0].Read {
		t.Errorf("after bob's delete: bob %+v, alice %+v", bobs, alices)
	}
	one, _ := HandleMessageQuery(t.Context(), MessageQuery{PlayerID: bob, MessageID: m2})
	if one.Found {
		t.Errorf("bob still finds the deleted message")
	}
	one, _ = HandleMessageQuery(t.Context(), MessageQuery{PlayerID: alice, MessageID: m2})
	if !one.Found || one.Message.Body != "two" {
		t.Errorf("alice's sent copy = %+v", one)
	}

	// Alice deletes it from her sent list: now nobody has it, but it
	// still counts towards her flood window.
	handle(t, handler, &events.MessageDeleted{WorldID: world, MessageID: m2, PlayerID: alice})
	alices, _ = HandleQuery(t.Context(), Query{PlayerID: alice})
	if len(alices.Sent) != 1 || alices.SentLastMinute != 1 {
		t.Errorf("after alice's delete: %+v", alices)
	}
	one, _ = HandleMessageQuery(t.Context(), MessageQuery{PlayerID: alice, MessageID: m2})
	if one.Found {
		t.Errorf("alice still finds the deleted message")
	}
	// A stranger never finds it.
	one, _ = HandleMessageQuery(t.Context(), MessageQuery{PlayerID: uuid.New(), MessageID: m1})
	if one.Found {
		t.Errorf("stranger finds the message")
	}
}

func TestPlayerLookupIgnoresCase(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, other, alice := uuid.New(), uuid.New(), uuid.New()
	handle(t, handler, &events.PlayerJoinedWorld{WorldID: world, PlayerID: alice, Username: "Alice"})
	found, _ := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, Username: " aLICE "})
	if !found.Found || found.PlayerID != alice || found.Username != "Alice" {
		t.Errorf("lookup = %+v", found)
	}
	if miss, _ := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: other, Username: "Alice"}); miss.Found {
		t.Errorf("found in another world")
	}
	if miss, _ := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, Username: "Bob"}); miss.Found {
		t.Errorf("found an unknown name")
	}
	handle(t, handler, &events.WorldEnded{WorldID: world})
	if miss, _ := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, Username: "Alice"}); miss.Found {
		t.Errorf("found after the world ended")
	}
}

func TestTheArchive(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, alice, bob := uuid.New(), uuid.New(), uuid.New()
	m1, m2 := uuid.New(), uuid.New()
	handle(t, handler,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: alice, Username: "Alice"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: bob, Username: "Bob"},
		&events.MessageSent{WorldID: world, MessageID: m1, SenderID: alice, RecipientID: bob, Subject: "first", SentAtTick: 10},
		&events.MessageSent{WorldID: world, MessageID: m2, SenderID: alice, RecipientID: bob, Subject: "second", SentAtTick: 20},
		&events.MessageArchived{WorldID: world, MessageID: m1, PlayerID: bob},
	)
	bobs, _ := HandleQuery(t.Context(), Query{PlayerID: bob})
	if len(bobs.Inbox) != 1 || bobs.Inbox[0].MessageID != m2 || len(bobs.Archive) != 1 || bobs.Archive[0].MessageID != m1 {
		t.Fatalf("inbox %+v, archive %+v", bobs.Inbox, bobs.Archive)
	}
	// An unread archived message still counts for the header icon.
	if bobs.Unread != 2 {
		t.Errorf("unread = %d, want 2", bobs.Unread)
	}
	// The sender's sent list does not change.
	if alices, _ := HandleQuery(t.Context(), Query{PlayerID: alice}); len(alices.Sent) != 2 {
		t.Errorf("alice's sent list: %d", len(alices.Sent))
	}
	handle(t, handler, &events.MessageUnarchived{WorldID: world, MessageID: m1, PlayerID: bob})
	if bobs, _ := HandleQuery(t.Context(), Query{PlayerID: bob}); len(bobs.Inbox) != 2 || len(bobs.Archive) != 0 {
		t.Errorf("after moving back: inbox %d, archive %d", len(bobs.Inbox), len(bobs.Archive))
	}
	handle(t, handler,
		&events.MessageArchived{WorldID: world, MessageID: m2, PlayerID: bob},
		&events.MessageDeleted{WorldID: world, MessageID: m2, PlayerID: bob},
	)
	if bobs, _ := HandleQuery(t.Context(), Query{PlayerID: bob}); len(bobs.Archive) != 0 {
		t.Errorf("deleted from the archive: %+v", bobs.Archive)
	}
}
