package send_message

import (
	"cqrs-travian/engine/events"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, message, sender, recipient, stranger = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func sent() []cqrs.Event {
	return []cqrs.Event{&events.MessageSent{WorldID: world, MessageID: message, SenderID: sender, RecipientID: recipient, Subject: "Hi", Body: "hello", SentAtTick: 10}}
}

func send() Command {
	return Command{WorldID: world, MessageID: message, SenderID: sender, RecipientID: recipient, Subject: "Hi", Body: "hello", CurrentTick: 10}
}

func TestSendMessage(t *testing.T) {
	long := strings.Repeat("x", MaxSubjectLength+1)
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    func(c Command) Command
		err    error
	}{
		{"happy path", nil, func(c Command) Command { return c }, nil},
		{"to oneself", nil, func(c Command) Command { c.RecipientID = sender; return c }, nil},
		{"five in a minute is fine", nil, func(c Command) Command { c.RecentlySent = FloodLimit; return c }, nil},
		{"message exists", sent(), func(c Command) Command { return c }, ErrMessageExists},
		{"unknown recipient", nil, func(c Command) Command { c.RecipientID = uuid.Nil; return c }, ErrNoRecipient},
		{"flooding", nil, func(c Command) Command { c.RecentlySent = FloodLimit + 1; return c }, ErrTooManyMessages},
		{"subject too long", nil, func(c Command) Command { c.Subject = long; return c }, ErrSubjectTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := tt.cmd(send())
			evts, err := decide(apply(tt.events...), cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				e := evts[0].(*events.MessageSent)
				if e.MessageID != message || e.SenderID != sender || e.RecipientID != cmd.RecipientID || e.Subject != "Hi" || e.Body != "hello" || e.SentAtTick != 10 {
					t.Errorf("sent = %+v", e)
				}
			}
		})
	}
}

func TestEmptySubjectBecomesNoSubject(t *testing.T) {
	cmd := send()
	cmd.Subject = "   "
	evts, err := decide(apply(), cmd)
	if err != nil || evts[0].(*events.MessageSent).Subject != NoSubject {
		t.Fatalf("decide = %v, %v", evts, err)
	}
	// A subject of exactly the maximum passes.
	cmd.Subject = strings.Repeat("ä", MaxSubjectLength)
	if _, err := decide(apply(), cmd); err != nil {
		t.Errorf("35 characters: %v", err)
	}
}

func TestReadMessage(t *testing.T) {
	read := func(player uuid.UUID) ReadCommand {
		return ReadCommand{WorldID: world, MessageID: message, PlayerID: player, CurrentTick: 20}
	}
	if _, err := decideRead(apply(), read(recipient)); err != ErrMessageNotFound {
		t.Errorf("no message: %v", err)
	}
	if _, err := decideRead(apply(sent()...), read(stranger)); err != ErrNotParticipant {
		t.Errorf("stranger: %v", err)
	}
	if evts, err := decideRead(apply(sent()...), read(sender)); err != nil || evts != nil {
		t.Errorf("sender does not mark it read: %v, %v", evts, err)
	}
	evts, err := decideRead(apply(sent()...), read(recipient))
	if err != nil || len(evts) != 1 {
		t.Fatalf("recipient: %v, %v", evts, err)
	}
	e := evts[0].(*events.MessageRead)
	if e.ReaderID != recipient || e.ReadAtTick != 20 || e.MessageID != message {
		t.Errorf("read = %+v", e)
	}
	if again, err := decideRead(apply(append(sent(), evts...)...), read(recipient)); err != nil || again != nil {
		t.Errorf("read twice: %v, %v", again, err)
	}
}

func TestDeleteMessage(t *testing.T) {
	del := func(player uuid.UUID) DeleteCommand {
		return DeleteCommand{WorldID: world, MessageID: message, PlayerID: player, CurrentTick: 30}
	}
	if _, err := decideDelete(apply(), del(recipient)); err != ErrMessageNotFound {
		t.Errorf("no message: %v", err)
	}
	if _, err := decideDelete(apply(sent()...), del(stranger)); err != ErrNotParticipant {
		t.Errorf("stranger: %v", err)
	}
	// The sender's delete only removes it from the sent list.
	evts, err := decideDelete(apply(sent()...), del(sender))
	if err != nil || len(evts) != 1 || evts[0].(*events.MessageDeleted).PlayerID != sender {
		t.Fatalf("sender: %v, %v", evts, err)
	}
	s := apply(append(sent(), evts...)...)
	if again, err := decideDelete(s, del(sender)); err != nil || again != nil {
		t.Errorf("sender twice: %v, %v", again, err)
	}
	// The recipient's delete of an unread message marks it read first.
	evts, err = decideDelete(s, del(recipient))
	if err != nil || len(evts) != 2 {
		t.Fatalf("recipient: %v, %v", evts, err)
	}
	if _, ok := evts[0].(*events.MessageRead); !ok {
		t.Errorf("first event = %T, want MessageRead", evts[0])
	}
	if d := evts[1].(*events.MessageDeleted); d.PlayerID != recipient {
		t.Errorf("deleted = %+v", d)
	}
	// Already read: only the deletion.
	readFirst := append(sent(), &events.MessageRead{WorldID: world, MessageID: message, ReaderID: recipient})
	evts, err = decideDelete(apply(readFirst...), del(recipient))
	if err != nil || len(evts) != 1 {
		t.Errorf("read then deleted: %v, %v", evts, err)
	}
}

func TestSelfMessageIsDeletedFromBothSidesAtOnce(t *testing.T) {
	self := &events.MessageSent{WorldID: world, MessageID: message, SenderID: sender, RecipientID: sender, Subject: "note", SentAtTick: 1}
	evts, err := decideDelete(apply(self), DeleteCommand{WorldID: world, MessageID: message, PlayerID: sender})
	if err != nil || len(evts) != 2 {
		t.Fatalf("delete = %v, %v", evts, err)
	}
	if again, _ := decideDelete(apply(self, evts[0], evts[1]), DeleteCommand{WorldID: world, MessageID: message, PlayerID: sender}); again != nil {
		t.Errorf("deleted twice")
	}
}

func TestSendIGM(t *testing.T) {
	cmd := SendIGMCommand{WorldID: world, MessageID: WelcomeMessageID(recipient), RecipientID: recipient, Subject: WelcomeSubject, Body: "welcome", CurrentTick: 5}
	evts, err := decideIGM(apply(), cmd)
	if err != nil || len(evts) != 1 {
		t.Fatalf("decide = %v, %v", evts, err)
	}
	e := evts[0].(*events.IGMSent)
	if e.SenderID != uuid.Nil || e.RecipientID != recipient || e.Subject != WelcomeSubject || e.SentAtTick != 5 {
		t.Errorf("igm = %+v", e)
	}
	if _, err := decideIGM(apply(evts...), cmd); err != ErrMessageExists {
		t.Errorf("twice: %v", err)
	}
	cmd.RecipientID = uuid.Nil
	if _, err := decideIGM(apply(), cmd); err != ErrNoRecipient {
		t.Errorf("no recipient: %v", err)
	}
	// The recipient reads and deletes an IGM like any message.
	s := apply(evts...)
	if read, err := decideRead(s, ReadCommand{WorldID: world, MessageID: cmd.MessageID, PlayerID: recipient}); err != nil || len(read) != 1 {
		t.Errorf("read igm: %v, %v", read, err)
	}
	if WelcomeMessageID(recipient) != cmd.MessageID || WelcomeMessageID(sender) == cmd.MessageID {
		t.Errorf("welcome ids are not per player")
	}
}

func TestWelcomeMessage(t *testing.T) {
	body := WelcomeMessage(Welcome{Username: "smoker", ServerName: "Travian", Started: time.Date(2026, 5, 17, 17, 46, 0, 0, time.UTC), Players: 12, Alliances: 0, ProtectionHours: 72})
	for _, want := range []string{"Hello smoker,", "Since the 26.05.17 at 17:46", "12 players in 0 Alliances", "protection for 72 hours", "Regards, Travian"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in %q", want, body)
		}
	}
	if strings.Contains(body, "%") {
		t.Errorf("placeholder left: %q", body)
	}
}

func TestWelcomeMessageEscapesNames(t *testing.T) {
	body := WelcomeMessage(Welcome{Username: "<b>x</b>", ServerName: "a&b"})
	if strings.Contains(body, "<b>x</b>") || !strings.Contains(body, "Hello &lt;b&gt;x&lt;/b&gt;,") {
		t.Errorf("username not escaped: %q", body)
	}
	if !strings.Contains(body, "a&amp;b") {
		t.Errorf("world name not escaped: %q", body)
	}
}

func TestArchivingAMessage(t *testing.T) {
	archive := ArchiveCommand{WorldID: world, MessageID: message, PlayerID: recipient, Archive: true, Plus: true}
	evts, err := decideArchive(apply(sent()...), archive)
	if err != nil || len(evts) != 1 {
		t.Fatalf("archive: %v, %v", evts, err)
	}
	if _, ok := evts[0].(*events.MessageArchived); !ok {
		t.Fatalf("archive: %T", evts[0])
	}
	archived := apply(append(sent(), evts...)...)
	if again, err := decideArchive(archived, archive); err != nil || again != nil {
		t.Errorf("archiving twice: %v, %v", again, err)
	}
	// Back to the inbox, with or without Plus.
	back := archive
	back.Archive, back.Plus = false, false
	evts, err = decideArchive(archived, back)
	if err != nil || len(evts) != 1 {
		t.Fatalf("back: %v, %v", evts, err)
	}
	if _, ok := evts[0].(*events.MessageUnarchived); !ok {
		t.Fatalf("back: %T", evts[0])
	}
	for name, c := range map[string]struct {
		s   state
		cmd ArchiveCommand
		err error
	}{
		"without Plus":  {apply(sent()...), ArchiveCommand{MessageID: message, PlayerID: recipient, Archive: true}, ErrNoPlus},
		"by the sender": {apply(sent()...), ArchiveCommand{MessageID: message, PlayerID: sender, Archive: true, Plus: true}, ErrNotParticipant},
		"a stranger":    {apply(sent()...), ArchiveCommand{MessageID: message, PlayerID: stranger, Archive: true, Plus: true}, ErrNotParticipant},
		"unknown":       {apply(), archive, ErrMessageNotFound},
		"deleted":       {apply(append(sent(), &events.MessageDeleted{MessageID: message, PlayerID: recipient})...), archive, ErrMessageNotFound},
	} {
		if _, err := decideArchive(c.s, c.cmd); err != c.err {
			t.Errorf("%s: %v, want %v", name, err, c.err)
		}
	}
}
