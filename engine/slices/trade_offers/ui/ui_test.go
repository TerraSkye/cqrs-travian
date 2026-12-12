package ui

import (
	"bytes"
	"cqrs-travian/engine/slices/trade_offers"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestOffersListsAcceptableAndBlockedOffers(t *testing.T) {
	ok := trade_offers.Listing{
		Offer:         trade_offers.Offer{OfferID: uuid.New(), Village: "Ann's", TileID: 42, Player: "ann", Offered: 0, OfferedAmount: 600, Wanted: 1, WantedAmount: 500},
		TravelSeconds: 1800, MerchantsNeeded: 1,
	}
	blocked := trade_offers.Listing{
		Offer:         trade_offers.Offer{OfferID: uuid.New(), Village: "Bob's", TileID: 7, Player: "bob", Offered: 3, OfferedAmount: 1000, Wanted: 2, WantedAmount: 600},
		TravelSeconds: 9000, MerchantsNeeded: 2, Status: trade_offers.NotEnoughMerchants,
	}
	var out bytes.Buffer
	if err := Offers("/w", 20, []trade_offers.Listing{ok, blocked}, "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<table id="range"`,
		`Offers at the marketplace`,
		`<td>Offered<br>to me</td>`,
		`<img src="/assets/img/x.gif" class="r1" alt="Wood" title="Lumber">`,
		`600`,
		`<td class="pla" title="Ann&#39;s"><a href="/w/karte?d=42&amp;c=a0">ann</a></td>`,
		`<td class="dur">0:30:00</td>`,
		`action="/w/build/accept-offer"`,
		`<input type="hidden" name="offer" value="` + ok.OfferID.String() + `">`,
		`<a class="build" href="#" onclick="this.closest('form').submit(); return false;">Accept offer</a>`,
		`<td class="act none">Not Enough Merchant</td>`,
		`<td class="dur">2:30:00</td>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
	if strings.Contains(html, `value="`+blocked.OfferID.String()+`"`) {
		t.Error("a blocked offer has an accept form")
	}

	out.Reset()
	if err := Offers("/w", 20, nil, "Not enough resources").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if html := out.String(); !strings.Contains(html, `<td class="none" colspan="5">No offers at the marketplace</td>`) || !strings.Contains(html, `<p class="error2">Not enough resources</p>`) {
		t.Errorf("empty list:\n%s", html)
	}
}

func TestOfferFormAndOwnOffers(t *testing.T) {
	own := []trade_offers.Offer{
		{OfferID: uuid.New(), Offered: 0, OfferedAmount: 600, Wanted: 1, WantedAmount: 500, MerchantCount: 2},
		{OfferID: uuid.New(), Offered: 2, OfferedAmount: 100, Wanted: 3, WantedAmount: 200, MerchantCount: 1, MaxHours: 3, AllianceOnly: true},
	}
	var out bytes.Buffer
	if err := OfferForm("/w", 20, Merchants{Available: 1, Total: 3, InAlliance: true}, own, "Invalid offer").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`action="/w/build/create-offer"`,
		`<input type="hidden" name="id" value="20">`,
		`<table id="sell"`,
		`<th>Offering</th>`,
		`name="m1"`, `name="rid1"`, `name="d1"`, `name="d2"`, `name="m2"`, `name="rid2"`,
		`<option value="2" selected="selected">Clay</option>`,
		`name="ally" value="1"> own alliance only`,
		`<p class="error2">Invalid offer</p>`,
		`<p>Merchants: 1/3</p>`,
		`<a class="build" href="#" onclick="this.closest('form').submit(); return false;">ok</a>`,
		`<table id="sell_overview"`,
		`<th colspan="7">Own offers</th>`,
		`action="/w/build/delete-offer"`,
		`<input type="hidden" name="offer" value="` + own[0].OfferID.String() + `">`,
		`<img class="del" src="/assets/img/x.gif" alt="Delete" title="Delete">`,
		`<td class="ratio">0.8</td>`,
		`<td class="ratio">2.0</td>`,
		`<td class="tra">2</td>`,
		`<td class="al">No</td>`,
		`<td class="al">Yes</td>`,
		`<td class="dur">All</td>`,
		`<td class="dur">3 hrs.</td>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}

	out.Reset()
	if err := OfferForm("/w", 20, Merchants{Available: 2, Total: 2}, nil, "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if html := out.String(); strings.Contains(html, "own alliance only") || strings.Contains(html, "sell_overview") || strings.Contains(html, "error2") {
		t.Errorf("without alliance and offers:\n%s", html)
	}
}

func TestMenuMarksTheTab(t *testing.T) {
	var out bytes.Buffer
	if err := Menu("/w", 20, TabBuy).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<div id="textmenu">`,
		`<a href="/w/build?id=20">Send Resources</a>`,
		`<a href="/w/build?id=20&amp;t=1" class="selected">Buy</a>`,
		`<a href="/w/build?id=20&amp;t=2">Offer</a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
}
