// Package ui renders the Marketplace's trade offer tabs as the original
// templates did: the tab menu (Templates/Build/17_menu.tpl), the "Buy"
// list of other villages' offers (17_1.tpl) and the "Offer" form with the
// village's own offers (17_2.tpl).
package ui

import (
	"cqrs-travian/engine/slices/trade_offers"
	"strconv"
)

// The Marketplace's tabs (17_menu.tpl; build.php?id=<slot>&t=<tab>).
const (
	TabSend  = 0 // the send form, build.php?id=<slot> without t
	TabBuy   = 1
	TabOffer = 2
)

// Merchants is the Marketplace's merchant count the "Offer" tab shows
// (17_2.tpl:62) and whether the player may restrict an offer to an
// alliance (17_2.tpl:39-42).
type Merchants struct {
	Available  int
	Total      int
	InAlliance bool
}

func itoa(n int) string { return strconv.Itoa(n) }

func i64toa(n int64) string { return strconv.FormatInt(n, 10) }

// formatDuration is Generator::getTimeFormat: h:mm:ss.
func formatDuration(seconds int) string {
	h, m, s := seconds/3600, seconds%3600/60, seconds%60
	return strconv.Itoa(h) + ":" + pad(m) + ":" + pad(s)
}

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// ratio is the offer's wanted/offered to one decimal (17_2.tpl:90-91).
func ratio(o trade_offers.Offer) string {
	return strconv.FormatFloat(o.Ratio(), 'f', 1, 64)
}

// maxTime is the offer's maximum transport time column (17_2.tpl:111-119).
func maxTime(o trade_offers.Offer) string {
	if o.MaxHours == 0 {
		return "All"
	}
	return itoa(o.MaxHours) + " hrs."
}

func yesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

// resourceAlt is the icon's alt text (17_1.tpl:88-91).
func resourceAlt(index int) string {
	switch index {
	case 0:
		return "Wood"
	case 1:
		return "Clay"
	case 2:
		return "Iron"
	case 3:
		return "Crop"
	}
	return ""
}

// tabURL is the Marketplace page of a tab: build.php?id=<slot>&t=<tab>.
func tabURL(worldPath string, slot, tab int) string {
	url := worldPath + "/build?id=" + itoa(slot)
	if tab != TabSend {
		url += "&t=" + itoa(tab)
	}
	return url
}

// OffersPerPage is how many offers the Buy tab lists on a page.
const OffersPerPage = 40

// page is the offers from the from'th on, at most OffersPerPage; from is
// clamped to the list.
func page(offers []trade_offers.Listing, from int) []trade_offers.Listing {
	from = min(max(from, 0), len(offers))
	return offers[from:min(from+OffersPerPage, len(offers))]
}

// pageURL is the Buy tab from the from'th offer on.
func pageURL(worldPath string, slot, from int) string {
	return tabURL(worldPath, slot, 1) + "&u=" + strconv.Itoa(max(from, 0))
}
