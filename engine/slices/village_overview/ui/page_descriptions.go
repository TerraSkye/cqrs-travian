package ui

import "cqrs-travian/engine/support"

// pageDescriptions are what a building's own page says of it
// (Templates/Build/<gid>.tpl's build_desc: WAREHOUSE_DESC, BARRACKS_DESC
// …), which is not always what the list of new buildings says
// (descriptions, B<n>_DESC). Generated from the legacy language file.
var pageDescriptions = map[support.BuildingType]string{
	support.Woodcutter:          "The Woodcutter cuts down trees in order to produce lumber. The further you extend the woodcutter the more lumber is produced by him.",
	support.ClayPit:             "Clay is produced here. By increasing its level you increase its clay production.",
	support.IronMine:            "Here miners produce the precious resource iron. By increasing the mine`s level you increase its iron production.",
	support.Cropland:            "Your population`s food is produced here. By increasing the farm`s level you increase its crop production.",
	support.Sawmill:             "Here wood delivered by your Woodcutters is processed. Based on its level your sawmill can increase your wood production by up to 25 percent.",
	support.Brickyard:           "Here clay is processed into bricks. Based on its level your Brickyard can increase your clay production by up to 25 percent.",
	support.IronFoundry:         "Iron is smelted here. Based on its level your Iron Foundry can increase your iron production by up to 25 percent.",
	support.GrainMill:           "Here your grain is milled in order to produce flour. Based on its level your grain mill can increase your crop production by up to 25 percent.",
	support.Bakery:              "Here the flour produced in your mill is used to bake bread. In addition with the Grain Mill the increase in crop production can go up to 50 percent.",
	support.Warehouse:           "The resources wood, clay and iron are stored in your Warehouse. By increasing its level you increase your Warehouse's capacity.",
	support.Granary:             "Crop produced by your farms is stored in the Granary. By increasing its level you increase the Granary's capacity.",
	support.Blacksmith:          "In the blacksmith's melting furnaces your warriors' weapons are enhanced. By increasing its level you can order the fabrication of even better weapons.",
	support.Armoury:             "In the armoury's melting furnaces your warriors' armour is enhanced. By increasing its level you can order the fabrication of even better armour.",
	support.TournamentSquare:    "At the Tournament Square your troops can train their stamina. The further the building is upgraded the faster your troops are beyond a minimum distance of 20 squares.",
	support.MainBuilding:        "In the main building the village's master builders live. The higher its level the faster your master builders complete the construction of new buildings.",
	support.RallyPoint:          "Your village's troops meet here. From here you can send them out to conquer, raid or reinforce other villages.",
	support.Marketplace:         "At the Marketplace you can trade resources with other players. The higher its level, the more resources can be transported at the same time.",
	support.Embassy:             "The embassy is a place for diplomats. The higher its level the more options the king gains.",
	support.Barracks:            "All foot soldiers are trained in the barracks. The higher the level of the barracks, the faster the troops are trained.",
	support.Stable:              "Cavalry can be trained in the stable. The higher its level the faster the troops are trained.",
	support.Workshop:            "Siege engines like catapults and rams can be built in the workshop. The higher its level the faster the units are produced.",
	support.Academy:             "In the academy new unit types can be researched. By increasing its level you can order the research of better units.",
	support.Cranny:              "The cranny is used to hide some of your resources when the village is attacked. These resources cannot be stolen.",
	support.TownHall:            "You can hold pompous celebrations in the Town Hall. Such a celebration increases your culture points. Building up your Town Hall to a higher level will decrease the length of the celebration.",
	support.Residence:           "The residence is a small palace, where the king or queen lives when (s)he visits the village. The residence protects the village against enemies who want to conquer it.",
	support.Palace:              "The king or queen of the empire lives in the palace. Only one palace can exist in your realm at a time. You need a palace in order to proclaim a village to be your capital.",
	support.Treasury:            "The riches of your empire are kept in the treasury. The treasury has room for one treasure. After you have captured an artefact it takes 24 hours on a normal server or 12 hours on a thrice speed server to be effective.",
	support.TradeOffice:         "In the trade office the merchants' carts get improved and equipped with powerful horses. The higher its level the more your merchants are able to carry.",
	support.GreatBarracks:       "Foot soldiers are trained in the great barracks. The higher the level of the barracks, the faster the troops are trained.",
	support.GreatStable:         "Cavalry can be trained in the great stable. The higher its level the faster the troops are trained.",
	support.CityWall:            "By building a City Wall you can protect your village against the barbarian hordes of your enemies. The higher the wall's level, the higher the bonus given to your forces' defence.",
	support.EarthWall:           "By building a Earth Wall you can protect your village against the barbarian hordes of your enemies. The higher the wall's level, the higher the bonus given to your forces' defence.",
	support.Palisade:            "By building a Palisade you can protect your village against the barbarian hordes of your enemies. The higher the wall's level, the higher the bonus given to your forces' defence.",
	support.StonemasonsLodge:    "The stonemason's lodge is an expert at cutting stone. The further the building is extended the higher the stability of the village's buildings.",
	support.Brewery:             "Tasty mead is brewed in the Brewery and later quaffed by the soldiers during the celebrations.",
	support.Trapper:             "The trapper protects your village with well hidden traps. This means that unwary enemies can be imprisoned and won't be able to harm your village anymore.",
	support.HerosMansion:        "In the Hero's mansion you can train your own hero and at level 10, 15 and 20 you can conquer oases with Hero in the immediate vicinity.",
	support.GreatWarehouse:      "Wood, clay and iron are stored in the warehouse. The great warehouse offers you more space and keeps your goods drier and safer than the normal one.",
	support.GreatGranary:        "Crop produced by your farms is stored in the granary. The great granary offers you more space and keeps your crops drier and safer than the normal one.",
	support.HorseDrinkingTrough: "The horse drinking trough of the Romans decreases the training time of cavalry and the upkeep of these troops as well.",
	support.GreatWorkshop:       "Siege engines like catapults and rams can be built in the great workshop. The higher its level the faster the units are produced.",
}

// pageDescription is the description on the building's page, the list's
// where the page has none of its own.
func pageDescription(buildingType support.BuildingType) string {
	if d, ok := pageDescriptions[buildingType]; ok {
		return d
	}
	return description(buildingType)
}
