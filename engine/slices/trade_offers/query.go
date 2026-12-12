package trade_offers

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"sort"

	"github.com/google/uuid"
)

// Viewer is the village looking at the Marketplace, as its page knows it
// from the village read model: what it can pay with, which merchants it
// has, and where it is.
type Viewer struct {
	VillageID          uuid.UUID
	Coordinate         world.Coordinate
	Tribe              support.Tribe
	AllianceID         uuid.UUID // uuid.Nil without one
	Stock              support.Resources
	MerchantsAvailable int
	MerchantCapacity   int64
}

// Status is whether the viewer can accept an offer, as the list's last
// column shows it (17_1.tpl:105-112).
type Status string

const (
	CanAccept          Status = ""
	NotEnoughResources Status = "Not enough resources"
	NotEnoughMerchants Status = "Not Enough Merchant"
)

// Listing is an offer as the viewer sees it on the "Buy" tab.
type Listing struct {
	Offer
	Distance        float64 // fields between the viewer and the offerer, for accept_trade_offer
	TravelSeconds   int     // the viewer's merchants' way to the offerer, in real seconds
	MerchantsNeeded int     // of the viewer's, to carry the wanted amount
	Status          Status
}

// Query asks for the offers Viewer may accept on a world (Market::loadOnsale):
// other villages' open offers, public or for the viewer's alliance, whose
// maximum transport time covers the viewer's merchants' travel, nearest
// first.
type Query struct {
	WorldID uuid.UUID
	Viewer  Viewer
}

func (q Query) ID() []byte { return []byte(q.WorldID.String()) }

type ReadModel struct {
	Offers []Listing
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	w, ok := worlds[query.WorldID]
	if !ok {
		return &ReadModel{Offers: []Listing{}}, nil
	}
	v := query.Viewer
	listings := []Listing{}
	for _, o := range w.offers {
		if o.VillageID == v.VillageID {
			continue
		}
		if o.AllianceOnly && o.AllianceID != v.AllianceID {
			continue
		}
		distance := world.Distance(v.Coordinate, o.Coordinate, w.size)
		travel := support.SecondsOf(support.TicksFor(support.MerchantTravelSeconds(v.Tribe, distance), w.speed))
		if o.MaxHours > 0 && travel > o.MaxHours*support.SecondsPerHour {
			continue
		}
		l := Listing{Offer: *o, Distance: distance, TravelSeconds: travel, MerchantsNeeded: support.MerchantsNeeded(o.WantedAmount, v.MerchantCapacity)}
		switch {
		case o.Wanted >= 0 && o.Wanted < len(v.Stock) && v.Stock[o.Wanted] < o.WantedAmount:
			l.Status = NotEnoughResources
		case l.MerchantsNeeded == 0 || l.MerchantsNeeded > v.MerchantsAvailable:
			l.Status = NotEnoughMerchants
		}
		listings = append(listings, l)
	}
	sort.SliceStable(listings, func(i, j int) bool {
		if listings[i].TravelSeconds != listings[j].TravelSeconds {
			return listings[i].TravelSeconds < listings[j].TravelSeconds
		}
		return listings[i].CreatedTick < listings[j].CreatedTick
	})
	return &ReadModel{Offers: listings}, nil
}

// OwnQuery asks for a village's own open offers, for the "Offer" tab's
// table (Database::getMarket mode 0).
type OwnQuery struct {
	VillageID uuid.UUID
}

func (q OwnQuery) ID() []byte { return []byte(q.VillageID.String()) }

type OwnReadModel struct {
	Offers            []Offer
	MerchantsReserved int // held by the open offers
}

func HandleOwnQuery(ctx context.Context, query OwnQuery) (*OwnReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	rm := &OwnReadModel{Offers: []Offer{}}
	v, ok := villages[query.VillageID]
	if !ok {
		return rm, nil
	}
	w, ok := worlds[v.worldID]
	if !ok {
		return rm, nil
	}
	for _, o := range w.offers {
		if o.VillageID == query.VillageID {
			rm.Offers = append(rm.Offers, *o)
			rm.MerchantsReserved += o.MerchantCount
		}
	}
	sort.Slice(rm.Offers, func(i, j int) bool {
		if rm.Offers[i].CreatedTick != rm.Offers[j].CreatedTick {
			return rm.Offers[i].CreatedTick < rm.Offers[j].CreatedTick
		}
		return rm.Offers[i].OfferID.String() < rm.Offers[j].OfferID.String()
	})
	return rm, nil
}
