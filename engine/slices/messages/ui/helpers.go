// Package ui renders a player's message boxes as Templates/Message/*.tpl
// did: the menu, the inbox and sent lists (ten a page, with the delete
// form), one message, and the write form. A screen composes them into the
// nachrichten page.
package ui

import (
	"cqrs-travian/engine/slices/messages"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/engine/support"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// PageSize is how many messages a list shows (inbox.tpl: $s to $s+10).
const PageSize = 10

// Listing is one box as the page lists it: the whole box, newest first as
// the read model gives it, the page offset (?s=) and the order (?o=1 for
// oldest first).
type Listing struct {
	Messages []messages.Message
	Offset   int
	Asc      bool
	Tick     int64 // the current tick, to date the messages by
	// Plus adds the inbox's Archive button and select-all box
	// (inbox.tpl, with a running Plus account).
	Plus bool
}

// page is the slice of the box on this page, in the chosen order.
func (l Listing) page() []messages.Message {
	list := l.Messages
	if l.Asc {
		list = make([]messages.Message, len(l.Messages))
		for i, m := range l.Messages {
			list[len(list)-1-i] = m
		}
	}
	if l.Offset >= len(list) || l.Offset < 0 {
		return nil
	}
	end := min(l.Offset+PageSize, len(list))
	return list[l.Offset:end]
}

// prev and next are the offsets of the neighbouring pages, or -1.
func (l Listing) prev() int {
	if l.Offset <= 0 {
		return -1
	}
	return max(l.Offset-PageSize, 0)
}

func (l Listing) next() int {
	if l.Offset+PageSize >= len(l.Messages) {
		return -1
	}
	return l.Offset + PageSize
}

// listHref builds the list's URL for an offset in the current order.
func (l Listing) listHref(worldPath, tab string, offset int) string {
	q := "s=" + strconv.Itoa(offset)
	if tab != "" {
		q = "t=" + tab + "&" + q
	}
	if l.Asc {
		q += "&o=1"
	}
	return worldPath + "/nachrichten?" + q
}

// orderHref toggles the order, as the "Sent" column header did (?o=1).
func (l Listing) orderHref(worldPath, tab string) string {
	q := ""
	if tab != "" {
		q = "t=" + tab + "&"
	}
	if l.Asc {
		return worldPath + "/nachrichten?" + q + "o=0"
	}
	return worldPath + "/nachrichten?" + q + "o=1"
}

// WriteForm is what the write form shows.
type WriteForm struct {
	Recipient string
	Subject   string
	Body      string
	Error     string
	// Circular is whether the writer may address the whole alliance with
	// the CircularRecipient (changepos.tpl:75-76, opt7).
	Circular bool
}

// CircularRecipient is the recipient name that sends an alliance circular:
// one copy to every member (massmessage.php).
const CircularRecipient = "[ally]"

var reSubject = regexp.MustCompile(`(?i)re([0-9]+)`)

// Reply prefills the form for an answer to m, as write.tpl did from the
// quoted message: "re1:" before the subject (or the number raised), and
// the original under a line, after "Reply: <sender>".
func Reply(m messages.Message) WriteForm {
	subject := m.Subject
	if loc := reSubject.FindStringSubmatchIndex(subject); loc != nil {
		n, _ := strconv.Atoi(subject[loc[2]:loc[3]])
		subject = subject[:loc[0]] + "re" + strconv.Itoa(n+1) + subject[loc[1]:]
	} else {
		subject = "re1:" + subject
	}
	if r := []rune(subject); len(r) > send_message.MaxSubjectLength {
		subject = string(r[:send_message.MaxSubjectLength])
	}
	return WriteForm{
		Recipient: m.SenderName,
		Subject:   subject,
		Body:      " \n\n_________________________\nReply: " + m.SenderName + "\n\n" + m.Body,
	}
}

// lines splits a player's message body for rendering with line breaks
// (nl2br); the system's bodies are HTML and are rendered as they are.
func lines(body string) []string {
	return strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
}

// sentAt is when a message sent at tick was sent, as the original's
// procMtime: "today 05:50:58"; current is the tick now.
func sentAt(tick, current int64) (day, clock string) {
	now := time.Now()
	return support.MessageTime(support.TickTime(tick, current, now), now)
}

func sentAtText(tick, current int64) string {
	day, clock := sentAt(tick, current)
	return day + " " + clock
}

func name(i int) string { return "n" + strconv.Itoa(i+1) }
