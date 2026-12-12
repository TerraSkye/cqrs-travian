package support

// Gold prices and durations of the Plus menu, from the legacy
// Templates/Plus/3.tpl (the price column) and the installer's defaults for
// PLUS_TIME and PLUS_PRODUCTION (install/templates/config.tpl:526-553,
// 7 days selected).
const (
	// PlusAccountPrice is what a Plus account costs (3.tpl:87).
	PlusAccountPrice = 10
	// ProductionBonusPrice is what one +25% production bonus costs
	// (3.tpl:154, 222, 292, 360).
	ProductionBonusPrice = 5
	// FinishConstructionPrice is what "complete construction orders now"
	// costs (3.tpl:399; Building.php:167 requires gold >= 2).
	FinishConstructionPrice = 2
	// NPCTradePrice is what one trade with the NPC merchant costs
	// (3.tpl:432; Market.php:350 requires gold >= 3).
	NPCTradePrice = 3

	// PlusAccountSeconds is how long one activation of the Plus account
	// lasts (PLUS_TIME, 7 days by default).
	PlusAccountSeconds = 7 * 86400
	// ProductionBonusSeconds is how long one activation of a production
	// bonus lasts (PLUS_PRODUCTION, 7 days by default).
	ProductionBonusSeconds = 7 * 86400

	// PlusProductionBonusPercent is what a production bonus adds to the
	// sum of a resource's production in every village (3.tpl:117, 2.tpl
	// "Production bonus for lumber": +25% to the sum, not per field).
	PlusProductionBonusPercent = 25
)

// PlusFeature is one of the Plus menu's activations: the Plus account or
// one of the four production bonuses (the users table's plus, b1-b4).
type PlusFeature string

const (
	PlusAccount PlusFeature = "plus"
	WoodBonus   PlusFeature = "wood"
	ClayBonus   PlusFeature = "clay"
	IronBonus   PlusFeature = "iron"
	CropBonus   PlusFeature = "crop"
)

// PlusFeatures lists the features in the order of the Plus menu.
var PlusFeatures = []PlusFeature{PlusAccount, WoodBonus, ClayBonus, IronBonus, CropBonus}

// PlusFeatureOf parses a feature name; ok is false for anything else.
func PlusFeatureOf(name string) (PlusFeature, bool) {
	for _, f := range PlusFeatures {
		if string(f) == name {
			return f, true
		}
	}
	return "", false
}

// Price is what one activation of the feature costs in gold.
func (f PlusFeature) Price() int {
	if f == PlusAccount {
		return PlusAccountPrice
	}
	return ProductionBonusPrice
}

// Seconds is how long one activation lasts, in game seconds.
func (f PlusFeature) Seconds() int {
	if f == PlusAccount {
		return PlusAccountSeconds
	}
	return ProductionBonusSeconds
}

// Name is the feature as the Plus menu lists it.
func (f PlusFeature) Name() string {
	switch f {
	case PlusAccount:
		return "Plus Account"
	case WoodBonus:
		return "+25% Production: Lumber"
	case ClayBonus:
		return "+25% Production: Clay"
	case IronBonus:
		return "+25% Production: Iron"
	case CropBonus:
		return "+25% Production: Crop"
	}
	return string(f)
}

// Resource is the index into Resources the bonus raises, or -1 for the
// Plus account.
func (f PlusFeature) Resource() int {
	switch f {
	case WoodBonus:
		return 0
	case ClayBonus:
		return 1
	case IronBonus:
		return 2
	case CropBonus:
		return 3
	}
	return -1
}

// GoldPackage is one of the gold shop's packages (Templates/Plus/1.tpl,
// the PLUS_PACKAGE_*_GOLD defaults; a2b2.php credits them).
type GoldPackage struct {
	Name  string
	Gold  int
	Price string // in EUR, as the shop showed it
}

// GoldPackages lists the shop's packages A-E (1.tpl:63-181).
var GoldPackages = []GoldPackage{
	{"Package A", 60, "1,99 EUR"},
	{"Package B", 120, "4,99 EUR"},
	{"Package C", 360, "9,99 EUR"},
	{"Package D", 1000, "19,99 EUR"},
	{"Package E", 2000, "49,99 EUR"},
}

// GoldPackageOf finds a package by name.
func GoldPackageOf(name string) (GoldPackage, bool) {
	for _, p := range GoldPackages {
		if p.Name == name {
			return p, true
		}
	}
	return GoldPackage{}, false
}
