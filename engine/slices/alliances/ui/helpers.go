// Package ui renders the alliances read model with the markup of the
// legacy Templates/Alliance/*.tpl and the Embassy's Templates/Build/18.tpl.
package ui

import (
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/player_medals"
	medalui "cqrs-travian/engine/slices/player_medals/ui"
	"cqrs-travian/engine/support"
	"html"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Tabs of alli_menu.tpl, as allianz.php?s= numbers them.
const (
	TabOverview = "1"
	TabAttacks  = "3"
	TabNews     = "4"
	TabOptions  = "5"
)

// Options of option.tpl, as the o= form value numbers them (allianz.php:220-283).
const (
	OptionAssign      = "1"
	OptionKick        = "2"
	OptionDescription = "3"
	OptionInvite      = "4"
	OptionDiplomacy   = "6"
	OptionQuit        = "11"
	OptionChangeName  = "100"
	OptionCancelOffer = "101"
	OptionDenyOffer   = "102"
	OptionAcceptOffer = "103"
	OptionEndRelation = "104"
)

// AttackRow is one line of the attacks tab (attacks.tpl:103-115).
type AttackRow struct {
	ReportID      uuid.UUID
	Title         string
	Player        string // the member involved
	OtherAlliance string
	Tick          int64
	Defending     bool
}

// Values are the form values to show again after an error, like the
// legacy $form->getValue.
type Values map[string]string

func (v Values) Get(key string) string { return v[key] }

func itoa(i int) string     { return strconv.Itoa(i) }
func i64toa(i int64) string { return strconv.FormatInt(i, 10) }

// nl2br splits text on newlines for the description cells
// (overview.tpl:110,116 used nl2br).

// allianceURL is the overview of an alliance (allianz.php?aid=).
func allianceURL(worldPath string, id uuid.UUID) string {
	return worldPath + "/allianz?aid=" + id.String()
}

// onlineStatus is the image class and label of overview.tpl's online
// column for a status 1-5; anything else is inactive.
func onlineStatus(status int) (class, label string) {
	labels := map[int]string{1: "Now online", 2: "Offline", 3: "Last 3 days", 4: "Last 7 days"}
	if l, ok := labels[status]; ok {
		return "online" + strconv.Itoa(status), l
	}
	return "online5", "inactive"
}

// profileURL is a player's profile (spieler.php?uid=).
func profileURL(worldPath string, id uuid.UUID) string {
	return worldPath + "/spieler?uid=" + id.String()
}

// at is when tick was, as news.tpl showed it with procMtime: "today
// 05:50:58", counted back from current, the tick now.
func at(tick, current int64) string {
	now := time.Now()
	day, clock := support.MessageTime(support.TickTime(tick, current, now), now)
	return day + " " + clock
}

// atMinute is at to the minute, as attacks.tpl showed it ("today 05:50").
func atMinute(tick, current int64) string {
	now := time.Now()
	t := support.TickTime(tick, current, now)
	day, _ := support.MessageTime(t, now)
	return day + " " + t.In(now.Location()).Format("15:04")
}

// titled are the members with a position, for the details column
// (overview.tpl:76-97 skipped members without a rank).
func titled(a *alliances.Alliance) []alliances.Member {
	var out []alliances.Member
	for _, m := range a.Members {
		if m.Title != "" {
			out = append(out, m)
		}
	}
	return out
}

// optionRows are the option.tpl radio rows the player's permissions
// allow, in the template's order (option.tpl:17-79; the forum link,
// opt5, is left out with the forum).
func optionRows(perms support.AlliancePermissions) []struct{ Value, Label string } {
	var rows []struct{ Value, Label string }
	add := func(ok bool, value, label string) {
		if ok {
			rows = append(rows, struct{ Value, Label string }{value, label})
		}
	}
	add(perms.Has(support.PermAssignPositions), OptionAssign, "Assign to position")
	add(perms.Has(support.PermEditDescription), OptionChangeName, "Change name")
	add(perms.Has(support.PermKick), OptionKick, "Kick player")
	add(perms.Has(support.PermEditDescription), OptionDescription, "Change alliance description")
	add(perms.Has(support.PermDiplomacy), OptionDiplomacy, "Alliance diplomacy")
	add(perms.Has(support.PermInvite), OptionInvite, "Invite a player into the alliance")
	add(true, OptionQuit, "Quit alliance")
	return rows
}

// permissionRows are the changepos.tpl checkboxes.
func permissionRows() []struct {
	Name  string
	Bit   support.AlliancePermissions
	Label string
} {
	var rows []struct {
		Name  string
		Bit   support.AlliancePermissions
		Label string
	}
	for _, p := range support.AlliancePermissionLabels {
		rows = append(rows, struct {
			Name  string
			Bit   support.AlliancePermissions
			Label string
		}{"e" + strconv.Itoa(p.Option), p.Bit, p.Label})
	}
	return rows
}

// PermissionsFromForm reads the e1..e7 checkboxes back into a bitmask.
func PermissionsFromForm(get func(string) string) support.AlliancePermissions {
	var perms support.AlliancePermissions
	for _, p := range support.AlliancePermissionLabels {
		if get("e"+strconv.Itoa(p.Option)) == "1" {
			perms |= p.Bit
		}
	}
	return perms
}

// profileTexts are the overview's notice and description as printed
// (Alliance/overview.tpl, medal.php): escaped with their line breaks;
// the first [war], [ally], [nap] and [diplomatie] in either (the notice
// first) replaced by the alliance's relations of that kind, each the
// other's tag linked, "-" without any; then the medals' [#id] images.
func profileTexts(worldPath string, a *alliances.Alliance, medals []player_medals.Medal) (string, string) {
	notice, description := medalui.Lines(a.Notice), medalui.Lines(a.Description)
	war, ally, nap := relations(worldPath, a, support.DiplomacyWar), relations(worldPath, a, support.DiplomacyAlly), relations(worldPath, a, support.DiplomacyNAP)
	for _, tag := range []struct{ code, text string }{
		{"[war]", "At war with<br>" + war},
		{"[ally]", "Confederacies<br>" + ally},
		{"[nap]", "NAPs<br>" + nap},
		{"[diplomatie]", "Confederacies<br>" + ally + "<br>NAPs<br>" + nap + "<br>At war with<br>" + war},
	} {
		if strings.Contains(notice, tag.code) {
			notice = strings.Replace(notice, tag.code, tag.text, 1)
		} else {
			description = strings.Replace(description, tag.code, tag.text, 1)
		}
	}
	return medalui.Replace(notice, description, medals, true)
}

// relations lists the alliances related to a by kind, each linked with
// a line break after (getAllianceDipProfile; "-<br>" without any). The
// accepted ones, and for war also the declarations a made itself that
// are not accepted yet (getAllianceWar's WHERE groups its AND/OR so).
func relations(worldPath string, a *alliances.Alliance, kind support.DiplomacyType) string {
	var b strings.Builder
	for _, r := range a.Diplomacy {
		if r.Type != kind {
			continue
		}
		if r.Status != support.DiplomacyAccepted && (kind != support.DiplomacyWar || r.ProposerID != a.AllianceID || r.Status != support.DiplomacyOffered) {
			continue
		}
		other := r.OtherID(a.AllianceID)
		b.WriteString(`<a href="` + html.EscapeString(allianceURL(worldPath, other)) + `">` + html.EscapeString(r.OtherTag(a.AllianceID)) + "</a><br> ")
	}
	if b.Len() == 0 {
		return "-<br>"
	}
	return b.String()
}
