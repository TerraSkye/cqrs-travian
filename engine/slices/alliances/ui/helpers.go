// Package ui renders the alliances read model with the markup of the
// legacy Templates/Alliance/*.tpl and the Embassy's Templates/Build/18.tpl.
package ui

import (
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/support"
	"strconv"
	"strings"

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
func lines(s string) []string { return strings.Split(s, "\n") }

// allianceURL is the overview of an alliance (allianz.php?aid=).
func allianceURL(worldPath string, id uuid.UUID) string {
	return worldPath + "/allianz?aid=" + id.String()
}

// playerLabel is how a member is shown; the legacy linked spieler.php,
// which has no page yet.
func playerLabel(m alliances.Member) string { return m.Username }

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
