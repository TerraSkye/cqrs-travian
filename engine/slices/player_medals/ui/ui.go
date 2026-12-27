// Package ui renders the weekly medals: their titles on the description
// forms' medal tables (Profile/profile.tpl, Alliance/allidesc.tpl) and
// the images their [#id] BB codes turn into in the descriptions
// (Profile/medal.php, Alliance/medal.php).
package ui

import (
	"html"
	"strconv"
	"strings"

	"cqrs-travian/engine/slices/player_medals"
)

// Title is a medal's category on a description form's medal table;
// alliance picks allidesc.tpl's wording.
func Title(m player_medals.Medal, alliance bool) string {
	switch m.Category {
	case 1:
		return "Attacker of the Week"
	case 2:
		return "Defender of the Week"
	case 4:
		return "Robber of the week"
	case 5:
		if alliance {
			return "Top 10 of both attackers and defenders"
		}
		return "Top 10 of both Attackers and Defenders"
	case 6:
		return "Top 3 of Attackers of week " + m.Points + " in a row"
	case 7:
		return "Top 3 of Defenders of week " + m.Points + " in a row"
	case 9:
		return "Top 3 of Robbers of week " + m.Points + " in a row"
	case 12:
		return "Top 10 of Attackers of week " + m.Points + " in a row"
	case 13:
		return "Top 10 of Defenders of week " + m.Points + " in a row"
	case 15:
		return "Top 10 of Robbers of week " + m.Points + " in a row"
	}
	return "Bonus"
}

// Image is the image a medal's [#id] turns into, with its description on
// hover: category, week, rank and points for a placing, the ribbon's text
// and week for a bonus.
func Image(m player_medals.Medal, alliance bool) string {
	week := strconv.Itoa(m.Week)
	var desc string
	switch m.Category {
	case 1, 2, 4:
		title, word := map[int]string{1: "Attackers of the Week", 2: "Defenders of the Week", 4: "Robbers of the week"}[m.Category], "Points"
		if m.Category == 4 {
			word = "Resources"
		}
		desc = "<table><tr><td>Category:</td><td>" + title + "</td></tr><tr><td>Week:</td><td>" + week +
			"</td></tr><tr><td>Rank:</td><td>" + strconv.Itoa(m.Place) + "</td></tr><tr><td>" + word + ":</td><td>" + html.EscapeString(m.Points) + "</td></tr></table>"
	default:
		desc = "<table><tr><td>" + bonus(m, alliance) + "<br /><br />Received in week: " + week + "</td></tr></table>"
	}
	return `<img src="/assets/gpack/travian_default/img/t/` + m.Img + `.jpg" border="0" onmouseout="med_closeDescription()" onmousemove="med_mouseMoveHandler(arguments[0],'` + desc + `')">`
}

// bonus is a bonus ribbon's description.
func bonus(m player_medals.Medal, alliance bool) string {
	if alliance && m.Category == 5 {
		return "Receiving this medal shows that your alliance was in the top 3 of both attacckers and defenders of the week."
	}
	what := map[int]string{6: "top 3 Attackers", 7: "top 3 Defenders", 9: "top 3 Robbers", 12: "top 10 Attackers", 13: "top 10 Defenders", 15: "top 10 Robbers"}[m.Category]
	switch m.Category {
	case 5:
		return "Receiving this medal shows that you where in the top 10 of both Attackers and Defenders of the week."
	case 6, 7:
		return "Receiving this medal shows that you were in the " + what + " of the week " + m.Points + " in a row"
	}
	return "Receiving this medal shows that you were in the " + what + " of the week " + m.Points + " in a row."
}

// Descriptions are two descriptions as printed: escaped, the line
// breaks as <br />, each medal's first [#id] in either (first before
// second) replaced by its image, newest medal first, as medal.php ran
// over the two joined.
func Descriptions(first, second string, medals []player_medals.Medal, alliance bool) (string, string) {
	return Replace(Lines(first), Lines(second), medals, alliance)
}

// Replace puts the medals' images in two descriptions already printed
// (Lines): each medal's first [#id], first before second.
func Replace(first, second string, medals []player_medals.Medal, alliance bool) (string, string) {
	for _, m := range medals {
		tag := "[#" + strconv.Itoa(m.ID) + "]"
		if strings.Contains(first, tag) {
			first = strings.Replace(first, tag, Image(m, alliance), 1)
		} else {
			second = strings.Replace(second, tag, Image(m, alliance), 1)
		}
	}
	return first, second
}

// Lines is a description escaped, with its line breaks (nl2br).
func Lines(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(html.EscapeString(text), "\n", "<br />\n")
}
