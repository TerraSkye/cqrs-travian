// Package ui renders the Marketplace's send page (Templates/Build/17.tpl):
// the form, the check that confirms the target before the merchants leave,
// and the merchants coming, on their way and returning.
package ui

import (
	"strconv"
	"time"

	"cqrs-travian/engine/support"

	"github.com/google/uuid"
)

// Market is what the village's Marketplace has: the merchants at home, all
// of them, and what one carries.
type Market struct {
	Available int
	Total     int
	Carry     int64
}

// Form is the send form as the player filled it in: the amounts, the
// target by name or coordinates, and the error of the last check. With
// Target set the page is the check (ft=check passed): the target confirmed,
// the amounts fixed, sent with OK (ft=mk1).
type Form struct {
	R       [4]string
	DName   string
	X, Y    string
	Error   string
	Target  *Target
	Amounts support.Resources
}

// Target is the village the merchants would go to.
type Target struct {
	TileID     int
	Village    string
	X, Y       int
	PlayerID   uuid.UUID
	PlayerName string
	Seconds    int // the merchants' travel time
	Merchants  int // how many the amounts take
}

// Trader is one party of merchants, as the lists below the form show it:
// the other village and its player, when they arrive and what they carry.
type Trader struct {
	PlayerID   uuid.UUID
	PlayerName string
	TileID     int
	Village    string
	Seconds    int
	Resources  support.Resources
}

// Traders are the village's merchants on the move: coming to it, its own on
// their way out and its own on their way back.
type Traders struct {
	Coming    []Trader
	OnTheWay  []Trader
	Returning []Trader
}

// Timers numbers the countdown spans of the page.
type Timers interface{ Next() string }

// Errors the check gives, in the order 17.tpl tried them.
const (
	ErrNoTarget      = "No Coordinates selected"
	ErrSameVillage   = "You cannot send resources to the same village"
	ErrNoResources   = "Resources not selected."
	ErrNoCoordinates = "Enter coordinates or village name."
	ErrTooFew        = "Too few merchants."
)

// MerchantsFor is how many merchants carry amounts (17.tpl:
// ceil((sum - 0.1) / maxcarry)).
func MerchantsFor(amounts support.Resources, carry int64) int {
	var sum int64
	for _, a := range amounts {
		sum += a
	}
	if carry <= 0 || sum <= 0 {
		return 0
	}
	return int((sum + carry - 1) / carry)
}

var resourceNames = [4]string{"Lumber", "Clay", "Iron", "Crop"}

func itoa(i int) string     { return strconv.Itoa(i) }
func i64toa(i int64) string { return strconv.FormatInt(i, 10) }

func duration(seconds int) string {
	h, m, s := seconds/3600, seconds%3600/60, seconds%60
	return strconv.Itoa(h) + ":" + pad(m) + ":" + pad(s)
}

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// at is the clock time seconds from now (procMtime's time; "on <date>"
// precedes it when that is not today).
func at(seconds int) string {
	when := time.Now().Add(time.Duration(seconds) * time.Second)
	if when.Format("20060102") != time.Now().Format("20060102") {
		return "on " + when.Format("01/02/06") + " at " + when.Format("15:04:05")
	}
	return "at " + when.Format("15:04:05")
}

func profile(worldPath string, id uuid.UUID) string {
	return worldPath + "/spieler?uid=" + id.String()
}

func mapLink(worldPath string, tile int) string {
	return worldPath + "/karte?d=" + strconv.Itoa(tile) + "&c=a0"
}
