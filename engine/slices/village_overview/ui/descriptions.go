package ui

import "cqrs-travian/engine/support"

// descriptions are the original client's building descriptions
// (B1_DESC … and Templates/Build/avaliable/*.tpl).
var descriptions = map[support.BuildingType]string{
	support.Woodcutter:          "The Woodcutter cuts down trees in order to produce lumber. The further you extend the woodcutter the more lumber is produced by him.",
	support.ClayPit:             "Clay is produced here. By increasing its level you increase its clay production.",
	support.IronMine:            "Here miners produce the precious resource iron. By increasing the mine's level you increase its iron production.",
	support.Cropland:            "Your population's food is produced here. By increasing the farm's level you increase its crop production.",
	support.Sawmill:             "Here lumber delivered by your woodcutters is processed. Based on its level your Sawmill can increase your lumber production up to 25 percent.",
	support.Brickyard:           "Here clay is processed into bricks. Based on its level your Brickyard can increase your clay production up to 25 percent.",
	support.IronFoundry:         "Iron is melted here. Based on its level your Iron Foundry can increase your iron production up to 25 percent.",
	support.GrainMill:           "Here your grain is milled in order to produce flour. Based on its level your grain mill can increase your crop production by up to 25 percent.",
	support.Bakery:              "Here the flour produced in your mill is used to bake bread. In conjunction with the grain mill the increase in crop production can go up to 50 percent.",
	support.Warehouse:           "In your warehouse the resources lumber, clay and iron are stored. By increasing its level you increase your warehouse's capacity.",
	support.Granary:             "In the granary the crop produced in your farms is stored. By increasing its level you increase the granary’s capacity.",
	support.Blacksmith:          "In the blacksmith's melting furnaces your warriors' weapons are enhanced. By increasing its level you can order the fabrication of even better weapons.",
	support.Armoury:             "In the armoury's melting furnaces your warriors' armour is enhanced. By increasing its level you can order the fabrication of even better armour.",
	support.TournamentSquare:    "At the tournament square your troops can train to increase their stamina. The further the building is upgraded the faster your troops are beyond a minimum distance of 20 squares.",
	support.RallyPoint:          "Your village's troops meet here. From here you can send them out to conquer, raid or reinforce other villages.",
	support.Barracks:            "In the barracks infantry can be trained. The higher its level the faster the troops are trained.",
	support.Stable:              "In the stable cavalry is trained. The higher its level the faster the troops are trained.",
	support.Workshop:            "In the workshop siege engines like catapults and rams can be built. The higher its level the faster units are produced.",
	support.Academy:             "In the academy new unit types can be researched. By increasing its level you can order the research of better units.",
	support.GreatBarracks:       "In the great barracks infantry can be trained, albeit at triple the cost of a standard unit. The higher its level the faster the troops are trained.",
	support.GreatStable:         "In the great stable cavalry is trained, albeit at triple the cost of a standard unit. The higher its level the faster the troops are trained.",
	support.GreatWorkshop:       "In the great workshop siege engines like catapults and rams can be built, albeit at triple the cost of a standard unit. The higher its level the faster units are produced.",
	support.Trapper:             "The Trapper protects your village with well hidden traps. Enemies can be imprisoned and won't be able to harm your village anymore.",
	support.HerosMansion:        "In the Hero's Mansion you can train a hero and starting with building level 10 occupy oases in your surrounding area.",
	support.MainBuilding:        "In the main building the village's master builders live. The higher its level the faster your master builders complete the construction of new buildings.",
	support.Marketplace:         "At the marketplace you can trade resources with other players. The higher its level, the more resources can be transported at the same time.",
	support.Embassy:             "The embassy is a place for diplomats. The higher its level the more options the king gains.",
	support.Cranny:              "The cranny is used to hide some of your resources when the village is attacked. These resources cannot be stolen.",
	support.TownHall:            "In the Town Hall you can hold pompous celebrations. Such a celebration increases your culture points.",
	support.Residence:           "The residence is a small palace, where the king or queen lives when (s)he visits the village. The residence protects the village against enemies who want to conquer it.",
	support.Palace:              "The king or queen of the empire lives in the palace. Only one palace can exist in your realm at a time. You need a palace in order to proclaim a village to be your capital.",
	support.Treasury:            "The riches of your empire are kept in the treasury. The treasury has room for one treasure. After you have captured an artefact it takes 24 hours to be effective.",
	support.TradeOffice:         "In the trade office the merchants' carts get improved and equipped with powerful horses. The higher its level the more your merchants are able to carry.",
	support.StonemasonsLodge:    "The stonemason's lodge is an expert in cutting stone. The further the building is extended the higher the stability of the village's buildings.",
	support.Brewery:             "In the Teuton’s brewery mead is brewed, the soldiers drink to give themselves Dutch courage before battle. The higher the level of the brewery, the greater is the attack bonus. The mead-festivals always last 72 hours.",
	support.GreatWarehouse:      "Wood, clay and iron are stored in the warehouse. The great warehouse offers you more space and keeps your goods drier and safer than the normal one.",
	support.GreatGranary:        "Crop produced by your farms is stored in the granary. The great granary offers you more space and keeps your crops drier and safer than the normal one.",
	support.HorseDrinkingTrough: "The horse drinking trough cares for the well-being of your horses, lowers their crop consumption and makes their training faster.",
	support.WonderOfTheWorld:    "The Wonder of the World.",
	support.CityWall:            "By building a City Wall you can protect your village against the barbarian hordes of your enemies. The higher the wall's level, the higher the bonus given to your forces' defence.",
	support.EarthWall:           "By building an Earth Wall you can protect your village against the barbarian hordes of your enemies. A higher level Earth Wall will give your troops a higher defence bonus.",
	support.Palisade:            "By building a Palisade you can protect your village against the barbarian hordes of your enemies. A higher level Palisade will give your troops a higher defence bonus.",
}

func description(buildingType support.BuildingType) string {
	return descriptions[buildingType]
}

// soonDescription is the description on the "soon available" list, which
// matches the available list's except for the Brewery: the original's
// soon/brewery.tpl carries the building page's text instead.
func soonDescription(buildingType support.BuildingType) string {
	if buildingType == support.Brewery {
		return pageDescription(buildingType)
	}
	return description(buildingType)
}
