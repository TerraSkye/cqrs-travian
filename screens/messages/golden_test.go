package messages

import (
	"bytes"
	"testing"
	"time"

	"cqrs-travian/engine/slices/messages"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
	"cqrs-travian/screens/layout"

	"github.com/google/uuid"
)

// TestInboxMatchesPHP compares Golden's inbox, holding the unread welcome
// message from the system, with the one the legacy PHP game serves
// (testdata/php/inbox.html, fetched by tools/php-reference).
func TestInboxMatchesPHP(t *testing.T) {
	player := uuid.New()
	d := pageData{
		WorldID:  golden.WorldID,
		Username: golden.Username,
		Village:  golden.Village(),
		PlayerID: player,
		Box: &messages.ReadModel{
			Inbox: []messages.Message{{
				MessageID:   uuid.New(),
				SenderName:  "Support",
				RecipientID: player,
				Subject:     "Useful tips & information",
				System:      true,
			}},
			Unread: 1,
		},
	}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/inbox.html", out.String())
}

// welcome is Golden's welcome message as the system sends it.
func welcome(player uuid.UUID, now int64) messages.Message {
	return messages.Message{
		MessageID: uuid.New(), SenderName: "Support", RecipientID: player, RecipientName: golden.Username,
		Subject: send_message.WelcomeSubject, System: true, Read: true, SentAtTick: now,
		Body: send_message.WelcomeMessage(send_message.Welcome{
			Username: golden.Username, ServerName: "Golden", Started: time.Now(), Players: 1, ProtectionHours: 12,
		}),
	}
}

// TestMessagePagesMatchesPHP compares reading the welcome message
// (nachrichten.php?id=1), the write form (t=1) and the empty sent list
// (t=2) with PHP's (testdata/php/read_welcome.html, write.html, sent.html).
func TestMessagePagesMatchesPHP(t *testing.T) {
	player := uuid.New()
	v := golden.Village()
	msg := welcome(player, v.CurrentTick)
	for _, c := range []struct {
		golden string
		d      pageData
	}{
		{"read_welcome", pageData{Message: &msg, Box: &messages.ReadModel{Inbox: []messages.Message{msg}}}},
		{"write", pageData{Tab: "1", Box: &messages.ReadModel{}}},
		{"sent", pageData{Tab: "2", Box: &messages.ReadModel{}}},
	} {
		t.Run(c.golden, func(t *testing.T) {
			d := c.d
			d.WorldID, d.Username, d.Village, d.PlayerID = golden.WorldID, golden.Username, v, player
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, "testdata/php/"+c.golden+".html", out.String())
		})
	}
}

// TestPlusMessagePagesMatchPHP compares the pages with a running Plus
// account (`state plus`) with PHP's: the inbox with the Archive button
// (inbox_plus.html), the empty archive (t=3, archive.html), the empty
// notes (t=4, notes.html) and the notes after saving "farm 12|-3"
// (notes_saved.html).
func TestPlusMessagePagesMatchPHP(t *testing.T) {
	player := uuid.New()
	v := golden.Village()
	unread := messages.Message{MessageID: uuid.New(), SenderName: "Support", RecipientID: player, Subject: "Useful tips & information", System: true}
	for _, c := range []struct {
		golden string
		d      pageData
	}{
		{"inbox_plus", pageData{Box: &messages.ReadModel{Inbox: []messages.Message{unread}, Unread: 1}}},
		{"archive", pageData{Tab: "3", Box: &messages.ReadModel{Unread: 1}}},
		{"notes", pageData{Tab: "4", Box: &messages.ReadModel{Unread: 1}}},
		{"notes_saved", pageData{Tab: "4", Notes: "farm 12|-3", Box: &messages.ReadModel{Unread: 1}}},
	} {
		t.Run(c.golden, func(t *testing.T) {
			d := c.d
			d.WorldID, d.Username, d.Village, d.PlayerID, d.Plus = golden.WorldID, golden.Username, v, player, true
			ctx := layout.WithChrome(t.Context(), layout.Chrome{Unread: layout.Unread{Messages: true}, Plus: true, PlayerID: golden.PlayerID, Hour: golden.Noon()})
			var out bytes.Buffer
			if err := page(d).Render(ctx, &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, "testdata/php/"+c.golden+".html", out.String())
		})
	}
}
