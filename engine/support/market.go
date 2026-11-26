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
