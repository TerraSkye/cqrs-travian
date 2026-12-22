package ui

import (
	"html"
	"regexp"
	"strconv"
	"strings"

	"cqrs-travian/engine/support"
)

// Smilies are the toolbar's smilies, in its order: the code a player
// types (or the toolbar inserts) and the sprite's class
// (Templates/Message/write.tpl, GameEngine/BBCode.php).
var Smilies = []struct{ Code, Class string }{
	{"*aha*", "aha"}, {"*angry*", "angry"}, {"*cool*", "cool"}, {"*cry*", "cry"}, {"*cute*", "cute"},
	{"*depressed*", "depressed"}, {"*eek*", "eek"}, {"*ehem*", "ehem"}, {"*emotional*", "emotional"},
	{":D", "grin"}, {":)", "happy"}, {"*hit*", "hit"}, {"*hmm*", "hmm"}, {"*hmpf*", "hmpf"}, {"*hrhr*", "hrhr"},
	{"*huh*", "huh"}, {"*lazy*", "lazy"}, {"*love*", "love"}, {"*nocomment*", "nocomment"},
	{"*noemotion*", "noemotion"}, {"*notamused*", "notamused"}, {"*pout*", "pout"}, {"*redface*", "redface"},
	{"*rolleyes*", "rolleyes"}, {":(", "sad"}, {"*shy*", "shy"}, {"*smile*", "smile"}, {"*tongue*", "tongue"},
	{"*veryangry*", "veryangry"}, {"*veryhappy*", "veryhappy"}, {";)", "wink"},
}

// ToolbarResources are the toolbar's resource buttons: the tag each
// inserts ([l], [cl], [i], [c]) and the resource it stands for.
var ToolbarResources = []struct{ Tag, Class, Name string }{
	{"l", "r1", "Lumber"}, {"cl", "r2", "Clay"}, {"i", "r3", "Iron"}, {"c", "r4", "Crop"},
}

// ToolbarUnits are the units of the toolbar's troop window, u1..u50.
const ToolbarUnits = 50

var (
	bbPairs = map[string]*regexp.Regexp{
		"b": regexp.MustCompile(`(?is)\[b\](.*?)\[/b\]`),
		"i": regexp.MustCompile(`(?is)\[i\](.*?)\[/i\]`),
		"u": regexp.MustCompile(`(?is)\[u\](.*?)\[/u\]`),
	}
	bbUnit = regexp.MustCompile(`^\[tid(\d{1,2})\]$`)
	// The tags that name a player, alliance, report or coordinates: the
	// legacy looked their ids up; here their text stays, unlinked.
	bbNamed = regexp.MustCompile(`(?is)\[(player|alliance|report|coor)\d{0,20}\](.*?)\[/(?:player|alliance|report|coor)\d{0,20}\]`)
)

// resourceTags are the single tags of a resource: the ones the toolbar
// inserts and the long ones GameEngine/BBCode.php knew.
var resourceTags = map[string]int{
	"l": 0, "lumber": 0, "cl": 1, "clay": 1, "i": 2, "iron": 2, "c": 3, "crop": 3,
}

// BBCode renders a player's message body as GameEngine/BBCode.php did,
// after nl2br: [b] [i] [u], the units ([tid1] … [tid50], [hero]), the
// resources and the smilies as their images, the rest as text. The result
// is HTML, safe to render raw: the tags are found in the text as written
// and swapped for placeholders, the text is escaped, and only then are
// the placeholders made markup, so nothing the player wrote becomes HTML
// (and an escape like &amp;) never reads as a smiley).
func BBCode(body string) string {
	s := strings.ReplaceAll(strings.ReplaceAll(body, "\x00", ""), "\r\n", "\n")
	var marks []string
	mark := func(markup string) string {
		marks = append(marks, markup)
		return "\x00" + strconv.Itoa(len(marks)-1) + "\x00"
	}
	s = bbNamed.ReplaceAllString(s, "$2")
	// Pairs first, each tag on its own (nested ones too: [b][i]x[/i][/b]),
	// so that a lone [i] left over is the toolbar's iron.
	for _, tag := range []string{"b", "u", "i"} {
		s = bbPairs[tag].ReplaceAllStringFunc(s, func(m string) string {
			return mark("<"+tag+">") + bbPairs[tag].FindStringSubmatch(m)[1] + mark("</"+tag+">")
		})
	}
	s = bbSingle.ReplaceAllStringFunc(s, func(m string) string {
		if u := bbUnit.FindStringSubmatch(m); u != nil {
			n, _ := strconv.Atoi(u[1])
			if n < 1 || n > ToolbarUnits {
				return m
			}
			return mark(unitImage("u"+strconv.Itoa(n), unitName(n)))
		}
		if m == "[hero]" {
			return mark(unitImage("uhero", "Hero"))
		}
		if r, ok := resourceTags[strings.Trim(m, "[]")]; ok {
			res := ToolbarResources[r]
			return mark(`<img src="/assets/img/x.gif" class="` + res.Class + `" title="` + res.Name + `" alt="` + res.Name + `">`)
		}
		if m == "[message]" || m == "[/message]" {
			return "" // the legacy's quoting markers, stripped
		}
		code := html.EscapeString(m)
		return mark(`<img class="smiley ` + smileyClass[m] + `" src="/assets/img/x.gif" alt="` + code + `" title="` + code + `">`)
	})
	s = html.EscapeString(s)
	s = bbMark.ReplaceAllStringFunc(s, func(m string) string {
		n, _ := strconv.Atoi(strings.Trim(m, "\x00"))
		return marks[n]
	})
	return strings.ReplaceAll(s, "\n", "<br />\n")
}

var (
	bbMark      = regexp.MustCompile("\x00\\d+\x00")
	smileyClass = map[string]string{}
	// bbSingle is every tag that stands alone: units, the hero, the
	// resources, the smilies and the [message] markers.
	bbSingle = func() *regexp.Regexp {
		alts := []string{`\[tid\d{1,2}\]`, `\[hero\]`, `\[(?:l|cl|i|c|lumber|clay|iron|crop)\]`, `\[/?message\]`}
		for _, sm := range Smilies {
			smileyClass[sm.Code] = sm.Class
			alts = append(alts, regexp.QuoteMeta(sm.Code))
		}
		return regexp.MustCompile(strings.Join(alts, "|"))
	}()
)

func unitImage(class, name string) string {
	return `<img class="unit ` + class + `" src="/assets/img/x.gif" title="` + name + `" alt="` + name + `">`
}

// toolbarTags are the toolbar's pair buttons. The player, coordinates
// and report buttons insert tags whose text stays unlinked (bbNamed).
var toolbarTags = []struct{ Tag, Title, Class string }{
	{"b", "bold", "bbBold"}, {"i", "italic", "bbItalic"}, {"u", "underline", "bbUnderscore"},
	{"alliance0", "alliance", "bbAlliance"}, {"player0", "player", "bbPlayer"},
	{"coor0", "coordinates", "bbCoordinate"}, {"report0", "report", "bbReport"},
}

// toolbarUnits are the troop window's units: u1..u50, then the hero.
func toolbarUnits() []struct{ Tag, Class, Name string } {
	var out []struct{ Tag, Class, Name string }
	for n := 1; n <= ToolbarUnits; n++ {
		out = append(out, struct{ Tag, Class, Name string }{"tid" + strconv.Itoa(n), "u" + strconv.Itoa(n), unitName(n)})
	}
	return append(out, struct{ Tag, Class, Name string }{"hero", "uhero", "Hero"})
}

// natarNames are the legacy's u41..u50 (Lang/en.php U41 … U50). The
// port's Natar troops are numbered differently, so the toolbar and
// [tid41] … [tid50] take their names from here.
var natarNames = []string{"Pikeman", "Thorned Warrior", "Guardsman", "Birds Of Prey", "Axerider",
	"Natarian Knight", "War Elephant", "Ballista", "Natarian Emperor", "Settler"}

// unitName is the name of the legacy unit u<n>, 1..50.
func unitName(n int) string {
	if n > 40 {
		return natarNames[n-41]
	}
	return support.TroopType(n).Name()
}
