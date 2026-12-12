package support

// MerchantCapacity is what one merchant of a tribe carries (Market.php
// maxcarry): Romans 500, Teutons 1000, Gauls 750. A Trade Office raises it
// by its attribute.
func MerchantCapacity(tribe Tribe, tradeOfficeLevel int) int64 {
	var base int64
	switch tribe {
	case Roman:
		base = 500
	case Teutons:
		base = 1000
	case Gual:
		base = 750
	default:
		return 0
	}
	if bonus, ok := BuildingAttribute(TradeOffice, tradeOfficeLevel); ok && bonus > 0 {
		return base * int64(bonus) / 100
	}
	return base
}

// MerchantSpeed is how many fields a tribe's merchants travel per hour
// (Generator::procDistanceTime): Romans 16, Teutons 12, Gauls 24.
func MerchantSpeed(tribe Tribe) float64 {
	switch tribe {
	case Roman:
		return 16
	case Teutons:
		return 12
	case Gual:
		return 24
	}
	return 1
}

// MerchantTravelSeconds is how long merchants of tribe take for distance
// fields, in game seconds (Generator::procDistanceTime before its division
// by the world's speed).
func MerchantTravelSeconds(tribe Tribe, distance float64) int {
	seconds := distance / MerchantSpeed(tribe) * SecondsPerHour
	return int(seconds + 0.5)
}

// Merchants is how many merchants a Marketplace at level has (bid17 attri).
func Merchants(marketplaceLevel int) int {
	if marketplaceLevel < 0 {
		return 0
	}
	return min(marketplaceLevel, 20)
}

// MerchantsNeeded is how many merchants carry amount at capacity each.
func MerchantsNeeded(amount, capacity int64) int {
	if amount <= 0 || capacity <= 0 {
		return 0
	}
	return int((amount + capacity - 1) / capacity)
}

// ResourceNames are the resources by index, as the Marketplace labels
// them (en.php LUMBER, CLAY, IRON, CROP).
var ResourceNames = [4]string{"Lumber", "Clay", "Iron", "Crop"}

// ResourceVector is amount of the resource at index (0 wood, 1 clay, 2
// iron, 3 crop) and nothing else, as a trade offer gives or asks one
// resource. An index outside 0-3 gives nothing.
func ResourceVector(index int, amount int64) Resources {
	var r Resources
	if index >= 0 && index < len(r) {
		r[index] = amount
	}
	return r
}

// SingleResource is the one resource r holds, as a trade offer's side:
// the first index with an amount, and that amount; -1 and 0 when r is
// empty.
func SingleResource(r Resources) (index int, amount int64) {
	for i, n := range r {
		if n != 0 {
			return i, n
		}
	}
	return -1, 0
}
