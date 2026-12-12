package send_message

import (
	"html"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// WelcomeSubject is WEL_TOPIC of GameEngine/Lang/en.php.
const WelcomeSubject = "Useful tips & information"

// DefaultProtectionHours stands in for the legacy PROTECTION setting (a
// per-server value in hours of beginner's protection) until the port has
// one.
const DefaultProtectionHours = 72

// Welcome is what GameEngine/Admin/welcome.tpl fills in.
type Welcome struct {
	Username        string    // %USER%
	ServerName      string    // %SERVER_NAME%
	Started         time.Time // COMMENCE: %START% and %TIME%
	Players         int       // %PLAYERS%
	Alliances       int       // %ALLI%
	ProtectionHours int       // %PROTECTION%
}

// WelcomeMessageID is the stream of a player's welcome message: one per
// player, so sending it twice is refused.
func WelcomeMessageID(playerID uuid.UUID) uuid.UUID {
	return uuid.NewSHA1(playerID, []byte("welcome"))
}

// WelcomeMessage is the body of the welcome message (Message::sendWelcome):
// GameEngine/Admin/welcome.tpl with its placeholders filled in. It is HTML,
// written by the server, and shown as such; the username and the world's
// name are escaped into it, since the page renders the body raw.
func WelcomeMessage(w Welcome) string {
	return strings.NewReplacer(
		"%USER%", html.EscapeString(w.Username),
		"%START%", w.Started.Format("06.01.02"),
		"%TIME%", w.Started.Format("15:04"),
		"%PLAYERS%", strconv.Itoa(w.Players),
		"%ALLI%", strconv.Itoa(w.Alliances),
		"%SERVER_NAME%", html.EscapeString(w.ServerName),
		"%PROTECTION%", strconv.Itoa(w.ProtectionHours),
	).Replace(welcomeTemplate)
}

// welcomeTemplate is GameEngine/Admin/welcome.tpl; its links point at what
// the port has (the guide), the rest stays as text.
const welcomeTemplate = `Hello %USER%,

Thank you for registering on our server.
Since the %START% at %TIME% Romans, Gauls and Teutons attack each other on this game world. Right now, %PLAYERS% players in %ALLI% Alliances are fighting for supremacy. To not get lost in this devastating battle, you should look for allies even though you are <b>protected by beginner's protection for %PROTECTION% hours</b>.

The taskmaster will help you on your way to establishing your empire with advice, deed and resources (after a few tasks such as finding out the exact duration of your beginner's protection). You can find him on the right side of your village. After successfully completing all of his tasks you will be on your own again.

<ul style="margin-top:0;margin-bottom:0;"><li>You have to heed the game rules</li><li>Information concerning troops and buildings can be found in the <a href="/guide">instructions</a></li><li>Problems? Check the Travian Answers first!</li><li>No solution? Try asking in the Forum</li><li>Tried everything to no avail? Write an answer to this message to contact the Support</li></ul>

<b>Travian game worlds run for roughly 11 months.</b>
When you delete your account or a game world ends you can move remaining gold to another account, if applicable. The details will be explained to you in an e-mail.

<b>After about 9 month</b> brave battles, trading and forging confederacies, you will be given the chance to match against the <b>legendary tribe of the Natars</b> and by chance perhaps even steal their secret granting infinite power....

Regards, %SERVER_NAME%`
