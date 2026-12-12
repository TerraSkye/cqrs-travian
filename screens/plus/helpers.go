package plus

import (
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
)

// featureText is one entry of the Advantages page (Templates/Plus/2.tpl).
type featureText struct {
	Class string // the preview sprite's class
	Title string
	Text  string
	Note  string
}

// plusFeatureTexts are 2.tpl's "Features of Travian Plus".
var plusFeatureTexts = []featureText{
	{"p1", "Waiting loop for constructions", "The waiting loop enables you to give your builders another order to raise or extend a second building. After completing their first task and a short break (60s), they will start to take care of this second job.", ""},
	{"xxl_map", "Larger map", "You can enlarge the map to get a better overview. Instead of 7x7 fields you can have a map of 13x13 fields. Other alliances which are allied or have a non-aggression pact (NAP) with you are shown in special colours.", ""},
	{"p5", "Archive function for reports and messages", "Important reports and messages can be archived and thereby be looked up faster. Additionally, you can choose several messages or reports and archive or delete them at once.", ""},
	{"sort", "Sorting function for reports and messages", "By clicking the table heading \"Sent\" you can reverse the sorting of reports and messages. If you get many messages a day and need to look up older ones you are able to do so very fast with this function. It can also be used in the archives.", ""},
	{"p6", "Sorting function for the marketplace", "To use the marketplace more efficiently, you can filter the offers for certain resources only. Additionally you can use a ratio filter to only see 1:1 offers.", ""},
	{"autovv", "Auto-completion", "By using the auto-completion you can easily \"write\" a whole village name by using very few figures. Depending on your preferences you can use this function in any combination for own villages, villages of alliance members or villages of your surroundings.", ""},
	{"bfilter", "Report filter", "Thanks to the report filter unwanted reports concerning marketplace transactions are a problem of the past. Depending on your personal preferences you can easily switch off reports concerning trades from/to other villages or between your own villages.", ""},
	{"p7", "Freely definable direct links", "Thanks to these links, you can reach every page you want with just one click. Just create a link to every destination you want and get directly to your alliance's overview, to your barracks or to the tempting 1:1 biddings at the marketplace.", ""},
	{"st1", "Graphical statistics", "These statistics show you the chronological development of your account, e.g. the ranking, your army's strength or your population's development.", ""},
	{"dorf3", "Central account overview", "Anyone who reigns over several villages might easily miss something going on within his realm: where are those troops I built, are all my workers at work or are some of them lazy, do I lose resources because one of my warehouses isn't big enough? Just take a look at your central village overview and you can check out all your villages at once. If you own more than one village you can reach the central village overview by clicking \"Villages\" directly above the list of your villages.", ""},
	{"p8", "Notepad", "Paper and pencil aren't always at hand. In order to make you don't forget important things or if you simply want to make a few notes, use your notebook.", ""},
}

// goldFeatureTexts are 2.tpl's "Features of Travian Gold".
var goldFeatureTexts = []featureText{
	{"p1_25", "Production bonus for lumber", "With this Gold advantage all your villages' lumber production will be increased by 25%.", "The bonus will not be added to the single resource fields but to the sum of the production."},
	{"p2_25", "Production bonus for clay", "With this Gold advantage all your villages' clay production will be increased by 25%.", "The bonus will not be added to the single resource fields but to the sum of the production."},
	{"p3_25", "Production bonus for iron", "With this Gold advantage all your villages' iron production will be increased by 25%.", "The bonus will not be added to the single resource fields but to the sum of the production."},
	{"p4_25", "Production bonus for crop", "With this Gold advantage all your villages' crop production will be increased by 25%.", "The bonus will not be added to the single resource fields but to the sum of the production."},
	{"bau0", "Complete construction orders & research immediately.", "In the current village all construction orders and research in the academy as well as the blacksmith and armoury will be completed immediately.", "However, the buildings Residence and Palace and villages with a wonder of the world inside them are excluded."},
	{"npc", "NPC Merchant", "The NPC Merchant will exchange any desired amount of resources in a village with other resources at a ratio of 1:1.", ""},
}

// canFinish reports whether the village's queue holds a job gold can
// finish: anything but the Residence and the Palace, in a village
// without a Wonder of the World.
func canFinish(v *village_overview.Village) bool {
	if v == nil {
		return false
	}
	for slot := village_overview.ResourceFieldSlots + 1; slot <= village_overview.MaxSlot; slot++ {
		if v.Slots[slot].Type == support.WonderOfTheWorld {
			return false
		}
	}
	for _, job := range v.Queue {
		if job.BuildingType != support.Residence && job.BuildingType != support.Palace && job.BuildingType != support.WonderOfTheWorld {
			return true
		}
	}
	return false
}

// hasMarket reports whether the village has a Marketplace.
func hasMarket(v *village_overview.Village) bool {
	if v == nil {
		return false
	}
	for slot := village_overview.ResourceFieldSlots + 1; slot <= village_overview.MaxSlot; slot++ {
		if s := v.Slots[slot]; s.Type == support.Marketplace && s.Level >= 1 {
			return true
		}
	}
	return false
}
