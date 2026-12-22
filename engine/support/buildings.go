package support

import "math"

// BuildingLevel holds cost and time to upgrade a building to a specific level.
type BuildingLevel struct {
	Wood int64
	Clay int64
	Iron int64
	Crop int64
	Pop  int
	CP   int // culture points per day at this level
	Time int // seconds
}

// buildingData maps BuildingType to its per-level cost array: index N is the
// cost to reach level N, index 0 is unused (for resource fields it is the
// level 0 base, which costs nothing). Generated from buidata.php bid1-bid42,
// mapped from the legacy building ids to this enum by name.
var buildingData = map[BuildingType][]BuildingLevel{
	Woodcutter: {
		{},
		{Wood: 40, Clay: 100, Iron: 50, Crop: 60, Pop: 2, CP: 1, Time: 260},
		{Wood: 65, Clay: 165, Iron: 85, Crop: 100, Pop: 1, CP: 1, Time: 620},
		{Wood: 110, Clay: 280, Iron: 140, Crop: 165, Pop: 1, CP: 2, Time: 1190},
		{Wood: 185, Clay: 465, Iron: 235, Crop: 280, Pop: 1, CP: 2, Time: 2100},
		{Wood: 310, Clay: 780, Iron: 390, Crop: 465, Pop: 1, CP: 2, Time: 3560},
		{Wood: 520, Clay: 1300, Iron: 650, Crop: 780, Pop: 2, CP: 3, Time: 5890},
		{Wood: 870, Clay: 2170, Iron: 1085, Crop: 1300, Pop: 2, CP: 4, Time: 9620},
		{Wood: 1450, Clay: 3625, Iron: 1810, Crop: 2175, Pop: 2, CP: 4, Time: 15590},
		{Wood: 2420, Clay: 6050, Iron: 3025, Crop: 3630, Pop: 2, CP: 5, Time: 25150},
		{Wood: 4040, Clay: 10105, Iron: 5050, Crop: 6060, Pop: 2, CP: 6, Time: 40440},
		{Wood: 6750, Clay: 16870, Iron: 8435, Crop: 10125, Pop: 2, CP: 7, Time: 64900},
		{Wood: 11270, Clay: 28175, Iron: 14090, Crop: 16905, Pop: 2, CP: 9, Time: 104050},
		{Wood: 18820, Clay: 47055, Iron: 23525, Crop: 28230, Pop: 2, CP: 11, Time: 166680},
		{Wood: 31430, Clay: 78580, Iron: 39290, Crop: 47150, Pop: 2, CP: 13, Time: 266880},
		{Wood: 52490, Clay: 131230, Iron: 65615, Crop: 78740, Pop: 2, CP: 15, Time: 427210},
		{Wood: 87660, Clay: 219155, Iron: 109575, Crop: 131490, Pop: 3, CP: 18, Time: 683730},
		{Wood: 146395, Clay: 365985, Iron: 182995, Crop: 219590, Pop: 3, CP: 22, Time: 1094170},
		{Wood: 244480, Clay: 611195, Iron: 305600, Crop: 366715, Pop: 3, CP: 27, Time: 1750880},
		{Wood: 408280, Clay: 1020695, Iron: 510350, Crop: 612420, Pop: 3, CP: 32, Time: 2801600},
		{Wood: 681825, Clay: 1704565, Iron: 852280, Crop: 1022740, Pop: 3, CP: 38, Time: 4482770},
	},
	ClayPit: {
		{},
		{Wood: 80, Clay: 40, Iron: 80, Crop: 50, Pop: 2, CP: 1, Time: 220},
		{Wood: 135, Clay: 65, Iron: 135, Crop: 85, Pop: 1, CP: 1, Time: 550},
		{Wood: 225, Clay: 110, Iron: 225, Crop: 140, Pop: 1, CP: 2, Time: 1080},
		{Wood: 375, Clay: 185, Iron: 375, Crop: 235, Pop: 1, CP: 2, Time: 1930},
		{Wood: 620, Clay: 310, Iron: 620, Crop: 390, Pop: 1, CP: 2, Time: 3290},
		{Wood: 1040, Clay: 520, Iron: 1040, Crop: 650, Pop: 2, CP: 3, Time: 5470},
		{Wood: 1735, Clay: 870, Iron: 1735, Crop: 1085, Pop: 2, CP: 4, Time: 8950},
		{Wood: 2900, Clay: 1450, Iron: 2900, Crop: 1810, Pop: 2, CP: 4, Time: 14520},
		{Wood: 4840, Clay: 2420, Iron: 4840, Crop: 3025, Pop: 2, CP: 5, Time: 23430},
		{Wood: 8080, Clay: 4040, Iron: 8080, Crop: 5050, Pop: 2, CP: 6, Time: 37690},
		{Wood: 13500, Clay: 6750, Iron: 13500, Crop: 8435, Pop: 2, CP: 7, Time: 60510},
		{Wood: 22540, Clay: 11270, Iron: 22540, Crop: 14090, Pop: 2, CP: 9, Time: 97010},
		{Wood: 37645, Clay: 18820, Iron: 37645, Crop: 23525, Pop: 2, CP: 11, Time: 155420},
		{Wood: 62865, Clay: 31430, Iron: 62865, Crop: 39290, Pop: 2, CP: 13, Time: 248870},
		{Wood: 104985, Clay: 52490, Iron: 104985, Crop: 65615, Pop: 2, CP: 15, Time: 398390},
		{Wood: 175320, Clay: 87660, Iron: 175320, Crop: 109575, Pop: 3, CP: 18, Time: 637620},
		{Wood: 292790, Clay: 146395, Iron: 292790, Crop: 182995, Pop: 3, CP: 22, Time: 1020390},
		{Wood: 488955, Clay: 244480, Iron: 488955, Crop: 305600, Pop: 3, CP: 27, Time: 1632820},
		{Wood: 816555, Clay: 408280, Iron: 816555, Crop: 510350, Pop: 3, CP: 32, Time: 2612710},
		{Wood: 1363650, Clay: 681825, Iron: 1363650, Crop: 852280, Pop: 3, CP: 38, Time: 4180540},
	},
	IronMine: {
		{},
		{Wood: 100, Clay: 80, Iron: 30, Crop: 60, Pop: 3, CP: 1, Time: 450},
		{Wood: 165, Clay: 135, Iron: 50, Crop: 100, Pop: 2, CP: 1, Time: 920},
		{Wood: 280, Clay: 225, Iron: 85, Crop: 165, Pop: 2, CP: 2, Time: 1670},
		{Wood: 465, Clay: 375, Iron: 140, Crop: 280, Pop: 2, CP: 2, Time: 2880},
		{Wood: 780, Clay: 620, Iron: 235, Crop: 465, Pop: 2, CP: 2, Time: 4800},
		{Wood: 1300, Clay: 1040, Iron: 390, Crop: 780, Pop: 2, CP: 3, Time: 7880},
		{Wood: 2170, Clay: 1735, Iron: 650, Crop: 1300, Pop: 2, CP: 4, Time: 12810},
		{Wood: 3625, Clay: 2900, Iron: 1085, Crop: 2175, Pop: 2, CP: 4, Time: 20690},
		{Wood: 6050, Clay: 4840, Iron: 1815, Crop: 3630, Pop: 2, CP: 5, Time: 33310},
		{Wood: 10105, Clay: 8080, Iron: 3030, Crop: 6060, Pop: 2, CP: 6, Time: 53500},
		{Wood: 16870, Clay: 13500, Iron: 5060, Crop: 10125, Pop: 3, CP: 7, Time: 85800},
		{Wood: 28175, Clay: 22540, Iron: 8455, Crop: 16905, Pop: 3, CP: 9, Time: 137470},
		{Wood: 47055, Clay: 37645, Iron: 14115, Crop: 28230, Pop: 3, CP: 11, Time: 220160},
		{Wood: 78580, Clay: 62865, Iron: 23575, Crop: 47150, Pop: 3, CP: 13, Time: 352450},
		{Wood: 131230, Clay: 104985, Iron: 39370, Crop: 78740, Pop: 3, CP: 15, Time: 564120},
		{Wood: 219155, Clay: 175320, Iron: 65745, Crop: 131490, Pop: 3, CP: 18, Time: 902760},
		{Wood: 365985, Clay: 292790, Iron: 109795, Crop: 219590, Pop: 3, CP: 22, Time: 145546},
		{Wood: 611195, Clay: 488955, Iron: 183360, Crop: 366715, Pop: 3, CP: 27, Time: 2311660},
		{Wood: 1020695, Clay: 816555, Iron: 306210, Crop: 612420, Pop: 3, CP: 32, Time: 3698850},
		{Wood: 1704565, Clay: 1363650, Iron: 511370, Crop: 1022740, Pop: 3, CP: 38, Time: 5918370},
	},
	Cropland: {
		{},
		{Wood: 70, Clay: 90, Iron: 70, Crop: 20, Pop: 0, CP: 1, Time: 150},
		{Wood: 115, Clay: 150, Iron: 115, Crop: 35, Pop: 0, CP: 1, Time: 440},
		{Wood: 195, Clay: 250, Iron: 195, Crop: 55, Pop: 0, CP: 2, Time: 900},
		{Wood: 325, Clay: 420, Iron: 325, Crop: 95, Pop: 0, CP: 2, Time: 1650},
		{Wood: 545, Clay: 700, Iron: 545, Crop: 155, Pop: 0, CP: 2, Time: 2830},
		{Wood: 910, Clay: 1170, Iron: 910, Crop: 260, Pop: 1, CP: 3, Time: 4730},
		{Wood: 1520, Clay: 1950, Iron: 1520, Crop: 435, Pop: 1, CP: 4, Time: 7780},
		{Wood: 2535, Clay: 3260, Iron: 2535, Crop: 725, Pop: 1, CP: 4, Time: 12190},
		{Wood: 4235, Clay: 5445, Iron: 4235, Crop: 1210, Pop: 1, CP: 5, Time: 19690},
		{Wood: 7070, Clay: 9095, Iron: 7070, Crop: 2020, Pop: 1, CP: 6, Time: 31700},
		{Wood: 11810, Clay: 15185, Iron: 11810, Crop: 3375, Pop: 1, CP: 7, Time: 50910},
		{Wood: 19725, Clay: 25360, Iron: 19725, Crop: 5635, Pop: 1, CP: 9, Time: 84700},
		{Wood: 32940, Clay: 42350, Iron: 32940, Crop: 9410, Pop: 1, CP: 11, Time: 135710},
		{Wood: 55005, Clay: 70720, Iron: 55005, Crop: 15715, Pop: 1, CP: 13, Time: 217340},
		{Wood: 91860, Clay: 118105, Iron: 91860, Crop: 26245, Pop: 1, CP: 15, Time: 347950},
		{Wood: 153405, Clay: 197240, Iron: 153405, Crop: 43830, Pop: 2, CP: 18, Time: 556910},
		{Wood: 256190, Clay: 329385, Iron: 256190, Crop: 73195, Pop: 2, CP: 22, Time: 891260},
		{Wood: 427835, Clay: 550075, Iron: 427835, Crop: 122240, Pop: 2, CP: 27, Time: 1426210},
		{Wood: 714485, Clay: 918625, Iron: 714485, Crop: 204140, Pop: 2, CP: 32, Time: 2282140},
		{Wood: 1193195, Clay: 1534105, Iron: 1193195, Crop: 340915, Pop: 2, CP: 38, Time: 3651630},
	},
	Sawmill: {
		{},
		{Wood: 520, Clay: 380, Iron: 290, Crop: 90, Pop: 4, CP: 1, Time: 3000},
		{Wood: 935, Clay: 685, Iron: 520, Crop: 160, Pop: 2, CP: 1, Time: 5700},
		{Wood: 1685, Clay: 1230, Iron: 940, Crop: 290, Pop: 2, CP: 2, Time: 9750},
		{Wood: 3035, Clay: 2215, Iron: 1690, Crop: 525, Pop: 2, CP: 2, Time: 15830},
		{Wood: 5460, Clay: 3990, Iron: 3045, Crop: 945, Pop: 2, CP: 2, Time: 24940},
	},
	Brickyard: {
		{},
		{Wood: 440, Clay: 480, Iron: 320, Crop: 50, Pop: 3, CP: 1, Time: 2240},
		{Wood: 790, Clay: 865, Iron: 575, Crop: 90, Pop: 2, CP: 1, Time: 4560},
		{Wood: 1425, Clay: 1555, Iron: 1035, Crop: 160, Pop: 2, CP: 2, Time: 8040},
		{Wood: 2565, Clay: 2800, Iron: 1865, Crop: 290, Pop: 2, CP: 2, Time: 13260},
		{Wood: 4620, Clay: 5040, Iron: 3360, Crop: 525, Pop: 2, CP: 2, Time: 21090},
	},
	IronFoundry: {
		{},
		{Wood: 200, Clay: 450, Iron: 510, Crop: 120, Pop: 6, CP: 1, Time: 4080},
		{Wood: 360, Clay: 810, Iron: 920, Crop: 215, Pop: 3, CP: 1, Time: 7320},
		{Wood: 650, Clay: 1460, Iron: 1650, Crop: 390, Pop: 3, CP: 2, Time: 12180},
		{Wood: 1165, Clay: 2625, Iron: 2975, Crop: 700, Pop: 3, CP: 2, Time: 19470},
		{Wood: 2100, Clay: 4725, Iron: 5355, Crop: 1260, Pop: 3, CP: 2, Time: 30410},
	},
	GrainMill: {
		{},
		{Wood: 500, Clay: 440, Iron: 380, Crop: 1240, Pop: 3, CP: 1, Time: 1840},
		{Wood: 900, Clay: 790, Iron: 685, Crop: 2230, Pop: 2, CP: 1, Time: 3960},
		{Wood: 1620, Clay: 1425, Iron: 1230, Crop: 4020, Pop: 2, CP: 2, Time: 7140},
		{Wood: 2915, Clay: 2565, Iron: 2215, Crop: 7230, Pop: 2, CP: 2, Time: 11910},
		{Wood: 5250, Clay: 4620, Iron: 3990, Crop: 13015, Pop: 2, CP: 2, Time: 19070},
	},
	Bakery: {
		{},
		{Wood: 1200, Clay: 1480, Iron: 870, Crop: 1600, Pop: 4, CP: 1, Time: 3680},
		{Wood: 2160, Clay: 2665, Iron: 1565, Crop: 2880, Pop: 2, CP: 1, Time: 6720},
		{Wood: 3890, Clay: 4795, Iron: 2820, Crop: 5185, Pop: 2, CP: 2, Time: 11280},
		{Wood: 7000, Clay: 8630, Iron: 5075, Crop: 9330, Pop: 2, CP: 2, Time: 18120},
		{Wood: 12595, Clay: 15535, Iron: 9135, Crop: 16795, Pop: 2, CP: 2, Time: 28380},
	},
	Warehouse: {
		{},
		{Wood: 130, Clay: 160, Iron: 90, Crop: 40, Pop: 1, CP: 1, Time: 2000},
		{Wood: 165, Clay: 205, Iron: 115, Crop: 50, Pop: 1, CP: 1, Time: 2620},
		{Wood: 215, Clay: 260, Iron: 145, Crop: 65, Pop: 1, CP: 2, Time: 3340},
		{Wood: 275, Clay: 335, Iron: 190, Crop: 85, Pop: 1, CP: 2, Time: 4170},
		{Wood: 350, Clay: 430, Iron: 240, Crop: 105, Pop: 1, CP: 2, Time: 5140},
		{Wood: 445, Clay: 550, Iron: 310, Crop: 135, Pop: 1, CP: 3, Time: 6260},
		{Wood: 570, Clay: 705, Iron: 395, Crop: 175, Pop: 1, CP: 4, Time: 7570},
		{Wood: 730, Clay: 900, Iron: 505, Crop: 225, Pop: 1, CP: 4, Time: 9080},
		{Wood: 935, Clay: 1115, Iron: 650, Crop: 290, Pop: 1, CP: 5, Time: 10830},
		{Wood: 1200, Clay: 1475, Iron: 830, Crop: 370, Pop: 1, CP: 6, Time: 12860},
		{Wood: 1535, Clay: 1890, Iron: 1065, Crop: 470, Pop: 2, CP: 7, Time: 15220},
		{Wood: 1965, Clay: 2420, Iron: 1360, Crop: 605, Pop: 2, CP: 9, Time: 17950},
		{Wood: 2515, Clay: 3095, Iron: 1740, Crop: 775, Pop: 2, CP: 11, Time: 21130},
		{Wood: 3220, Clay: 3960, Iron: 2230, Crop: 990, Pop: 2, CP: 13, Time: 24810},
		{Wood: 4120, Clay: 5070, Iron: 2850, Crop: 1270, Pop: 2, CP: 15, Time: 29080},
		{Wood: 5275, Clay: 6490, Iron: 3650, Crop: 1625, Pop: 2, CP: 18, Time: 34030},
		{Wood: 6750, Clay: 8310, Iron: 4675, Crop: 2075, Pop: 2, CP: 22, Time: 39770},
		{Wood: 8640, Clay: 10635, Iron: 5980, Crop: 2660, Pop: 2, CP: 27, Time: 46440},
		{Wood: 11060, Clay: 13610, Iron: 7655, Crop: 3405, Pop: 2, CP: 32, Time: 54170},
		{Wood: 14155, Clay: 17420, Iron: 9800, Crop: 4355, Pop: 2, CP: 38, Time: 63130},
	},
	Granary: {
		{},
		{Wood: 80, Clay: 100, Iron: 70, Crop: 20, Pop: 1, CP: 1, Time: 1600},
		{Wood: 100, Clay: 130, Iron: 90, Crop: 25, Pop: 1, CP: 1, Time: 2160},
		{Wood: 130, Clay: 165, Iron: 115, Crop: 35, Pop: 1, CP: 2, Time: 2800},
		{Wood: 170, Clay: 210, Iron: 145, Crop: 40, Pop: 1, CP: 2, Time: 3550},
		{Wood: 215, Clay: 270, Iron: 190, Crop: 55, Pop: 1, CP: 2, Time: 4420},
		{Wood: 275, Clay: 345, Iron: 240, Crop: 70, Pop: 1, CP: 3, Time: 5420},
		{Wood: 350, Clay: 440, Iron: 310, Crop: 90, Pop: 1, CP: 4, Time: 6590},
		{Wood: 450, Clay: 565, Iron: 395, Crop: 115, Pop: 1, CP: 4, Time: 7950},
		{Wood: 575, Clay: 720, Iron: 505, Crop: 145, Pop: 1, CP: 5, Time: 9520},
		{Wood: 740, Clay: 920, Iron: 645, Crop: 185, Pop: 1, CP: 6, Time: 11340},
		{Wood: 945, Clay: 1180, Iron: 825, Crop: 235, Pop: 2, CP: 7, Time: 13450},
		{Wood: 1210, Clay: 1510, Iron: 1060, Crop: 300, Pop: 2, CP: 9, Time: 15910},
		{Wood: 1545, Clay: 1935, Iron: 1355, Crop: 385, Pop: 2, CP: 11, Time: 18750},
		{Wood: 1980, Clay: 2475, Iron: 1735, Crop: 495, Pop: 2, CP: 13, Time: 22050},
		{Wood: 2535, Clay: 3170, Iron: 2220, Crop: 635, Pop: 2, CP: 15, Time: 25880},
		{Wood: 3245, Clay: 4055, Iron: 2840, Crop: 810, Pop: 2, CP: 18, Time: 30320},
		{Wood: 4155, Clay: 5190, Iron: 3635, Crop: 1040, Pop: 2, CP: 22, Time: 35470},
		{Wood: 5315, Clay: 6645, Iron: 4650, Crop: 1330, Pop: 2, CP: 27, Time: 41450},
		{Wood: 6805, Clay: 8505, Iron: 5955, Crop: 1700, Pop: 2, CP: 32, Time: 48380},
		{Wood: 8710, Clay: 10890, Iron: 7620, Crop: 2180, Pop: 2, CP: 38, Time: 56420},
	},
	Blacksmith: {
		{},
		{Wood: 170, Clay: 200, Iron: 380, Crop: 130, Pop: 4, CP: 2, Time: 2000},
		{Wood: 220, Clay: 255, Iron: 485, Crop: 165, Pop: 2, CP: 3, Time: 2620},
		{Wood: 280, Clay: 330, Iron: 625, Crop: 215, Pop: 2, CP: 3, Time: 3340},
		{Wood: 355, Clay: 420, Iron: 795, Crop: 275, Pop: 2, CP: 4, Time: 4170},
		{Wood: 455, Clay: 535, Iron: 1020, Crop: 350, Pop: 2, CP: 5, Time: 5140},
		{Wood: 585, Clay: 685, Iron: 1305, Crop: 445, Pop: 3, CP: 6, Time: 6260},
		{Wood: 750, Clay: 880, Iron: 1670, Crop: 570, Pop: 3, CP: 7, Time: 7570},
		{Wood: 955, Clay: 1125, Iron: 2140, Crop: 730, Pop: 3, CP: 9, Time: 9080},
		{Wood: 1225, Clay: 1440, Iron: 2740, Crop: 935, Pop: 3, CP: 10, Time: 10830},
		{Wood: 1570, Clay: 1845, Iron: 3505, Crop: 1200, Pop: 3, CP: 12, Time: 12860},
		{Wood: 2005, Clay: 2360, Iron: 4485, Crop: 1535, Pop: 3, CP: 15, Time: 15220},
		{Wood: 2570, Clay: 3020, Iron: 5740, Crop: 1965, Pop: 3, CP: 18, Time: 17950},
		{Wood: 3290, Clay: 3870, Iron: 7350, Crop: 2515, Pop: 3, CP: 21, Time: 21130},
		{Wood: 4210, Clay: 4950, Iron: 9410, Crop: 3220, Pop: 3, CP: 26, Time: 24810},
		{Wood: 5390, Clay: 6340, Iron: 12045, Crop: 4120, Pop: 3, CP: 31, Time: 29080},
		{Wood: 6895, Clay: 8115, Iron: 15415, Crop: 5275, Pop: 4, CP: 37, Time: 34030},
		{Wood: 8825, Clay: 10385, Iron: 19730, Crop: 6750, Pop: 4, CP: 44, Time: 39770},
		{Wood: 11300, Clay: 13290, Iron: 25255, Crop: 8640, Pop: 4, CP: 53, Time: 46440},
		{Wood: 14460, Clay: 17015, Iron: 32325, Crop: 11060, Pop: 4, CP: 64, Time: 54170},
		{Wood: 18510, Clay: 21780, Iron: 41380, Crop: 14155, Pop: 4, CP: 77, Time: 63130},
	},
	Armoury: {
		{},
		{Wood: 130, Clay: 210, Iron: 410, Crop: 130, Pop: 4, CP: 2, Time: 2000},
		{Wood: 165, Clay: 270, Iron: 525, Crop: 165, Pop: 2, CP: 3, Time: 2620},
		{Wood: 215, Clay: 345, Iron: 670, Crop: 215, Pop: 2, CP: 3, Time: 3340},
		{Wood: 275, Clay: 440, Iron: 860, Crop: 275, Pop: 2, CP: 4, Time: 4170},
		{Wood: 350, Clay: 565, Iron: 1100, Crop: 350, Pop: 2, CP: 5, Time: 5140},
		{Wood: 445, Clay: 720, Iron: 1410, Crop: 445, Pop: 3, CP: 6, Time: 6260},
		{Wood: 570, Clay: 925, Iron: 1805, Crop: 570, Pop: 3, CP: 7, Time: 7570},
		{Wood: 730, Clay: 1180, Iron: 2310, Crop: 730, Pop: 3, CP: 9, Time: 9080},
		{Wood: 935, Clay: 1515, Iron: 2955, Crop: 935, Pop: 3, CP: 10, Time: 10830},
		{Wood: 1200, Clay: 1935, Iron: 3780, Crop: 1200, Pop: 3, CP: 12, Time: 12860},
		{Wood: 1535, Clay: 2480, Iron: 4840, Crop: 1535, Pop: 3, CP: 15, Time: 15220},
		{Wood: 1965, Clay: 3175, Iron: 6195, Crop: 1965, Pop: 3, CP: 18, Time: 17950},
		{Wood: 2515, Clay: 4060, Iron: 7930, Crop: 2515, Pop: 3, CP: 21, Time: 21130},
		{Wood: 3220, Clay: 5200, Iron: 10150, Crop: 3220, Pop: 3, CP: 26, Time: 24810},
		{Wood: 4120, Clay: 6655, Iron: 12995, Crop: 4120, Pop: 3, CP: 31, Time: 29080},
		{Wood: 5275, Clay: 8520, Iron: 16630, Crop: 5275, Pop: 4, CP: 37, Time: 34030},
		{Wood: 6750, Clay: 10905, Iron: 21290, Crop: 6750, Pop: 4, CP: 44, Time: 39770},
		{Wood: 8640, Clay: 13955, Iron: 27250, Crop: 8640, Pop: 4, CP: 53, Time: 46440},
		{Wood: 11060, Clay: 17865, Iron: 34880, Crop: 11060, Pop: 4, CP: 64, Time: 54170},
		{Wood: 14155, Clay: 22865, Iron: 44645, Crop: 14155, Pop: 4, CP: 77, Time: 63130},
	},
	TournamentSquare: {
		{},
		{Wood: 1750, Clay: 2250, Iron: 1530, Crop: 240, Pop: 1, CP: 1, Time: 3500},
		{Wood: 2240, Clay: 2880, Iron: 1960, Crop: 305, Pop: 1, CP: 1, Time: 4360},
		{Wood: 2865, Clay: 3685, Iron: 2505, Crop: 395, Pop: 1, CP: 2, Time: 5360},
		{Wood: 3670, Clay: 4720, Iron: 3210, Crop: 505, Pop: 1, CP: 2, Time: 6510},
		{Wood: 4700, Clay: 6040, Iron: 4105, Crop: 645, Pop: 1, CP: 2, Time: 7860},
		{Wood: 6015, Clay: 7730, Iron: 5255, Crop: 825, Pop: 1, CP: 3, Time: 9410},
		{Wood: 7695, Clay: 9895, Iron: 6730, Crop: 1055, Pop: 1, CP: 4, Time: 11220},
		{Wood: 9850, Clay: 12665, Iron: 8615, Crop: 1350, Pop: 1, CP: 4, Time: 13320},
		{Wood: 12610, Clay: 16215, Iron: 11025, Crop: 1730, Pop: 1, CP: 5, Time: 15750},
		{Wood: 16140, Clay: 20755, Iron: 14110, Crop: 2215, Pop: 1, CP: 6, Time: 18570},
		{Wood: 20660, Clay: 26565, Iron: 18065, Crop: 2835, Pop: 2, CP: 7, Time: 21840},
		{Wood: 26445, Clay: 34000, Iron: 23120, Crop: 3625, Pop: 2, CP: 9, Time: 25630},
		{Wood: 33850, Clay: 43520, Iron: 29595, Crop: 4640, Pop: 2, CP: 11, Time: 30030},
		{Wood: 43330, Clay: 55705, Iron: 37880, Crop: 5940, Pop: 2, CP: 13, Time: 35140},
		{Wood: 55460, Clay: 71305, Iron: 48490, Crop: 7605, Pop: 2, CP: 15, Time: 41060},
		{Wood: 70990, Clay: 91270, Iron: 62065, Crop: 9735, Pop: 2, CP: 18, Time: 47930},
		{Wood: 90865, Clay: 116825, Iron: 79440, Crop: 12460, Pop: 2, CP: 22, Time: 55900},
		{Wood: 116305, Clay: 149540, Iron: 101685, Crop: 15950, Pop: 2, CP: 27, Time: 65140},
		{Wood: 148875, Clay: 191410, Iron: 130160, Crop: 20415, Pop: 2, CP: 32, Time: 75860},
		{Wood: 190560, Clay: 245005, Iron: 166600, Crop: 26135, Pop: 2, CP: 38, Time: 88300},
	},
	MainBuilding: {
		{},
		{Wood: 70, Clay: 40, Iron: 60, Crop: 20, Pop: 2, CP: 2, Time: 2620},
		{Wood: 90, Clay: 50, Iron: 75, Crop: 25, Pop: 1, CP: 3, Time: 3220},
		{Wood: 115, Clay: 65, Iron: 100, Crop: 35, Pop: 1, CP: 3, Time: 3880},
		{Wood: 145, Clay: 85, Iron: 125, Crop: 40, Pop: 1, CP: 4, Time: 4610},
		{Wood: 190, Clay: 105, Iron: 160, Crop: 55, Pop: 1, CP: 5, Time: 5410},
		{Wood: 240, Clay: 135, Iron: 205, Crop: 70, Pop: 2, CP: 6, Time: 6300},
		{Wood: 310, Clay: 175, Iron: 265, Crop: 90, Pop: 2, CP: 7, Time: 7280},
		{Wood: 395, Clay: 225, Iron: 340, Crop: 115, Pop: 2, CP: 9, Time: 8380},
		{Wood: 505, Clay: 290, Iron: 430, Crop: 145, Pop: 2, CP: 10, Time: 9590},
		{Wood: 645, Clay: 370, Iron: 555, Crop: 185, Pop: 2, CP: 12, Time: 10940},
		{Wood: 825, Clay: 470, Iron: 710, Crop: 235, Pop: 2, CP: 15, Time: 12440},
		{Wood: 1060, Clay: 605, Iron: 905, Crop: 300, Pop: 2, CP: 18, Time: 14120},
		{Wood: 1355, Clay: 775, Iron: 1160, Crop: 385, Pop: 2, CP: 21, Time: 15980},
		{Wood: 1735, Clay: 990, Iron: 1485, Crop: 495, Pop: 2, CP: 26, Time: 18050},
		{Wood: 2220, Clay: 1270, Iron: 1900, Crop: 635, Pop: 2, CP: 31, Time: 20370},
		{Wood: 2840, Clay: 1625, Iron: 2435, Crop: 810, Pop: 3, CP: 37, Time: 22950},
		{Wood: 3635, Clay: 2075, Iron: 3115, Crop: 1040, Pop: 3, CP: 44, Time: 25830},
		{Wood: 4650, Clay: 2660, Iron: 3990, Crop: 1330, Pop: 3, CP: 53, Time: 29040},
		{Wood: 5955, Clay: 3405, Iron: 5105, Crop: 1700, Pop: 3, CP: 64, Time: 32630},
		{Wood: 7620, Clay: 4355, Iron: 6535, Crop: 2180, Pop: 3, CP: 77, Time: 32632},
	},
	RallyPoint: {
		{},
		{Wood: 110, Clay: 160, Iron: 90, Crop: 70, Pop: 1, CP: 1, Time: 670},
		{Wood: 140, Clay: 205, Iron: 115, Crop: 90, Pop: 1, CP: 1, Time: 870},
		{Wood: 180, Clay: 260, Iron: 145, Crop: 115, Pop: 1, CP: 2, Time: 1110},
		{Wood: 230, Clay: 335, Iron: 190, Crop: 145, Pop: 1, CP: 2, Time: 1390},
		{Wood: 295, Clay: 430, Iron: 240, Crop: 190, Pop: 1, CP: 2, Time: 1710},
		{Wood: 380, Clay: 550, Iron: 310, Crop: 240, Pop: 1, CP: 3, Time: 2090},
		{Wood: 485, Clay: 705, Iron: 395, Crop: 310, Pop: 1, CP: 4, Time: 2520},
		{Wood: 620, Clay: 900, Iron: 505, Crop: 395, Pop: 1, CP: 4, Time: 3030},
		{Wood: 795, Clay: 1155, Iron: 650, Crop: 505, Pop: 1, CP: 5, Time: 3610},
		{Wood: 1015, Clay: 1475, Iron: 830, Crop: 645, Pop: 1, CP: 6, Time: 4290},
		{Wood: 1300, Clay: 1890, Iron: 1065, Crop: 825, Pop: 2, CP: 7, Time: 5070},
		{Wood: 1660, Clay: 2420, Iron: 1360, Crop: 1060, Pop: 2, CP: 9, Time: 5980},
		{Wood: 2130, Clay: 3095, Iron: 1740, Crop: 1355, Pop: 2, CP: 11, Time: 7040},
		{Wood: 2725, Clay: 3960, Iron: 2230, Crop: 1735, Pop: 2, CP: 13, Time: 8270},
		{Wood: 3485, Clay: 5070, Iron: 2850, Crop: 2220, Pop: 2, CP: 15, Time: 9690},
		{Wood: 4460, Clay: 6490, Iron: 3650, Crop: 2840, Pop: 2, CP: 18, Time: 11340},
		{Wood: 5710, Clay: 8310, Iron: 4675, Crop: 3635, Pop: 2, CP: 22, Time: 13260},
		{Wood: 7310, Clay: 10635, Iron: 5980, Crop: 4650, Pop: 2, CP: 27, Time: 15480},
		{Wood: 9360, Clay: 13610, Iron: 7655, Crop: 5955, Pop: 2, CP: 32, Time: 18060},
		{Wood: 11980, Clay: 17420, Iron: 9800, Crop: 7620, Pop: 2, CP: 38, Time: 21040},
	},
	Marketplace: {
		{},
		{Wood: 80, Clay: 70, Iron: 120, Crop: 70, Pop: 4, CP: 4, Time: 1800},
		{Wood: 100, Clay: 90, Iron: 155, Crop: 90, Pop: 2, CP: 4, Time: 2390},
		{Wood: 130, Clay: 115, Iron: 195, Crop: 115, Pop: 2, CP: 5, Time: 3070},
		{Wood: 170, Clay: 145, Iron: 250, Crop: 145, Pop: 2, CP: 6, Time: 3860},
		{Wood: 215, Clay: 190, Iron: 320, Crop: 190, Pop: 2, CP: 7, Time: 4780},
		{Wood: 275, Clay: 240, Iron: 410, Crop: 240, Pop: 3, CP: 9, Time: 5840},
		{Wood: 350, Clay: 310, Iron: 530, Crop: 310, Pop: 3, CP: 11, Time: 7080},
		{Wood: 450, Clay: 395, Iron: 675, Crop: 395, Pop: 3, CP: 13, Time: 8510},
		{Wood: 575, Clay: 505, Iron: 865, Crop: 505, Pop: 3, CP: 15, Time: 10170},
		{Wood: 740, Clay: 645, Iron: 1105, Crop: 645, Pop: 3, CP: 19, Time: 12100},
		{Wood: 945, Clay: 825, Iron: 1415, Crop: 825, Pop: 3, CP: 22, Time: 14340},
		{Wood: 1210, Clay: 1060, Iron: 1815, Crop: 1060, Pop: 3, CP: 27, Time: 16930},
		{Wood: 1545, Clay: 1355, Iron: 2320, Crop: 1355, Pop: 3, CP: 32, Time: 19940},
		{Wood: 1980, Clay: 1735, Iron: 2970, Crop: 1735, Pop: 3, CP: 39, Time: 23430},
		{Wood: 2535, Clay: 2220, Iron: 3805, Crop: 2220, Pop: 3, CP: 46, Time: 27480},
		{Wood: 3245, Clay: 2840, Iron: 4870, Crop: 2840, Pop: 4, CP: 55, Time: 32180},
		{Wood: 4155, Clay: 3635, Iron: 6230, Crop: 3635, Pop: 4, CP: 67, Time: 37620},
		{Wood: 5315, Clay: 4650, Iron: 7975, Crop: 4650, Pop: 4, CP: 80, Time: 43940},
		{Wood: 6805, Clay: 5955, Iron: 10210, Crop: 5955, Pop: 4, CP: 96, Time: 51270},
		{Wood: 8710, Clay: 7620, Iron: 13065, Crop: 7620, Pop: 4, CP: 115, Time: 59780},
	},
	Embassy: {
		{},
		{Wood: 180, Clay: 130, Iron: 150, Crop: 80, Pop: 3, CP: 5, Time: 2000},
		{Wood: 230, Clay: 165, Iron: 190, Crop: 100, Pop: 2, CP: 6, Time: 2620},
		{Wood: 295, Clay: 215, Iron: 245, Crop: 130, Pop: 2, CP: 7, Time: 3340},
		{Wood: 375, Clay: 275, Iron: 315, Crop: 170, Pop: 2, CP: 8, Time: 4170},
		{Wood: 485, Clay: 350, Iron: 405, Crop: 215, Pop: 2, CP: 10, Time: 5140},
		{Wood: 620, Clay: 445, Iron: 515, Crop: 275, Pop: 2, CP: 12, Time: 6260},
		{Wood: 790, Clay: 570, Iron: 660, Crop: 350, Pop: 2, CP: 14, Time: 7570},
		{Wood: 1015, Clay: 730, Iron: 845, Crop: 450, Pop: 2, CP: 17, Time: 9080},
		{Wood: 1295, Clay: 935, Iron: 1080, Crop: 575, Pop: 2, CP: 21, Time: 10830},
		{Wood: 1660, Clay: 1200, Iron: 1385, Crop: 740, Pop: 2, CP: 25, Time: 12860},
		{Wood: 2125, Clay: 1535, Iron: 1770, Crop: 945, Pop: 3, CP: 30, Time: 15220},
		{Wood: 2720, Clay: 1965, Iron: 2265, Crop: 1210, Pop: 3, CP: 36, Time: 17950},
		{Wood: 3480, Clay: 2515, Iron: 2900, Crop: 1545, Pop: 3, CP: 43, Time: 21130},
		{Wood: 4455, Clay: 3220, Iron: 3715, Crop: 1980, Pop: 3, CP: 51, Time: 24810},
		{Wood: 5705, Clay: 4120, Iron: 4755, Crop: 2535, Pop: 3, CP: 62, Time: 29080},
		{Wood: 7300, Clay: 5275, Iron: 6085, Crop: 3245, Pop: 3, CP: 74, Time: 34030},
		{Wood: 9345, Clay: 6750, Iron: 7790, Crop: 4155, Pop: 3, CP: 89, Time: 39770},
		{Wood: 11965, Clay: 8640, Iron: 9970, Crop: 5315, Pop: 3, CP: 106, Time: 46440},
		{Wood: 15315, Clay: 11060, Iron: 12760, Crop: 6805, Pop: 3, CP: 128, Time: 54170},
		{Wood: 19600, Clay: 14155, Iron: 16335, Crop: 8710, Pop: 3, CP: 153, Time: 63130},
	},
	Barracks: {
		{},
		{Wood: 210, Clay: 140, Iron: 260, Crop: 120, Pop: 4, CP: 1, Time: 2000},
		{Wood: 270, Clay: 180, Iron: 335, Crop: 155, Pop: 2, CP: 1, Time: 2620},
		{Wood: 345, Clay: 230, Iron: 425, Crop: 195, Pop: 2, CP: 2, Time: 3340},
		{Wood: 440, Clay: 295, Iron: 545, Crop: 250, Pop: 2, CP: 2, Time: 4170},
		{Wood: 565, Clay: 375, Iron: 700, Crop: 320, Pop: 2, CP: 2, Time: 5140},
		{Wood: 720, Clay: 480, Iron: 895, Crop: 410, Pop: 3, CP: 3, Time: 6260},
		{Wood: 925, Clay: 615, Iron: 1145, Crop: 530, Pop: 3, CP: 4, Time: 7570},
		{Wood: 1180, Clay: 790, Iron: 1465, Crop: 675, Pop: 3, CP: 4, Time: 9080},
		{Wood: 1515, Clay: 1010, Iron: 1875, Crop: 865, Pop: 3, CP: 5, Time: 10830},
		{Wood: 1935, Clay: 1290, Iron: 2400, Crop: 1105, Pop: 3, CP: 6, Time: 12860},
		{Wood: 2480, Clay: 1655, Iron: 3070, Crop: 1415, Pop: 3, CP: 7, Time: 15220},
		{Wood: 3175, Clay: 2115, Iron: 3930, Crop: 1815, Pop: 3, CP: 9, Time: 17950},
		{Wood: 4060, Clay: 2710, Iron: 5030, Crop: 2320, Pop: 3, CP: 11, Time: 21130},
		{Wood: 5200, Clay: 3465, Iron: 6435, Crop: 2970, Pop: 3, CP: 13, Time: 24810},
		{Wood: 6655, Clay: 4435, Iron: 8240, Crop: 3805, Pop: 3, CP: 15, Time: 29080},
		{Wood: 8520, Clay: 5680, Iron: 10545, Crop: 4870, Pop: 4, CP: 18, Time: 34030},
		{Wood: 10905, Clay: 7270, Iron: 13500, Crop: 6230, Pop: 4, CP: 22, Time: 39770},
		{Wood: 13955, Clay: 9305, Iron: 17280, Crop: 7975, Pop: 4, CP: 27, Time: 46440},
		{Wood: 17865, Clay: 11910, Iron: 22120, Crop: 10210, Pop: 4, CP: 32, Time: 54170},
		{Wood: 22865, Clay: 15245, Iron: 28310, Crop: 13065, Pop: 4, CP: 38, Time: 63130},
	},
	Stable: {
		{},
		{Wood: 260, Clay: 140, Iron: 220, Crop: 100, Pop: 5, CP: 2, Time: 2200},
		{Wood: 335, Clay: 180, Iron: 280, Crop: 130, Pop: 3, CP: 3, Time: 2850},
		{Wood: 425, Clay: 230, Iron: 360, Crop: 165, Pop: 3, CP: 3, Time: 3610},
		{Wood: 545, Clay: 295, Iron: 460, Crop: 210, Pop: 3, CP: 4, Time: 4490},
		{Wood: 700, Clay: 375, Iron: 590, Crop: 270, Pop: 3, CP: 5, Time: 5500},
		{Wood: 895, Clay: 480, Iron: 755, Crop: 345, Pop: 3, CP: 6, Time: 6680},
		{Wood: 1145, Clay: 615, Iron: 970, Crop: 440, Pop: 3, CP: 7, Time: 8050},
		{Wood: 1465, Clay: 790, Iron: 1240, Crop: 565, Pop: 3, CP: 9, Time: 9640},
		{Wood: 1875, Clay: 1010, Iron: 1585, Crop: 720, Pop: 3, CP: 10, Time: 11480},
		{Wood: 2400, Clay: 1290, Iron: 2030, Crop: 920, Pop: 3, CP: 12, Time: 13620},
		{Wood: 3070, Clay: 1655, Iron: 2595, Crop: 1180, Pop: 4, CP: 15, Time: 16100},
		{Wood: 3930, Clay: 2115, Iron: 3325, Crop: 1510, Pop: 4, CP: 18, Time: 18980},
		{Wood: 5030, Clay: 2710, Iron: 4255, Crop: 1935, Pop: 4, CP: 21, Time: 22310},
		{Wood: 6435, Clay: 3465, Iron: 5445, Crop: 2475, Pop: 4, CP: 26, Time: 26180},
		{Wood: 8240, Clay: 4435, Iron: 6970, Crop: 3170, Pop: 4, CP: 31, Time: 30670},
		{Wood: 10545, Clay: 5680, Iron: 8925, Crop: 4055, Pop: 4, CP: 37, Time: 35880},
		{Wood: 13500, Clay: 7270, Iron: 11425, Crop: 5190, Pop: 4, CP: 44, Time: 41920},
		{Wood: 17280, Clay: 9305, Iron: 14620, Crop: 6645, Pop: 4, CP: 53, Time: 48930},
		{Wood: 22120, Clay: 11910, Iron: 18715, Crop: 8505, Pop: 4, CP: 64, Time: 57060},
		{Wood: 28310, Clay: 15245, Iron: 23955, Crop: 10890, Pop: 4, CP: 77, Time: 66490},
	},
	Workshop: {
		{},
		{Wood: 460, Clay: 510, Iron: 600, Crop: 320, Pop: 3, CP: 4, Time: 3000},
		{Wood: 590, Clay: 655, Iron: 770, Crop: 410, Pop: 2, CP: 4, Time: 3780},
		{Wood: 755, Clay: 835, Iron: 985, Crop: 525, Pop: 2, CP: 5, Time: 4680},
		{Wood: 965, Clay: 1070, Iron: 1260, Crop: 670, Pop: 2, CP: 6, Time: 5730},
		{Wood: 1235, Clay: 1370, Iron: 1610, Crop: 860, Pop: 2, CP: 7, Time: 6950},
		{Wood: 1580, Clay: 1750, Iron: 2060, Crop: 1100, Pop: 2, CP: 9, Time: 8360},
		{Wood: 2025, Clay: 2245, Iron: 2640, Crop: 1405, Pop: 2, CP: 11, Time: 10000},
		{Wood: 2590, Clay: 2870, Iron: 3380, Crop: 1800, Pop: 2, CP: 13, Time: 11900},
		{Wood: 3315, Clay: 3675, Iron: 4325, Crop: 2305, Pop: 2, CP: 15, Time: 14110},
		{Wood: 4245, Clay: 4705, Iron: 5535, Crop: 2950, Pop: 2, CP: 19, Time: 16660},
		{Wood: 5430, Clay: 6020, Iron: 7085, Crop: 3780, Pop: 3, CP: 22, Time: 19630},
		{Wood: 6950, Clay: 7705, Iron: 9065, Crop: 4835, Pop: 3, CP: 27, Time: 23070},
		{Wood: 8900, Clay: 9865, Iron: 11605, Crop: 6190, Pop: 3, CP: 32, Time: 27060},
		{Wood: 11390, Clay: 12625, Iron: 14855, Crop: 7925, Pop: 3, CP: 39, Time: 31690},
		{Wood: 14580, Clay: 16165, Iron: 19015, Crop: 10140, Pop: 3, CP: 46, Time: 37060},
		{Wood: 18660, Clay: 20690, Iron: 24340, Crop: 12980, Pop: 3, CP: 55, Time: 43290},
		{Wood: 23885, Clay: 26480, Iron: 31155, Crop: 16615, Pop: 3, CP: 67, Time: 50520},
		{Wood: 30570, Clay: 33895, Iron: 39875, Crop: 21270, Pop: 3, CP: 80, Time: 58900},
		{Wood: 39130, Clay: 43385, Iron: 51040, Crop: 27225, Pop: 3, CP: 96, Time: 68630},
		{Wood: 50090, Clay: 55535, Iron: 65335, Crop: 34845, Pop: 3, CP: 115, Time: 79910},
	},
	Academy: {
		{},
		{Wood: 220, Clay: 160, Iron: 90, Crop: 40, Pop: 4, CP: 5, Time: 2000},
		{Wood: 280, Clay: 205, Iron: 115, Crop: 50, Pop: 2, CP: 6, Time: 2620},
		{Wood: 360, Clay: 260, Iron: 145, Crop: 65, Pop: 2, CP: 7, Time: 3340},
		{Wood: 460, Clay: 335, Iron: 190, Crop: 85, Pop: 2, CP: 8, Time: 4170},
		{Wood: 590, Clay: 430, Iron: 240, Crop: 105, Pop: 2, CP: 10, Time: 5140},
		{Wood: 755, Clay: 550, Iron: 310, Crop: 135, Pop: 3, CP: 12, Time: 6260},
		{Wood: 970, Clay: 705, Iron: 395, Crop: 175, Pop: 3, CP: 14, Time: 7570},
		{Wood: 1240, Clay: 900, Iron: 505, Crop: 225, Pop: 3, CP: 17, Time: 9080},
		{Wood: 1585, Clay: 1155, Iron: 650, Crop: 290, Pop: 3, CP: 21, Time: 10830},
		{Wood: 2030, Clay: 1475, Iron: 830, Crop: 370, Pop: 3, CP: 25, Time: 12860},
		{Wood: 2595, Clay: 1890, Iron: 1065, Crop: 470, Pop: 3, CP: 30, Time: 15220},
		{Wood: 3325, Clay: 2420, Iron: 1360, Crop: 605, Pop: 3, CP: 36, Time: 17950},
		{Wood: 4255, Clay: 3095, Iron: 1740, Crop: 775, Pop: 3, CP: 43, Time: 21130},
		{Wood: 5445, Clay: 3960, Iron: 2230, Crop: 990, Pop: 3, CP: 51, Time: 24810},
		{Wood: 6970, Clay: 5070, Iron: 2850, Crop: 1270, Pop: 3, CP: 62, Time: 29080},
		{Wood: 8925, Clay: 6490, Iron: 3650, Crop: 1625, Pop: 4, CP: 74, Time: 34030},
		{Wood: 11425, Clay: 8310, Iron: 4675, Crop: 2075, Pop: 4, CP: 89, Time: 39770},
		{Wood: 14620, Clay: 10635, Iron: 5980, Crop: 2660, Pop: 4, CP: 106, Time: 46440},
		{Wood: 18715, Clay: 13610, Iron: 7655, Crop: 3405, Pop: 4, CP: 128, Time: 54170},
		{Wood: 23955, Clay: 17420, Iron: 9800, Crop: 4355, Pop: 4, CP: 153, Time: 63134},
	},
	Cranny: {
		{},
		{Wood: 40, Clay: 50, Iron: 30, Crop: 10, Pop: 0, CP: 1, Time: 750},
		{Wood: 50, Clay: 65, Iron: 40, Crop: 15, Pop: 0, CP: 1, Time: 1170},
		{Wood: 65, Clay: 80, Iron: 50, Crop: 15, Pop: 0, CP: 2, Time: 1660},
		{Wood: 85, Clay: 105, Iron: 65, Crop: 20, Pop: 0, CP: 2, Time: 2220},
		{Wood: 105, Clay: 135, Iron: 80, Crop: 25, Pop: 0, CP: 2, Time: 2880},
		{Wood: 135, Clay: 170, Iron: 105, Crop: 35, Pop: 1, CP: 3, Time: 3640},
		{Wood: 175, Clay: 220, Iron: 130, Crop: 45, Pop: 1, CP: 4, Time: 4520},
		{Wood: 225, Clay: 280, Iron: 170, Crop: 55, Pop: 1, CP: 4, Time: 5540},
		{Wood: 290, Clay: 360, Iron: 215, Crop: 70, Pop: 1, CP: 5, Time: 6730},
		{Wood: 370, Clay: 460, Iron: 275, Crop: 90, Pop: 1, CP: 6, Time: 8110},
	},
	TownHall: {
		{},
		{Wood: 1250, Clay: 1110, Iron: 1260, Crop: 600, Pop: 4, CP: 6, Time: 12500},
		{Wood: 1600, Clay: 1420, Iron: 1615, Crop: 770, Pop: 2, CP: 7, Time: 14800},
		{Wood: 2050, Clay: 1820, Iron: 2065, Crop: 985, Pop: 2, CP: 9, Time: 17468},
		{Wood: 2620, Clay: 2330, Iron: 2640, Crop: 1260, Pop: 2, CP: 10, Time: 20563},
		{Wood: 3355, Clay: 2980, Iron: 3380, Crop: 1610, Pop: 2, CP: 12, Time: 24153},
		{Wood: 4295, Clay: 3815, Iron: 4330, Crop: 2060, Pop: 3, CP: 15, Time: 28317},
		{Wood: 5500, Clay: 4880, Iron: 5540, Crop: 2640, Pop: 3, CP: 18, Time: 33148},
		{Wood: 7035, Clay: 6250, Iron: 7095, Crop: 3380, Pop: 3, CP: 21, Time: 38752},
		{Wood: 9005, Clay: 8000, Iron: 9080, Crop: 4325, Pop: 3, CP: 26, Time: 45252},
		{Wood: 11530, Clay: 10240, Iron: 11620, Crop: 5535, Pop: 3, CP: 31, Time: 52793},
		{Wood: 14755, Clay: 13105, Iron: 14875, Crop: 7085, Pop: 3, CP: 37, Time: 61539},
		{Wood: 18890, Clay: 16775, Iron: 19040, Crop: 9065, Pop: 3, CP: 45, Time: 71686},
		{Wood: 24180, Clay: 21470, Iron: 24370, Crop: 11605, Pop: 3, CP: 53, Time: 83455},
		{Wood: 30950, Clay: 27480, Iron: 31195, Crop: 14855, Pop: 3, CP: 64, Time: 97108},
		{Wood: 39615, Clay: 35175, Iron: 39930, Crop: 19015, Pop: 3, CP: 77, Time: 112946},
		{Wood: 50705, Clay: 45025, Iron: 51110, Crop: 24340, Pop: 4, CP: 92, Time: 131317},
		{Wood: 64905, Clay: 57635, Iron: 65425, Crop: 31155, Pop: 4, CP: 111, Time: 152628},
		{Wood: 83075, Clay: 73770, Iron: 83740, Crop: 39875, Pop: 4, CP: 133, Time: 177348},
		{Wood: 106340, Clay: 94430, Iron: 107190, Crop: 51040, Pop: 4, CP: 160, Time: 206024},
		{Wood: 136115, Clay: 120870, Iron: 137200, Crop: 65335, Pop: 4, CP: 192, Time: 239287},
	},
	Residence: {
		{},
		{Wood: 580, Clay: 460, Iron: 350, Crop: 180, Pop: 1, CP: 2, Time: 2000},
		{Wood: 740, Clay: 590, Iron: 450, Crop: 230, Pop: 1, CP: 3, Time: 2620},
		{Wood: 950, Clay: 755, Iron: 575, Crop: 295, Pop: 1, CP: 3, Time: 3340},
		{Wood: 1215, Clay: 965, Iron: 735, Crop: 375, Pop: 1, CP: 4, Time: 4170},
		{Wood: 1555, Clay: 1235, Iron: 940, Crop: 485, Pop: 1, CP: 5, Time: 5140},
		{Wood: 1995, Clay: 1580, Iron: 1205, Crop: 620, Pop: 1, CP: 6, Time: 6260},
		{Wood: 2550, Clay: 2025, Iron: 1540, Crop: 790, Pop: 1, CP: 7, Time: 7570},
		{Wood: 3265, Clay: 2590, Iron: 1970, Crop: 1015, Pop: 1, CP: 9, Time: 9080},
		{Wood: 4180, Clay: 3315, Iron: 2520, Crop: 1295, Pop: 1, CP: 10, Time: 10830},
		{Wood: 5350, Clay: 4245, Iron: 3230, Crop: 1660, Pop: 1, CP: 12, Time: 12860},
		{Wood: 6845, Clay: 5430, Iron: 4130, Crop: 2125, Pop: 2, CP: 15, Time: 15220},
		{Wood: 8765, Clay: 6950, Iron: 5290, Crop: 2720, Pop: 2, CP: 18, Time: 17950},
		{Wood: 11220, Clay: 8900, Iron: 6770, Crop: 3480, Pop: 2, CP: 21, Time: 21130},
		{Wood: 14360, Clay: 11390, Iron: 8665, Crop: 4455, Pop: 2, CP: 26, Time: 24810},
		{Wood: 18380, Clay: 14580, Iron: 11090, Crop: 5705, Pop: 2, CP: 31, Time: 29080},
		{Wood: 23530, Clay: 18660, Iron: 14200, Crop: 7300, Pop: 2, CP: 37, Time: 34030},
		{Wood: 30115, Clay: 23885, Iron: 18175, Crop: 9345, Pop: 2, CP: 44, Time: 39770},
		{Wood: 38550, Clay: 30570, Iron: 23260, Crop: 11965, Pop: 2, CP: 53, Time: 46440},
		{Wood: 49340, Clay: 39130, Iron: 29775, Crop: 15315, Pop: 2, CP: 64, Time: 54170},
		{Wood: 63155, Clay: 50090, Iron: 38110, Crop: 19600, Pop: 2, CP: 77, Time: 63130},
	},
	Palace: {
		{},
		{Wood: 550, Clay: 800, Iron: 750, Crop: 250, Pop: 1, CP: 6, Time: 5000},
		{Wood: 705, Clay: 1025, Iron: 960, Crop: 320, Pop: 1, CP: 7, Time: 6100},
		{Wood: 900, Clay: 1310, Iron: 1230, Crop: 410, Pop: 1, CP: 9, Time: 7380},
		{Wood: 1155, Clay: 1680, Iron: 1575, Crop: 525, Pop: 1, CP: 10, Time: 8860},
		{Wood: 1475, Clay: 2145, Iron: 2015, Crop: 670, Pop: 1, CP: 12, Time: 10570},
		{Wood: 1890, Clay: 2750, Iron: 2575, Crop: 860, Pop: 1, CP: 15, Time: 12560},
		{Wood: 2420, Clay: 3520, Iron: 3300, Crop: 1100, Pop: 1, CP: 18, Time: 14880},
		{Wood: 3095, Clay: 4505, Iron: 4220, Crop: 1405, Pop: 1, CP: 21, Time: 17560},
		{Wood: 3965, Clay: 5765, Iron: 5405, Crop: 1800, Pop: 1, CP: 26, Time: 20660},
		{Wood: 5075, Clay: 7380, Iron: 6920, Crop: 2305, Pop: 1, CP: 31, Time: 24270},
		{Wood: 6495, Clay: 9445, Iron: 8855, Crop: 2950, Pop: 2, CP: 37, Time: 28450},
		{Wood: 8310, Clay: 12090, Iron: 11335, Crop: 3780, Pop: 2, CP: 45, Time: 33306},
		{Wood: 10640, Clay: 15475, Iron: 14505, Crop: 4835, Pop: 2, CP: 53, Time: 38935},
		{Wood: 13615, Clay: 19805, Iron: 18570, Crop: 6190, Pop: 2, CP: 64, Time: 45465},
		{Wood: 17430, Clay: 25355, Iron: 23770, Crop: 7925, Pop: 2, CP: 77, Time: 53039},
		{Wood: 22310, Clay: 32450, Iron: 30425, Crop: 10140, Pop: 2, CP: 92, Time: 61825},
		{Wood: 28560, Clay: 41540, Iron: 38940, Crop: 12980, Pop: 2, CP: 111, Time: 72018},
		{Wood: 36555, Clay: 53170, Iron: 49845, Crop: 16615, Pop: 2, CP: 133, Time: 83840},
		{Wood: 46790, Clay: 68055, Iron: 63805, Crop: 21270, Pop: 2, CP: 160, Time: 97555},
		{Wood: 59890, Clay: 87110, Iron: 81675, Crop: 27225, Pop: 2, CP: 192, Time: 113464},
	},
	Treasury: {
		{},
		{Wood: 2880, Clay: 2740, Iron: 2580, Crop: 990, Pop: 4, CP: 7, Time: 8000},
		{Wood: 3630, Clay: 3450, Iron: 3250, Crop: 1245, Pop: 2, CP: 9, Time: 9580},
		{Wood: 4570, Clay: 4350, Iron: 4095, Crop: 1570, Pop: 2, CP: 10, Time: 11410},
		{Wood: 5760, Clay: 5480, Iron: 5160, Crop: 1980, Pop: 2, CP: 12, Time: 13540},
		{Wood: 7260, Clay: 6905, Iron: 6505, Crop: 2495, Pop: 2, CP: 15, Time: 16010},
		{Wood: 9145, Clay: 8700, Iron: 8195, Crop: 3145, Pop: 3, CP: 18, Time: 18870},
		{Wood: 11525, Clay: 10965, Iron: 10325, Crop: 3960, Pop: 3, CP: 21, Time: 22180},
		{Wood: 14520, Clay: 13815, Iron: 13010, Crop: 4990, Pop: 3, CP: 26, Time: 26030},
		{Wood: 18295, Clay: 17405, Iron: 16390, Crop: 6290, Pop: 3, CP: 31, Time: 30500},
		{Wood: 23055, Clay: 21930, Iron: 20650, Crop: 7925, Pop: 3, CP: 37, Time: 35680},
		{Wood: 29045, Clay: 27635, Iron: 26020, Crop: 9985, Pop: 3, CP: 45, Time: 41690},
		{Wood: 36600, Clay: 34820, Iron: 32785, Crop: 12580, Pop: 3, CP: 53, Time: 48660},
		{Wood: 46115, Clay: 43875, Iron: 41310, Crop: 15850, Pop: 3, CP: 64, Time: 56740},
		{Wood: 58105, Clay: 55280, Iron: 52050, Crop: 19975, Pop: 3, CP: 77, Time: 66120},
		{Wood: 73210, Clay: 69655, Iron: 65585, Crop: 25165, Pop: 3, CP: 92, Time: 77000},
		{Wood: 92245, Clay: 87760, Iron: 82640, Crop: 31710, Pop: 4, CP: 111, Time: 89620},
		{Wood: 116230, Clay: 110580, Iron: 104125, Crop: 39955, Pop: 4, CP: 133, Time: 104260},
		{Wood: 146450, Clay: 139330, Iron: 131195, Crop: 50340, Pop: 4, CP: 160, Time: 121240},
		{Wood: 184530, Clay: 175560, Iron: 165305, Crop: 63430, Pop: 4, CP: 192, Time: 140940},
		{Wood: 232505, Clay: 221205, Iron: 208285, Crop: 79925, Pop: 4, CP: 230, Time: 163790},
	},
	TradeOffice: {
		{},
		{Wood: 1400, Clay: 1330, Iron: 1200, Crop: 400, Pop: 3, CP: 4, Time: 3000},
		{Wood: 1790, Clay: 1700, Iron: 1535, Crop: 510, Pop: 2, CP: 4, Time: 3780},
		{Wood: 2295, Clay: 2180, Iron: 1965, Crop: 655, Pop: 2, CP: 5, Time: 4680},
		{Wood: 2935, Clay: 2790, Iron: 2515, Crop: 840, Pop: 2, CP: 6, Time: 5730},
		{Wood: 3760, Clay: 3570, Iron: 3220, Crop: 1075, Pop: 2, CP: 7, Time: 6950},
		{Wood: 4810, Clay: 4570, Iron: 4125, Crop: 1375, Pop: 2, CP: 9, Time: 8360},
		{Wood: 6155, Clay: 5850, Iron: 5280, Crop: 1760, Pop: 2, CP: 11, Time: 10000},
		{Wood: 7880, Clay: 7485, Iron: 6755, Crop: 2250, Pop: 2, CP: 13, Time: 11900},
		{Wood: 10090, Clay: 9585, Iron: 8645, Crop: 2880, Pop: 2, CP: 15, Time: 14110},
		{Wood: 12915, Clay: 12265, Iron: 11070, Crop: 3690, Pop: 2, CP: 19, Time: 16660},
		{Wood: 16530, Clay: 15700, Iron: 14165, Crop: 4720, Pop: 3, CP: 22, Time: 19630},
		{Wood: 21155, Clay: 20100, Iron: 18135, Crop: 6045, Pop: 3, CP: 27, Time: 23070},
		{Wood: 27080, Clay: 25725, Iron: 23210, Crop: 7735, Pop: 3, CP: 32, Time: 27060},
		{Wood: 34660, Clay: 32930, Iron: 29710, Crop: 9905, Pop: 3, CP: 39, Time: 31690},
		{Wood: 44370, Clay: 42150, Iron: 38030, Crop: 12675, Pop: 3, CP: 46, Time: 37060},
		{Wood: 56790, Clay: 53950, Iron: 48680, Crop: 16225, Pop: 3, CP: 55, Time: 43290},
		{Wood: 72690, Clay: 69060, Iron: 62310, Crop: 20770, Pop: 3, CP: 67, Time: 50520},
		{Wood: 93045, Clay: 88395, Iron: 79755, Crop: 26585, Pop: 3, CP: 80, Time: 58900},
		{Wood: 119100, Clay: 113145, Iron: 102085, Crop: 34030, Pop: 3, CP: 96, Time: 68630},
		{Wood: 152445, Clay: 144825, Iron: 130670, Crop: 43555, Pop: 3, CP: 115, Time: 79910},
	},
	GreatBarracks: {
		{},
		{Wood: 630, Clay: 420, Iron: 780, Crop: 360, Pop: 4, CP: 1, Time: 2000},
		{Wood: 805, Clay: 540, Iron: 1000, Crop: 460, Pop: 2, CP: 1, Time: 2620},
		{Wood: 1035, Clay: 690, Iron: 1275, Crop: 585, Pop: 2, CP: 2, Time: 3340},
		{Wood: 1320, Clay: 885, Iron: 1635, Crop: 750, Pop: 2, CP: 2, Time: 4170},
		{Wood: 1695, Clay: 1125, Iron: 2100, Crop: 960, Pop: 2, CP: 2, Time: 5140},
		{Wood: 2160, Clay: 1440, Iron: 2685, Crop: 1230, Pop: 3, CP: 3, Time: 6260},
		{Wood: 2775, Clay: 1845, Iron: 3435, Crop: 1590, Pop: 3, CP: 4, Time: 7570},
		{Wood: 3540, Clay: 2370, Iron: 4395, Crop: 2025, Pop: 3, CP: 4, Time: 9080},
		{Wood: 4545, Clay: 3030, Iron: 5625, Crop: 2595, Pop: 3, CP: 5, Time: 10830},
		{Wood: 5805, Clay: 3870, Iron: 7200, Crop: 3315, Pop: 3, CP: 6, Time: 12860},
		{Wood: 7460, Clay: 4965, Iron: 9210, Crop: 4245, Pop: 3, CP: 7, Time: 15220},
		{Wood: 9525, Clay: 6345, Iron: 11790, Crop: 5445, Pop: 3, CP: 9, Time: 17950},
		{Wood: 12180, Clay: 8130, Iron: 15090, Crop: 6960, Pop: 3, CP: 11, Time: 21130},
		{Wood: 15600, Clay: 10395, Iron: 19305, Crop: 8910, Pop: 3, CP: 13, Time: 24810},
		{Wood: 19965, Clay: 13305, Iron: 24720, Crop: 11415, Pop: 3, CP: 15, Time: 29080},
		{Wood: 25560, Clay: 17040, Iron: 31635, Crop: 14610, Pop: 4, CP: 18, Time: 34030},
		{Wood: 32715, Clay: 21810, Iron: 40500, Crop: 18690, Pop: 4, CP: 22, Time: 39770},
		{Wood: 41870, Clay: 27915, Iron: 51840, Crop: 23925, Pop: 4, CP: 27, Time: 46440},
		{Wood: 53595, Clay: 35730, Iron: 66360, Crop: 30630, Pop: 4, CP: 32, Time: 54170},
		{Wood: 68595, Clay: 45735, Iron: 84930, Crop: 39195, Pop: 4, CP: 38, Time: 63130},
	},
	GreatStable: {
		{},
		{Wood: 780, Clay: 420, Iron: 660, Crop: 300, Pop: 5, CP: 2, Time: 2200},
		{Wood: 1000, Clay: 540, Iron: 845, Crop: 385, Pop: 3, CP: 3, Time: 2850},
		{Wood: 1280, Clay: 690, Iron: 1080, Crop: 490, Pop: 3, CP: 3, Time: 3610},
		{Wood: 1635, Clay: 880, Iron: 1385, Crop: 630, Pop: 3, CP: 4, Time: 4490},
		{Wood: 2095, Clay: 1125, Iron: 1770, Crop: 805, Pop: 3, CP: 5, Time: 5500},
		{Wood: 2680, Clay: 1445, Iron: 2270, Crop: 1030, Pop: 3, CP: 6, Time: 6680},
		{Wood: 3430, Clay: 1845, Iron: 2905, Crop: 1320, Pop: 3, CP: 7, Time: 8050},
		{Wood: 4390, Clay: 2365, Iron: 3715, Crop: 1690, Pop: 3, CP: 9, Time: 9640},
		{Wood: 5620, Clay: 3025, Iron: 4755, Crop: 2160, Pop: 3, CP: 10, Time: 11480},
		{Wood: 7195, Clay: 3875, Iron: 6085, Crop: 2765, Pop: 3, CP: 12, Time: 13620},
		{Wood: 9210, Clay: 4960, Iron: 7790, Crop: 3540, Pop: 4, CP: 15, Time: 16100},
		{Wood: 11785, Clay: 6345, Iron: 9975, Crop: 4535, Pop: 4, CP: 18, Time: 18980},
		{Wood: 15085, Clay: 8125, Iron: 12765, Crop: 5805, Pop: 4, CP: 21, Time: 22310},
		{Wood: 19310, Clay: 10400, Iron: 16340, Crop: 7430, Pop: 4, CP: 26, Time: 26180},
		{Wood: 24720, Clay: 13310, Iron: 20915, Crop: 9505, Pop: 4, CP: 31, Time: 30670},
		{Wood: 31640, Clay: 17035, Iron: 26775, Crop: 12170, Pop: 4, CP: 37, Time: 35880},
		{Wood: 40500, Clay: 21810, Iron: 34270, Crop: 15575, Pop: 4, CP: 44, Time: 41920},
		{Wood: 51840, Clay: 27915, Iron: 43865, Crop: 19940, Pop: 4, CP: 53, Time: 48930},
		{Wood: 66355, Clay: 35730, Iron: 56145, Crop: 25520, Pop: 4, CP: 64, Time: 57060},
		{Wood: 84935, Clay: 45735, Iron: 71870, Crop: 32665, Pop: 4, CP: 77, Time: 66490},
	},
	CityWall: {
		{},
		{Wood: 70, Clay: 90, Iron: 170, Crop: 70, Pop: 0, CP: 1, Time: 2000},
		{Wood: 90, Clay: 115, Iron: 220, Crop: 90, Pop: 0, CP: 1, Time: 2620},
		{Wood: 115, Clay: 145, Iron: 280, Crop: 115, Pop: 0, CP: 2, Time: 3340},
		{Wood: 145, Clay: 190, Iron: 355, Crop: 145, Pop: 0, CP: 2, Time: 4170},
		{Wood: 190, Clay: 240, Iron: 455, Crop: 190, Pop: 0, CP: 2, Time: 5140},
		{Wood: 240, Clay: 310, Iron: 585, Crop: 240, Pop: 1, CP: 3, Time: 6260},
		{Wood: 310, Clay: 395, Iron: 750, Crop: 310, Pop: 1, CP: 4, Time: 7570},
		{Wood: 395, Clay: 505, Iron: 955, Crop: 395, Pop: 1, CP: 4, Time: 9080},
		{Wood: 505, Clay: 650, Iron: 1225, Crop: 505, Pop: 1, CP: 5, Time: 10830},
		{Wood: 645, Clay: 830, Iron: 1570, Crop: 645, Pop: 1, CP: 6, Time: 12860},
		{Wood: 825, Clay: 1065, Iron: 2005, Crop: 825, Pop: 1, CP: 7, Time: 15220},
		{Wood: 1060, Clay: 1360, Iron: 2570, Crop: 1060, Pop: 1, CP: 9, Time: 17950},
		{Wood: 1355, Clay: 1740, Iron: 3290, Crop: 1355, Pop: 1, CP: 11, Time: 21130},
		{Wood: 1735, Clay: 2230, Iron: 4210, Crop: 1735, Pop: 1, CP: 13, Time: 24810},
		{Wood: 2220, Clay: 2850, Iron: 5390, Crop: 2220, Pop: 1, CP: 15, Time: 29080},
		{Wood: 2840, Clay: 3650, Iron: 6895, Crop: 2840, Pop: 2, CP: 18, Time: 34030},
		{Wood: 3635, Clay: 4675, Iron: 8825, Crop: 3635, Pop: 2, CP: 22, Time: 39770},
		{Wood: 4650, Clay: 5980, Iron: 11300, Crop: 4650, Pop: 2, CP: 27, Time: 46440},
		{Wood: 5955, Clay: 7655, Iron: 14460, Crop: 5955, Pop: 2, CP: 32, Time: 54170},
		{Wood: 7620, Clay: 9800, Iron: 18510, Crop: 7620, Pop: 2, CP: 38, Time: 63130},
	},
	EarthWall: {
		{},
		{Wood: 120, Clay: 200, Iron: 0, Crop: 80, Pop: 0, CP: 1, Time: 2000},
		{Wood: 155, Clay: 255, Iron: 0, Crop: 100, Pop: 0, CP: 1, Time: 2620},
		{Wood: 195, Clay: 330, Iron: 0, Crop: 130, Pop: 0, CP: 2, Time: 3340},
		{Wood: 250, Clay: 420, Iron: 0, Crop: 170, Pop: 0, CP: 2, Time: 4170},
		{Wood: 320, Clay: 535, Iron: 0, Crop: 215, Pop: 0, CP: 2, Time: 5140},
		{Wood: 410, Clay: 685, Iron: 0, Crop: 275, Pop: 1, CP: 3, Time: 6260},
		{Wood: 530, Clay: 880, Iron: 0, Crop: 350, Pop: 1, CP: 4, Time: 7570},
		{Wood: 675, Clay: 1125, Iron: 0, Crop: 450, Pop: 1, CP: 4, Time: 9080},
		{Wood: 865, Clay: 1440, Iron: 0, Crop: 575, Pop: 1, CP: 5, Time: 10830},
		{Wood: 1105, Clay: 1845, Iron: 0, Crop: 740, Pop: 1, CP: 6, Time: 12860},
		{Wood: 1415, Clay: 2360, Iron: 0, Crop: 945, Pop: 1, CP: 7, Time: 15220},
		{Wood: 1815, Clay: 3020, Iron: 0, Crop: 1210, Pop: 1, CP: 9, Time: 17950},
		{Wood: 2320, Clay: 3870, Iron: 0, Crop: 1545, Pop: 1, CP: 11, Time: 21130},
		{Wood: 2970, Clay: 4950, Iron: 0, Crop: 1980, Pop: 1, CP: 13, Time: 24810},
		{Wood: 3805, Clay: 6340, Iron: 0, Crop: 2535, Pop: 1, CP: 15, Time: 29080},
		{Wood: 4870, Clay: 8115, Iron: 0, Crop: 3245, Pop: 2, CP: 18, Time: 34030},
		{Wood: 6230, Clay: 10385, Iron: 0, Crop: 4155, Pop: 2, CP: 22, Time: 39770},
		{Wood: 7975, Clay: 13290, Iron: 0, Crop: 5315, Pop: 2, CP: 27, Time: 46440},
		{Wood: 10210, Clay: 17015, Iron: 0, Crop: 6805, Pop: 2, CP: 32, Time: 54170},
		{Wood: 13065, Clay: 21780, Iron: 0, Crop: 8710, Pop: 2, CP: 38, Time: 63130},
	},
	Palisade: {
		{},
		{Wood: 160, Clay: 100, Iron: 80, Crop: 60, Pop: 0, CP: 1, Time: 2000},
		{Wood: 205, Clay: 130, Iron: 100, Crop: 75, Pop: 0, CP: 1, Time: 2620},
		{Wood: 260, Clay: 165, Iron: 130, Crop: 100, Pop: 0, CP: 2, Time: 3340},
		{Wood: 335, Clay: 210, Iron: 170, Crop: 125, Pop: 0, CP: 2, Time: 4170},
		{Wood: 430, Clay: 270, Iron: 215, Crop: 160, Pop: 0, CP: 2, Time: 5140},
		{Wood: 550, Clay: 345, Iron: 275, Crop: 205, Pop: 1, CP: 3, Time: 6260},
		{Wood: 705, Clay: 440, Iron: 350, Crop: 265, Pop: 1, CP: 4, Time: 7570},
		{Wood: 900, Clay: 565, Iron: 450, Crop: 340, Pop: 1, CP: 4, Time: 9080},
		{Wood: 1155, Clay: 720, Iron: 575, Crop: 430, Pop: 1, CP: 5, Time: 10830},
		{Wood: 1475, Clay: 920, Iron: 740, Crop: 555, Pop: 1, CP: 6, Time: 12860},
		{Wood: 1890, Clay: 1180, Iron: 945, Crop: 710, Pop: 1, CP: 7, Time: 15220},
		{Wood: 2420, Clay: 1510, Iron: 1210, Crop: 905, Pop: 1, CP: 9, Time: 17950},
		{Wood: 3095, Clay: 1935, Iron: 1545, Crop: 1160, Pop: 1, CP: 11, Time: 21130},
		{Wood: 3960, Clay: 2475, Iron: 1980, Crop: 1485, Pop: 1, CP: 13, Time: 24810},
		{Wood: 5070, Clay: 3170, Iron: 2535, Crop: 1900, Pop: 1, CP: 15, Time: 29080},
		{Wood: 6490, Clay: 4055, Iron: 3245, Crop: 2435, Pop: 2, CP: 18, Time: 34030},
		{Wood: 8310, Clay: 5190, Iron: 4155, Crop: 3115, Pop: 2, CP: 22, Time: 39770},
		{Wood: 10635, Clay: 6645, Iron: 5315, Crop: 3990, Pop: 2, CP: 27, Time: 46440},
		{Wood: 13610, Clay: 8505, Iron: 6805, Crop: 5105, Pop: 2, CP: 32, Time: 54170},
		{Wood: 17420, Clay: 10890, Iron: 8710, Crop: 6535, Pop: 2, CP: 38, Time: 63130},
	},
	StonemasonsLodge: {
		{},
		{Wood: 155, Clay: 130, Iron: 125, Crop: 70, Pop: 2, CP: 1, Time: 2200},
		{Wood: 200, Clay: 165, Iron: 160, Crop: 90, Pop: 1, CP: 1, Time: 3150},
		{Wood: 255, Clay: 215, Iron: 205, Crop: 115, Pop: 1, CP: 2, Time: 4260},
		{Wood: 325, Clay: 275, Iron: 260, Crop: 145, Pop: 1, CP: 2, Time: 5540},
		{Wood: 415, Clay: 350, Iron: 335, Crop: 190, Pop: 1, CP: 2, Time: 7020},
		{Wood: 535, Clay: 445, Iron: 430, Crop: 240, Pop: 2, CP: 3, Time: 8750},
		{Wood: 680, Clay: 570, Iron: 550, Crop: 310, Pop: 2, CP: 4, Time: 10750},
		{Wood: 875, Clay: 730, Iron: 705, Crop: 395, Pop: 2, CP: 4, Time: 13070},
		{Wood: 1115, Clay: 935, Iron: 900, Crop: 505, Pop: 2, CP: 5, Time: 15760},
		{Wood: 1430, Clay: 1200, Iron: 1155, Crop: 645, Pop: 2, CP: 6, Time: 18880},
		{Wood: 1830, Clay: 1535, Iron: 1475, Crop: 825, Pop: 2, CP: 7, Time: 22500},
		{Wood: 2340, Clay: 1965, Iron: 1890, Crop: 1060, Pop: 2, CP: 9, Time: 26700},
		{Wood: 3000, Clay: 2515, Iron: 2420, Crop: 1355, Pop: 2, CP: 11, Time: 31570},
		{Wood: 3840, Clay: 3220, Iron: 3095, Crop: 1735, Pop: 2, CP: 13, Time: 37220},
		{Wood: 4910, Clay: 4120, Iron: 3960, Crop: 2220, Pop: 2, CP: 15, Time: 43780},
		{Wood: 6290, Clay: 5275, Iron: 5070, Crop: 2840, Pop: 3, CP: 18, Time: 51380},
		{Wood: 8050, Clay: 6750, Iron: 6490, Crop: 3635, Pop: 3, CP: 22, Time: 60200},
		{Wood: 10300, Clay: 8640, Iron: 8310, Crop: 4650, Pop: 3, CP: 27, Time: 70430},
		{Wood: 13185, Clay: 11060, Iron: 10635, Crop: 5955, Pop: 3, CP: 32, Time: 82300},
		{Wood: 16880, Clay: 14155, Iron: 13610, Crop: 7620, Pop: 3, CP: 38, Time: 96070},
	},
	Brewery: {
		{},
		{Wood: 1460, Clay: 930, Iron: 1250, Crop: 1740, Pop: 6, CP: 5, Time: 8000},
		{Wood: 2045, Clay: 1300, Iron: 1750, Crop: 2435, Pop: 3, CP: 6, Time: 9880},
		{Wood: 2860, Clay: 1825, Iron: 2450, Crop: 3410, Pop: 3, CP: 7, Time: 12060},
		{Wood: 4005, Clay: 2550, Iron: 3430, Crop: 4775, Pop: 3, CP: 8, Time: 14590},
		{Wood: 5610, Clay: 3575, Iron: 4800, Crop: 6685, Pop: 3, CP: 10, Time: 17530},
		{Wood: 7850, Clay: 5000, Iron: 6725, Crop: 9360, Pop: 4, CP: 12, Time: 20930},
		{Wood: 10995, Clay: 7000, Iron: 9410, Crop: 13100, Pop: 4, CP: 14, Time: 24880},
		{Wood: 15390, Clay: 9805, Iron: 13175, Crop: 18340, Pop: 4, CP: 17, Time: 29460},
		{Wood: 21545, Clay: 13725, Iron: 18445, Crop: 25680, Pop: 4, CP: 21, Time: 34770},
		{Wood: 30165, Clay: 19215, Iron: 25825, Crop: 35950, Pop: 4, CP: 25, Time: 40930},
	},
	Trapper: {
		{},
		{Wood: 100, Clay: 100, Iron: 100, Crop: 100, Pop: 4, CP: 1, Time: 2000},
		{Wood: 130, Clay: 130, Iron: 130, Crop: 130, Pop: 2, CP: 1, Time: 2320},
		{Wood: 165, Clay: 165, Iron: 165, Crop: 165, Pop: 2, CP: 2, Time: 2690},
		{Wood: 210, Clay: 210, Iron: 210, Crop: 210, Pop: 2, CP: 2, Time: 3120},
		{Wood: 270, Clay: 270, Iron: 270, Crop: 270, Pop: 2, CP: 2, Time: 3620},
		{Wood: 345, Clay: 345, Iron: 345, Crop: 345, Pop: 3, CP: 3, Time: 4200},
		{Wood: 440, Clay: 440, Iron: 440, Crop: 440, Pop: 3, CP: 4, Time: 4870},
		{Wood: 565, Clay: 565, Iron: 565, Crop: 565, Pop: 3, CP: 4, Time: 5650},
		{Wood: 720, Clay: 720, Iron: 720, Crop: 720, Pop: 3, CP: 5, Time: 6560},
		{Wood: 920, Clay: 920, Iron: 920, Crop: 920, Pop: 3, CP: 6, Time: 7610},
		{Wood: 1180, Clay: 1180, Iron: 1180, Crop: 1180, Pop: 3, CP: 7, Time: 8820},
		{Wood: 1510, Clay: 1510, Iron: 1510, Crop: 1510, Pop: 3, CP: 9, Time: 10230},
		{Wood: 1935, Clay: 1935, Iron: 1935, Crop: 1935, Pop: 3, CP: 11, Time: 11870},
		{Wood: 2475, Clay: 2475, Iron: 2475, Crop: 2475, Pop: 3, CP: 13, Time: 13770},
		{Wood: 3170, Clay: 3170, Iron: 3170, Crop: 3170, Pop: 3, CP: 15, Time: 15980},
		{Wood: 4055, Clay: 4055, Iron: 4055, Crop: 4055, Pop: 4, CP: 18, Time: 18530},
		{Wood: 5190, Clay: 5190, Iron: 5190, Crop: 5190, Pop: 4, CP: 22, Time: 21500},
		{Wood: 6645, Clay: 6645, Iron: 6645, Crop: 6645, Pop: 4, CP: 27, Time: 24940},
		{Wood: 8505, Clay: 8505, Iron: 8505, Crop: 8505, Pop: 4, CP: 32, Time: 28930},
		{Wood: 10890, Clay: 10890, Iron: 10890, Crop: 10890, Pop: 4, CP: 38, Time: 33550},
	},
	HerosMansion: {
		{},
		{Wood: 700, Clay: 670, Iron: 700, Crop: 240, Pop: 2, CP: 1, Time: 2300},
		{Wood: 930, Clay: 890, Iron: 930, Crop: 320, Pop: 1, CP: 1, Time: 2670},
		{Wood: 1240, Clay: 1185, Iron: 1240, Crop: 425, Pop: 1, CP: 2, Time: 3090},
		{Wood: 1645, Clay: 1575, Iron: 1645, Crop: 565, Pop: 1, CP: 2, Time: 3590},
		{Wood: 2190, Clay: 2095, Iron: 2190, Crop: 750, Pop: 1, CP: 2, Time: 4160},
		{Wood: 2915, Clay: 2790, Iron: 2915, Crop: 1000, Pop: 2, CP: 3, Time: 4830},
		{Wood: 3875, Clay: 3710, Iron: 3875, Crop: 1330, Pop: 2, CP: 4, Time: 5600},
		{Wood: 5155, Clay: 4930, Iron: 5155, Crop: 1765, Pop: 2, CP: 4, Time: 6500},
		{Wood: 6855, Clay: 6560, Iron: 6855, Crop: 2350, Pop: 2, CP: 5, Time: 7540},
		{Wood: 9115, Clay: 8725, Iron: 9115, Crop: 3125, Pop: 2, CP: 6, Time: 8750},
		{Wood: 12125, Clay: 11605, Iron: 12125, Crop: 4155, Pop: 2, CP: 7, Time: 10150},
		{Wood: 16125, Clay: 15435, Iron: 16125, Crop: 5530, Pop: 2, CP: 9, Time: 11770},
		{Wood: 21445, Clay: 20525, Iron: 21445, Crop: 7350, Pop: 2, CP: 11, Time: 13650},
		{Wood: 28520, Clay: 27300, Iron: 28520, Crop: 9780, Pop: 2, CP: 13, Time: 15840},
		{Wood: 37935, Clay: 36310, Iron: 37935, Crop: 13005, Pop: 2, CP: 15, Time: 18370},
		{Wood: 50450, Clay: 48290, Iron: 50450, Crop: 17300, Pop: 3, CP: 18, Time: 21310},
		{Wood: 67100, Clay: 64225, Iron: 67100, Crop: 23005, Pop: 3, CP: 22, Time: 24720},
		{Wood: 89245, Clay: 85420, Iron: 89245, Crop: 30600, Pop: 3, CP: 27, Time: 28680},
		{Wood: 118695, Clay: 113605, Iron: 118695, Crop: 40695, Pop: 3, CP: 32, Time: 33260},
		{Wood: 157865, Clay: 151095, Iron: 157865, Crop: 54125, Pop: 3, CP: 38, Time: 38590},
	},
	GreatWarehouse: {
		{},
		{Wood: 650, Clay: 800, Iron: 450, Crop: 200, Pop: 1, CP: 1, Time: 9000},
		{Wood: 830, Clay: 1025, Iron: 575, Crop: 255, Pop: 1, CP: 1, Time: 10740},
		{Wood: 1065, Clay: 1310, Iron: 735, Crop: 330, Pop: 1, CP: 2, Time: 12760},
		{Wood: 1365, Clay: 1680, Iron: 945, Crop: 420, Pop: 1, CP: 2, Time: 15100},
		{Wood: 1745, Clay: 2145, Iron: 1210, Crop: 535, Pop: 1, CP: 2, Time: 17820},
		{Wood: 2235, Clay: 2750, Iron: 1545, Crop: 685, Pop: 1, CP: 3, Time: 20970},
		{Wood: 2860, Clay: 3520, Iron: 1980, Crop: 880, Pop: 1, CP: 4, Time: 24620},
		{Wood: 3660, Clay: 4505, Iron: 2535, Crop: 1125, Pop: 1, CP: 4, Time: 28860},
		{Wood: 4685, Clay: 5765, Iron: 3245, Crop: 1440, Pop: 1, CP: 5, Time: 33780},
		{Wood: 5995, Clay: 7380, Iron: 4150, Crop: 1845, Pop: 1, CP: 6, Time: 39480},
		{Wood: 7675, Clay: 9445, Iron: 5315, Crop: 2360, Pop: 2, CP: 7, Time: 46100},
		{Wood: 9825, Clay: 12090, Iron: 6800, Crop: 3020, Pop: 2, CP: 9, Time: 53780},
		{Wood: 12575, Clay: 15475, Iron: 8705, Crop: 3870, Pop: 2, CP: 11, Time: 62680},
		{Wood: 16095, Clay: 19805, Iron: 11140, Crop: 4950, Pop: 2, CP: 13, Time: 73010},
		{Wood: 20600, Clay: 25355, Iron: 14260, Crop: 6340, Pop: 2, CP: 15, Time: 84990},
		{Wood: 26365, Clay: 32450, Iron: 18255, Crop: 8115, Pop: 2, CP: 18, Time: 98890},
		{Wood: 33750, Clay: 41540, Iron: 23365, Crop: 10385, Pop: 2, CP: 22, Time: 115010},
		{Wood: 43200, Clay: 53170, Iron: 29910, Crop: 13290, Pop: 2, CP: 27, Time: 133710},
		{Wood: 55295, Clay: 68055, Iron: 38280, Crop: 17015, Pop: 2, CP: 32, Time: 155400},
		{Wood: 70780, Clay: 87110, Iron: 49000, Crop: 21780, Pop: 2, CP: 38, Time: 180570},
	},
	GreatGranary: {
		{},
		{Wood: 400, Clay: 500, Iron: 350, Crop: 100, Pop: 1, CP: 1, Time: 7000},
		{Wood: 510, Clay: 640, Iron: 450, Crop: 130, Pop: 1, CP: 1, Time: 8420},
		{Wood: 655, Clay: 820, Iron: 575, Crop: 165, Pop: 1, CP: 2, Time: 10070},
		{Wood: 840, Clay: 1050, Iron: 735, Crop: 210, Pop: 1, CP: 2, Time: 11980},
		{Wood: 1075, Clay: 1340, Iron: 940, Crop: 270, Pop: 1, CP: 2, Time: 14190},
		{Wood: 1375, Clay: 1720, Iron: 1205, Crop: 345, Pop: 1, CP: 3, Time: 16770},
		{Wood: 1760, Clay: 2200, Iron: 1540, Crop: 440, Pop: 1, CP: 4, Time: 19750},
		{Wood: 2250, Clay: 2815, Iron: 1970, Crop: 565, Pop: 1, CP: 4, Time: 23210},
		{Wood: 2880, Clay: 3605, Iron: 2520, Crop: 720, Pop: 1, CP: 5, Time: 27220},
		{Wood: 3690, Clay: 4610, Iron: 3230, Crop: 920, Pop: 1, CP: 6, Time: 31880},
		{Wood: 4720, Clay: 5905, Iron: 4130, Crop: 1180, Pop: 2, CP: 7, Time: 37280},
		{Wood: 6045, Clay: 7555, Iron: 5290, Crop: 1510, Pop: 2, CP: 9, Time: 43540},
		{Wood: 7735, Clay: 9670, Iron: 6770, Crop: 1935, Pop: 2, CP: 11, Time: 50810},
		{Wood: 9905, Clay: 12380, Iron: 8665, Crop: 2475, Pop: 2, CP: 13, Time: 59240},
		{Wood: 12675, Clay: 15845, Iron: 11090, Crop: 3170, Pop: 2, CP: 15, Time: 69010},
		{Wood: 16225, Clay: 20280, Iron: 14200, Crop: 4055, Pop: 2, CP: 18, Time: 80360},
		{Wood: 20770, Clay: 25960, Iron: 18175, Crop: 5190, Pop: 2, CP: 22, Time: 93510},
		{Wood: 26585, Clay: 33230, Iron: 23260, Crop: 6645, Pop: 2, CP: 27, Time: 108780},
		{Wood: 34030, Clay: 42535, Iron: 29775, Crop: 8505, Pop: 2, CP: 32, Time: 126480},
		{Wood: 43555, Clay: 54445, Iron: 38110, Crop: 10890, Pop: 2, CP: 38, Time: 147020},
	},
	WonderOfTheWorld: {
		{},
		{Wood: 66700, Clay: 69050, Iron: 72200, Crop: 13200, Pop: 1, CP: 0, Time: 18000},
		{Wood: 68535, Clay: 70950, Iron: 74185, Crop: 13565, Pop: 1, CP: 0, Time: 18850},
		{Wood: 70420, Clay: 72900, Iron: 76225, Crop: 13935, Pop: 1, CP: 0, Time: 19720},
		{Wood: 72355, Clay: 74905, Iron: 78320, Crop: 14320, Pop: 1, CP: 0, Time: 20590},
		{Wood: 74345, Clay: 76965, Iron: 80475, Crop: 14715, Pop: 1, CP: 0, Time: 21480},
		{Wood: 76390, Clay: 79080, Iron: 82690, Crop: 15120, Pop: 1, CP: 0, Time: 22380},
		{Wood: 78490, Clay: 81255, Iron: 84965, Crop: 15535, Pop: 1, CP: 0, Time: 23290},
		{Wood: 80650, Clay: 83490, Iron: 87300, Crop: 15960, Pop: 1, CP: 0, Time: 24220},
		{Wood: 82865, Clay: 85785, Iron: 89700, Crop: 16400, Pop: 1, CP: 0, Time: 25160},
		{Wood: 85145, Clay: 88145, Iron: 92165, Crop: 16850, Pop: 1, CP: 0, Time: 26110},
		{Wood: 87485, Clay: 90570, Iron: 94700, Crop: 17315, Pop: 2, CP: 0, Time: 27080},
		{Wood: 89895, Clay: 93060, Iron: 97305, Crop: 17790, Pop: 2, CP: 0, Time: 28060},
		{Wood: 92365, Clay: 95620, Iron: 99980, Crop: 18280, Pop: 2, CP: 0, Time: 29050},
		{Wood: 94905, Clay: 98250, Iron: 102730, Crop: 18780, Pop: 2, CP: 0, Time: 30060},
		{Wood: 97515, Clay: 100950, Iron: 105555, Crop: 19300, Pop: 2, CP: 0, Time: 31080},
		{Wood: 100195, Clay: 103725, Iron: 108460, Crop: 19830, Pop: 2, CP: 0, Time: 32110},
		{Wood: 102950, Clay: 106580, Iron: 111440, Crop: 20375, Pop: 2, CP: 0, Time: 33160},
		{Wood: 105785, Clay: 109510, Iron: 114505, Crop: 20935, Pop: 2, CP: 0, Time: 34230},
		{Wood: 108690, Clay: 112520, Iron: 117655, Crop: 21510, Pop: 2, CP: 0, Time: 35300},
		{Wood: 111680, Clay: 115615, Iron: 120890, Crop: 22100, Pop: 2, CP: 0, Time: 36400},
		{Wood: 114755, Clay: 118795, Iron: 124215, Crop: 22710, Pop: 3, CP: 0, Time: 37510},
		{Wood: 117910, Clay: 122060, Iron: 127630, Crop: 23335, Pop: 3, CP: 0, Time: 38630},
		{Wood: 121150, Clay: 125420, Iron: 131140, Crop: 23975, Pop: 3, CP: 0, Time: 39770},
		{Wood: 124480, Clay: 128870, Iron: 134745, Crop: 24635, Pop: 3, CP: 0, Time: 40930},
		{Wood: 127905, Clay: 132410, Iron: 138455, Crop: 25315, Pop: 3, CP: 0, Time: 42100},
		{Wood: 131425, Clay: 136055, Iron: 142260, Crop: 26010, Pop: 3, CP: 0, Time: 43290},
		{Wood: 135035, Clay: 139795, Iron: 146170, Crop: 26725, Pop: 3, CP: 0, Time: 44500},
		{Wood: 138750, Clay: 143640, Iron: 150190, Crop: 27460, Pop: 3, CP: 0, Time: 45720},
		{Wood: 142565, Clay: 147590, Iron: 154320, Crop: 28215, Pop: 3, CP: 0, Time: 46960},
		{Wood: 146485, Clay: 151650, Iron: 158565, Crop: 28990, Pop: 3, CP: 0, Time: 48220},
		{Wood: 150515, Clay: 155820, Iron: 162925, Crop: 29785, Pop: 4, CP: 0, Time: 49500},
		{Wood: 154655, Clay: 160105, Iron: 167405, Crop: 30605, Pop: 4, CP: 0, Time: 50790},
		{Wood: 158910, Clay: 164505, Iron: 172010, Crop: 31450, Pop: 4, CP: 0, Time: 52100},
		{Wood: 163275, Clay: 169030, Iron: 176740, Crop: 32315, Pop: 4, CP: 0, Time: 53430},
		{Wood: 167770, Clay: 173680, Iron: 181600, Crop: 33200, Pop: 4, CP: 0, Time: 54780},
		{Wood: 172380, Clay: 178455, Iron: 186595, Crop: 34115, Pop: 4, CP: 0, Time: 56140},
		{Wood: 177120, Clay: 183360, Iron: 191725, Crop: 35055, Pop: 4, CP: 0, Time: 57530},
		{Wood: 181995, Clay: 188405, Iron: 197000, Crop: 36015, Pop: 4, CP: 0, Time: 58940},
		{Wood: 186995, Clay: 193585, Iron: 202415, Crop: 37005, Pop: 4, CP: 0, Time: 60360},
		{Wood: 192140, Clay: 198910, Iron: 207985, Crop: 38025, Pop: 4, CP: 0, Time: 61810},
		{Wood: 197425, Clay: 204380, Iron: 213705, Crop: 39070, Pop: 5, CP: 0, Time: 63270},
		{Wood: 202855, Clay: 210000, Iron: 219580, Crop: 40145, Pop: 5, CP: 0, Time: 64760},
		{Wood: 208430, Clay: 215775, Iron: 225620, Crop: 41250, Pop: 5, CP: 0, Time: 66260},
		{Wood: 214165, Clay: 221710, Iron: 231825, Crop: 42385, Pop: 5, CP: 0, Time: 67790},
		{Wood: 220055, Clay: 227805, Iron: 238200, Crop: 43550, Pop: 5, CP: 0, Time: 69340},
		{Wood: 226105, Clay: 234070, Iron: 244750, Crop: 44745, Pop: 5, CP: 0, Time: 70910},
		{Wood: 232320, Clay: 240505, Iron: 251480, Crop: 45975, Pop: 5, CP: 0, Time: 72500},
		{Wood: 238710, Clay: 247120, Iron: 258395, Crop: 47240, Pop: 5, CP: 0, Time: 74120},
		{Wood: 245275, Clay: 253915, Iron: 265500, Crop: 48540, Pop: 5, CP: 0, Time: 75760},
		{Wood: 252020, Clay: 260900, Iron: 272800, Crop: 49875, Pop: 5, CP: 0, Time: 77420},
		{Wood: 258950, Clay: 268075, Iron: 280305, Crop: 51245, Pop: 6, CP: 0, Time: 79100},
		{Wood: 266070, Clay: 275445, Iron: 288010, Crop: 52655, Pop: 6, CP: 0, Time: 80810},
		{Wood: 273390, Clay: 283020, Iron: 295930, Crop: 54105, Pop: 6, CP: 0, Time: 82540},
		{Wood: 280905, Clay: 290805, Iron: 304070, Crop: 55590, Pop: 6, CP: 0, Time: 84290},
		{Wood: 288630, Clay: 298800, Iron: 312430, Crop: 57120, Pop: 6, CP: 0, Time: 86070},
		{Wood: 296570, Clay: 307020, Iron: 321025, Crop: 58690, Pop: 6, CP: 0, Time: 87880},
		{Wood: 304725, Clay: 315460, Iron: 329850, Crop: 60305, Pop: 6, CP: 0, Time: 89710},
		{Wood: 313105, Clay: 324135, Iron: 338925, Crop: 61965, Pop: 6, CP: 0, Time: 91570},
		{Wood: 321715, Clay: 333050, Iron: 348245, Crop: 63670, Pop: 6, CP: 0, Time: 93450},
		{Wood: 330565, Clay: 342210, Iron: 357820, Crop: 65420, Pop: 6, CP: 0, Time: 95360},
		{Wood: 339655, Clay: 351620, Iron: 367660, Crop: 67220, Pop: 7, CP: 0, Time: 97290},
		{Wood: 348995, Clay: 361290, Iron: 377770, Crop: 69065, Pop: 7, CP: 0, Time: 99250},
		{Wood: 358590, Clay: 371225, Iron: 388160, Crop: 70965, Pop: 7, CP: 0, Time: 101240},
		{Wood: 368450, Clay: 381435, Iron: 398835, Crop: 72915, Pop: 7, CP: 0, Time: 103260},
		{Wood: 378585, Clay: 391925, Iron: 409800, Crop: 74920, Pop: 7, CP: 0, Time: 105310},
		{Wood: 388995, Clay: 402700, Iron: 421070, Crop: 76985, Pop: 7, CP: 0, Time: 107380},
		{Wood: 399695, Clay: 413775, Iron: 432650, Crop: 79100, Pop: 7, CP: 0, Time: 109480},
		{Wood: 410685, Clay: 425155, Iron: 444550, Crop: 81275, Pop: 7, CP: 0, Time: 111620},
		{Wood: 421980, Clay: 436845, Iron: 456775, Crop: 83510, Pop: 7, CP: 0, Time: 113780},
		{Wood: 433585, Clay: 448860, Iron: 469335, Crop: 85805, Pop: 7, CP: 0, Time: 115970},
		{Wood: 445505, Clay: 461205, Iron: 482240, Crop: 88165, Pop: 8, CP: 0, Time: 118200},
		{Wood: 457760, Clay: 473885, Iron: 495505, Crop: 90590, Pop: 8, CP: 0, Time: 120450},
		{Wood: 470345, Clay: 486920, Iron: 509130, Crop: 93080, Pop: 8, CP: 0, Time: 122740},
		{Wood: 483280, Clay: 500310, Iron: 523130, Crop: 95640, Pop: 8, CP: 0, Time: 125060},
		{Wood: 496570, Clay: 514065, Iron: 537520, Crop: 98270, Pop: 8, CP: 0, Time: 127410},
		{Wood: 510225, Clay: 528205, Iron: 552300, Crop: 100975, Pop: 8, CP: 0, Time: 129790},
		{Wood: 524260, Clay: 542730, Iron: 567490, Crop: 103750, Pop: 8, CP: 0, Time: 132210},
		{Wood: 538675, Clay: 557655, Iron: 583095, Crop: 106605, Pop: 8, CP: 0, Time: 134660},
		{Wood: 553490, Clay: 572990, Iron: 599130, Crop: 109535, Pop: 8, CP: 0, Time: 137140},
		{Wood: 568710, Clay: 588745, Iron: 615605, Crop: 112550, Pop: 8, CP: 0, Time: 139660},
		{Wood: 584350, Clay: 604935, Iron: 632535, Crop: 115645, Pop: 9, CP: 0, Time: 142220},
		{Wood: 600420, Clay: 621575, Iron: 649930, Crop: 118825, Pop: 9, CP: 0, Time: 144810},
		{Wood: 616930, Clay: 638665, Iron: 667800, Crop: 122090, Pop: 9, CP: 0, Time: 147440},
		{Wood: 633895, Clay: 656230, Iron: 686165, Crop: 125450, Pop: 9, CP: 0, Time: 150100},
		{Wood: 651330, Clay: 674275, Iron: 705035, Crop: 128900, Pop: 9, CP: 0, Time: 152800},
		{Wood: 669240, Clay: 692820, Iron: 724425, Crop: 132445, Pop: 9, CP: 0, Time: 155540},
		{Wood: 687645, Clay: 711870, Iron: 744345, Crop: 136085, Pop: 9, CP: 0, Time: 158320},
		{Wood: 706555, Clay: 731445, Iron: 764815, Crop: 139830, Pop: 9, CP: 0, Time: 161140},
		{Wood: 725985, Clay: 751560, Iron: 785850, Crop: 143675, Pop: 9, CP: 0, Time: 163990},
		{Wood: 745950, Clay: 772230, Iron: 807460, Crop: 147625, Pop: 9, CP: 0, Time: 166890},
		{Wood: 766460, Clay: 793465, Iron: 829665, Crop: 151685, Pop: 10, CP: 0, Time: 169820},
		{Wood: 787540, Clay: 815285, Iron: 852480, Crop: 155855, Pop: 10, CP: 0, Time: 172800},
		{Wood: 809195, Clay: 837705, Iron: 875920, Crop: 160140, Pop: 10, CP: 0, Time: 175820},
		{Wood: 831450, Clay: 860745, Iron: 900010, Crop: 164545, Pop: 10, CP: 0, Time: 178880},
		{Wood: 854315, Clay: 884415, Iron: 924760, Crop: 169070, Pop: 10, CP: 0, Time: 181990},
		{Wood: 877810, Clay: 908735, Iron: 950190, Crop: 173720, Pop: 10, CP: 0, Time: 185130},
		{Wood: 901950, Clay: 933725, Iron: 976320, Crop: 178495, Pop: 10, CP: 0, Time: 188330},
		{Wood: 926750, Clay: 959405, Iron: 1000000, Crop: 183405, Pop: 10, CP: 0, Time: 191560},
		{Wood: 952235, Clay: 985785, Iron: 1000000, Crop: 188450, Pop: 10, CP: 0, Time: 194840},
		{Wood: 1000000, Clay: 1000000, Iron: 1000000, Crop: 193630, Pop: 10, CP: 0, Time: 198170},
	},
	HorseDrinkingTrough: {
		{},
		{Wood: 780, Clay: 420, Iron: 660, Crop: 540, Pop: 5, CP: 2, Time: 2200},
		{Wood: 1000, Clay: 540, Iron: 845, Crop: 690, Pop: 3, CP: 3, Time: 3152},
		{Wood: 1280, Clay: 690, Iron: 1080, Crop: 885, Pop: 3, CP: 3, Time: 4256},
		{Wood: 1635, Clay: 880, Iron: 1385, Crop: 1130, Pop: 3, CP: 4, Time: 5537},
		{Wood: 2095, Clay: 1125, Iron: 1770, Crop: 1450, Pop: 3, CP: 5, Time: 7023},
		{Wood: 2680, Clay: 1445, Iron: 2270, Crop: 1855, Pop: 3, CP: 6, Time: 8747},
		{Wood: 3430, Clay: 1845, Iron: 2905, Crop: 2375, Pop: 3, CP: 7, Time: 10747},
		{Wood: 4390, Clay: 2365, Iron: 3715, Crop: 3040, Pop: 3, CP: 9, Time: 13066},
		{Wood: 5620, Clay: 3025, Iron: 4755, Crop: 3890, Pop: 3, CP: 10, Time: 15757},
		{Wood: 7195, Clay: 3875, Iron: 6085, Crop: 4980, Pop: 3, CP: 12, Time: 18878},
		{Wood: 9210, Clay: 4960, Iron: 7790, Crop: 6375, Pop: 4, CP: 15, Time: 22498},
		{Wood: 11785, Clay: 6345, Iron: 9975, Crop: 8160, Pop: 4, CP: 18, Time: 26698},
		{Wood: 15085, Clay: 8125, Iron: 12765, Crop: 10445, Pop: 4, CP: 21, Time: 31569},
		{Wood: 19310, Clay: 10400, Iron: 16340, Crop: 13370, Pop: 4, CP: 26, Time: 37220},
		{Wood: 24720, Clay: 13310, Iron: 20915, Crop: 17115, Pop: 4, CP: 31, Time: 43776},
		{Wood: 31640, Clay: 17035, Iron: 26775, Crop: 21905, Pop: 4, CP: 37, Time: 51380},
		{Wood: 40500, Clay: 21810, Iron: 34270, Crop: 28040, Pop: 4, CP: 44, Time: 60201},
		{Wood: 51840, Clay: 27915, Iron: 43865, Crop: 35890, Pop: 4, CP: 53, Time: 70433},
		{Wood: 66355, Clay: 35730, Iron: 56145, Crop: 45940, Pop: 4, CP: 64, Time: 82302},
		{Wood: 84935, Clay: 45735, Iron: 71870, Crop: 58800, Pop: 4, CP: 77, Time: 96070},
	},
	GreatWorkshop: {
		{},
		{Wood: 1380, Clay: 1530, Iron: 1800, Crop: 960, Pop: 3, CP: 4, Time: 3000},
		{Wood: 1770, Clay: 1915, Iron: 2310, Crop: 1230, Pop: 2, CP: 4, Time: 3780},
		{Wood: 2215, Clay: 2505, Iron: 2955, Crop: 1575, Pop: 2, CP: 5, Time: 4680},
		{Wood: 2895, Clay: 3210, Iron: 3780, Crop: 2010, Pop: 2, CP: 6, Time: 5730},
		{Wood: 3705, Clay: 4110, Iron: 4830, Crop: 2580, Pop: 2, CP: 7, Time: 6950},
		{Wood: 4740, Clay: 5250, Iron: 6180, Crop: 3300, Pop: 2, CP: 9, Time: 8360},
		{Wood: 6075, Clay: 6735, Iron: 7920, Crop: 4215, Pop: 2, CP: 11, Time: 10000},
		{Wood: 7730, Clay: 8610, Iron: 10140, Crop: 5600, Pop: 2, CP: 13, Time: 11900},
		{Wood: 9945, Clay: 11025, Iron: 12975, Crop: 4615, Pop: 2, CP: 15, Time: 14110},
		{Wood: 12735, Clay: 14115, Iron: 16605, Crop: 8850, Pop: 2, CP: 19, Time: 16660},
		{Wood: 16290, Clay: 18060, Iron: 23415, Crop: 11340, Pop: 3, CP: 22, Time: 19630},
		{Wood: 20850, Clay: 23115, Iron: 27195, Crop: 14505, Pop: 3, CP: 27, Time: 23070},
		{Wood: 26700, Clay: 29595, Iron: 34815, Crop: 18570, Pop: 3, CP: 32, Time: 27060},
		{Wood: 34170, Clay: 37875, Iron: 44565, Crop: 23775, Pop: 3, CP: 39, Time: 31690},
		{Wood: 43740, Clay: 48495, Iron: 57045, Crop: 30420, Pop: 3, CP: 46, Time: 37060},
		{Wood: 55980, Clay: 62070, Iron: 73020, Crop: 38940, Pop: 3, CP: 55, Time: 43290},
		{Wood: 71655, Clay: 79440, Iron: 93465, Crop: 49485, Pop: 3, CP: 67, Time: 50520},
		{Wood: 91710, Clay: 101685, Iron: 119625, Crop: 63810, Pop: 3, CP: 80, Time: 58900},
		{Wood: 105650, Clay: 117140, Iron: 137810, Crop: 73510, Pop: 3, CP: 96, Time: 68630},
		{Wood: 125225, Clay: 138840, Iron: 159995, Crop: 87090, Pop: 3, CP: 115, Time: 79910},
	},
}

// BuildingCost returns resource cost and seconds to upgrade buildingType from currentLevel to currentLevel+1.
// Returns false if the building type or level is not in the data table.
func BuildingCost(buildingType BuildingType, currentLevel int) (Resources, int, bool) {
	levels, ok := buildingData[buildingType]
	if !ok {
		return Resources{}, 0, false
	}
	idx := currentLevel + 1
	if idx <= 0 || idx >= len(levels) {
		return Resources{}, 0, false
	}
	lv := levels[idx]
	if lv.Wood == 0 && lv.Clay == 0 && lv.Iron == 0 && lv.Crop == 0 {
		return Resources{}, 0, false
	}
	return Resources{lv.Wood, lv.Clay, lv.Iron, lv.Crop}, lv.Time, true
}

// MaxLevel returns the maximum level for a building type (0 if unknown).
func MaxLevel(buildingType BuildingType) int {
	levels, ok := buildingData[buildingType]
	if !ok {
		return 0
	}
	return len(levels) - 1
}

// resourceFieldProd maps level (0-20) to hourly production for resource fields.
// All resource field types (Woodcutter, ClayPit, IronMine, Cropland) share the same table.
// Ported from GameEngine/Data/buidata.php bid1-bid4 'prod' values.
var resourceFieldProd = []int64{2, 5, 9, 15, 22, 33, 50, 70, 100, 145, 200, 280, 375, 495, 635, 800, 1000, 1300, 1600, 2000, 2450}

// ResourceFieldProduction returns hourly production for a resource field at the given level.
// Returns 0 for invalid levels.
func ResourceFieldProduction(level int) int64 {
	if level < 0 || level >= len(resourceFieldProd) {
		return 0
	}
	return resourceFieldProd[level]
}

// resourceFieldLayouts maps tile layout ID (1-12) to building types in slots 1-18.
// Index = slot-1. Values: 1=Woodcutter, 2=ClayPit, 3=IronMine, 4=Cropland.
// Ported from GameEngine/Database/db_MYSQLi.php addResourceFields().
var resourceFieldLayouts = map[int][18]BuildingType{
	1:  {4, 4, 1, 4, 4, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 3-3-3-9
	2:  {3, 4, 1, 3, 2, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 3-4-5-6
	3:  {1, 4, 1, 3, 2, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 4-4-4-6
	4:  {1, 4, 1, 2, 2, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 4-5-3-6
	5:  {1, 4, 1, 3, 1, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 5-3-4-6
	6:  {4, 4, 1, 3, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 2, 4, 4}, // 1-1-1-15
	7:  {1, 4, 4, 1, 2, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 4-4-3-7
	8:  {3, 4, 4, 1, 2, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 3-4-4-7
	9:  {3, 4, 4, 1, 1, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 4-3-4-7
	10: {3, 4, 1, 2, 2, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 3-5-4-6
	11: {3, 1, 1, 3, 1, 4, 4, 3, 3, 2, 2, 3, 1, 4, 4, 2, 4, 4}, // 4-3-5-6
	12: {1, 4, 1, 1, 2, 2, 3, 4, 4, 3, 3, 4, 4, 1, 4, 2, 1, 2}, // 5-4-3-6
}

// ResourceFieldLayout returns the building types for slots 1-18 for the given tile layout ID.
// Falls back to layout 3 (4-4-4-6) for unknown IDs.
func ResourceFieldLayout(layoutID int) [18]BuildingType {
	if layout, ok := resourceFieldLayouts[layoutID]; ok {
		return layout
	}
	return resourceFieldLayouts[3]
}

// ResourceFieldLayoutID is the layout (1-12) whose field types the 18
// resource fields have, 3 (the default ResourceFieldLayout falls back to)
// when none matches. Fields never change type, so a village's types name
// its layout for good.
func ResourceFieldLayoutID(types [18]BuildingType) int {
	for id, layout := range resourceFieldLayouts {
		if layout == types {
			return id
		}
	}
	return 3
}

// mainBuildingSpeed is the build time factor per Main Building level 1-20,
// in percent, ported from buidata.php bid15 'attri'. Without a Main
// Building, building takes five times as long (Database::getBuildingTime).
var mainBuildingSpeed = []float64{100, 96.4, 92.93, 89.58, 86.36, 83.25, 80.25, 77.36, 74.58, 71.89, 69.31, 66.81, 64.41, 62.09, 59.85, 57.70, 55.62, 53.62, 51.69, 49.83}

// BuildDuration returns the seconds it takes to raise buildingType from
// currentLevel to the next level in a village whose Main Building is at
// mainBuildingLevel, as Database::getBuildingTime did: the table time,
// shortened by the Main Building, or five times as long without one.
func BuildDuration(buildingType BuildingType, currentLevel, mainBuildingLevel int) (int, bool) {
	_, seconds, ok := BuildingCost(buildingType, currentLevel)
	if !ok {
		return 0, false
	}
	switch {
	case mainBuildingLevel <= 0:
		return seconds * 5, true
	case buildingType == MainBuilding:
		return seconds, true
	}
	if mainBuildingLevel > len(mainBuildingSpeed) {
		mainBuildingLevel = len(mainBuildingSpeed)
	}
	return int(math.Round(float64(seconds) * mainBuildingSpeed[mainBuildingLevel-1] / 100)), true
}

// MainBuildingSpeedPercent is the build time of other buildings as a
// percentage of the table time, for a Main Building at level: 100 at level
// 1 down to about 50 at level 20, and 500 without one.
func MainBuildingSpeedPercent(level int) int {
	switch {
	case level <= 0:
		return 500
	case level > len(mainBuildingSpeed):
		level = len(mainBuildingSpeed)
	}
	return int(math.Round(mainBuildingSpeed[level-1]))
}

// SecondsPerTick is how much game time one tick advances: one second, so
// durations in seconds are durations in ticks. Worlds tick once per real
// second (WorldCreated.TicksPerMinute 60), so game time runs at real time.
const SecondsPerTick = 1

// SecondsPerHour converts hourly rates to per-second amounts.
const SecondsPerHour = 3600

// TicksFor converts a duration in game seconds to the ticks it spans in
// a world running at speed (a tick is speed game seconds), rounding up:
// a job never completes before its time. This is the legacy time / SPEED.
func TicksFor(seconds, speed int) int64 {
	if seconds <= 0 {
		return 0
	}
	per := SecondsPerTick * max(speed, 1)
	return int64((seconds + per - 1) / per)
}

// SecondsOf converts ticks to the real seconds they take, for display.
func SecondsOf(ticks int64) int { return int(ticks) * SecondsPerTick }

// buildingAttributes are the per-level attributes of the buildings whose
// effect is a number, ported from buidata.php 'attri': a production bonus
// in percent (Sawmill, Brickyard, Iron Foundry, Grain Mill, Bakery), a
// speed bonus in percent (Tournament Square), hidden units (Cranny), a
// defence bonus in percent (the walls), durability in percent
// (Stonemason's Lodge), an attack bonus in percent (Brewery), traps
// (Trapper), a training time in percent (Great Workshop). Index 0 is
// level 1.
var buildingAttributes = map[BuildingType][]float64{
	Sawmill:          {5, 10, 15, 20, 25},
	Brickyard:        {5, 10, 15, 20, 25},
	IronFoundry:      {5, 10, 15, 20, 25},
	GrainMill:        {5, 10, 15, 20, 25},
	Bakery:           {5, 10, 15, 20, 25},
	TournamentSquare: {110, 120, 130, 140, 150, 160, 170, 180, 190, 200, 210, 220, 230, 240, 250, 260, 270, 280, 290, 300},
	Cranny:           {100, 130, 170, 220, 280, 360, 460, 600, 770, 1000},
	CityWall:         {3, 6, 9, 13, 16, 19, 23, 27, 30, 34, 38, 43, 47, 51, 56, 60, 65, 70, 75, 81},
	EarthWall:        {2, 4, 6, 8, 10, 13, 15, 17, 20, 22, 24, 27, 29, 32, 35, 37, 40, 43, 46, 49},
	Palisade:         {2, 5, 8, 10, 13, 16, 19, 22, 25, 28, 31, 34, 38, 41, 45, 48, 52, 56, 60, 64},
	StonemasonsLodge: {110, 120, 130, 140, 150, 160, 170, 180, 190, 200, 210, 220, 230, 240, 250, 260, 270, 280, 290, 300},
	Brewery:          {1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
	Trapper:          {10, 22, 35, 49, 64, 80, 97, 115, 134, 154, 175, 196, 218, 241, 265, 290, 316, 343, 371, 400},
	TradeOffice:      {110, 120, 130, 140, 150, 160, 170, 180, 190, 200, 210, 220, 230, 240, 250, 260, 270, 280, 290, 300},
	GreatWorkshop:    {100, 90, 81, 72.9, 65.61, 59.05, 53.14, 47.83, 43.05, 38.74, 34.87, 31.38, 28.24, 25.42, 22.88, 20.59, 18.53, 16.68, 15.01, 13.51},
}

// BuildingAttribute is the building's attribute at level (0 at level 0),
// and whether the building type has one.
func BuildingAttribute(buildingType BuildingType, level int) (float64, bool) {
	table, ok := buildingAttributes[buildingType]
	if !ok {
		return 0, false
	}
	if level < 1 {
		return 0, true
	}
	if level > len(table) {
		level = len(table)
	}
	return table[level-1], true
}

// ProductionBonusPercent is the percentage a processing building adds to
// its resource's production at level: a Sawmill to lumber, a Brickyard to
// clay, an Iron Foundry to iron, a Grain Mill and a Bakery to crop.
func ProductionBonusPercent(buildingType BuildingType, level int) float64 {
	switch buildingType {
	case Sawmill, Brickyard, IronFoundry, GrainMill, Bakery:
		bonus, _ := BuildingAttribute(buildingType, level)
		return bonus
	}
	return 0
}

// ApplyProductionBonuses raises the fields' hourly production by the
// processing buildings' percentages, as Village::getWoodProd and friends
// did: the bonus is a share of the fields' output, rounded.
func ApplyProductionBonuses(fields Resources, bonusPercent func(BuildingType) float64) Resources {
	out := fields
	out[0] += int64(math.Round(float64(fields[0]) * bonusPercent(Sawmill) / 100))
	out[1] += int64(math.Round(float64(fields[1]) * bonusPercent(Brickyard) / 100))
	out[2] += int64(math.Round(float64(fields[2]) * bonusPercent(IronFoundry) / 100))
	out[3] += int64(math.Round(float64(fields[3]) * (bonusPercent(GrainMill) + bonusPercent(Bakery)) / 100))
	return out
}

// CulturePointsPerDay is what a building at level earns its owner per
// day (buidata.php 'cp').
func CulturePointsPerDay(buildingType BuildingType, level int) int {
	levels, ok := buildingData[buildingType]
	if !ok || level < 1 || level >= len(levels) {
		return 0
	}
	return levels[level].CP
}

// culturePointsNeeded is the culture points a player needs in total to own
// n villages, from cp.php: cp0 for a normal world, cp1 for a fast one.
var culturePointsNeeded = map[bool][]int64{
	false: {0, 500, 2600, 6700, 12900, 21600, 32900, 46000, 63000, 83500, 106400, 132500, 161900, 194600, 230700, 270400, 313700, 360600, 411300, 465700, 524000, 586300, 652500, 722700, 797000, 875500, 958200, 1045000, 1136200, 1231700, 1316000, 1435900, 1435900, 1658000, 1775800, 1898300, 2025300, 2157100, 2293500, 2434700, 2580700, 2731500, 2887200, 3047700, 3213200, 3383700, 3559100, 3739600, 3925100, 4115800, 4311500, 4512400, 4718500, 4929800, 5146400, 5368300, 5595400, 5827900, 6065700, 6309000, 6557600, 6811700, 7071300, 7336400, 7607000, 7883100, 8164900, 8452200, 8745200, 9043800, 9348100, 9659100, 9973900, 10295400, 10622600, 10955700, 11294600, 11639300, 11989900, 12346400, 12708800, 13077200, 13451500, 13831800, 14218100, 14610400, 15008800, 15413200, 15823700, 16240400, 16663100, 17092000, 17527100, 17968400, 18415900, 18869600, 19329600, 19795800, 20268400, 20747200, 21232400, 21723900, 22221800, 22726100, 23236800, 23753900, 24277400, 24807400, 25343900, 25886900, 26436400, 26992400, 27555000, 28124100, 28699900, 29282200, 29871200, 30466800, 31069000, 31677900, 32293500, 32915900, 33544900, 34180700, 34823200},
	true:  {0, 2000, 8000, 20000, 39000, 65000, 99000, 141000, 191000, 251000, 319000, 397000, 486000, 584000, 692000, 811000, 941000, 1082000, 1234000, 1397000, 1572000, 1759000, 1957000, 2168000, 2391000, 2627000, 2874000, 3135000, 3409000, 3695000, 3995000, 4308000, 4634000, 4974000, 5327000, 5695000, 6076000, 6471000, 6881000, 7304000, 7742000, 8195000, 8662000, 9143000, 9640000, 10151000, 10677000, 11219000, 11775000, 12347000, 12935000, 13537000, 14156000, 14790000, 15439000, 16105000, 16786000, 17484000, 18197000, 18927000, 19673000, 20435000, 21214000, 22009000, 22821000, 23649000, 24495000, 25357000, 26236000, 27131000, 28044000, 28974000, 29922000, 30886000, 31868000, 32867000, 33884000, 34918000, 35970000, 37039000, 38127000, 39232000, 40354000, 41495000, 42654000, 43831000, 45026000, 46240000, 47471000, 48721000, 49989000, 51276000, 52581000, 53905000, 55248000, 56609000, 57989000, 59387000, 60805000, 62242000, 63697000, 65172000, 66665000, 68178000, 69710000, 71262000, 72832000, 74422000, 76032000, 77661000, 79309000, 80977000, 82665000, 84372000, 86000000, 87847000, 89613000, 91400000, 93207000, 95034000, 96881000, 98748000, 100635000, 102542000, 104470000},
}

// CulturePointsNeeded is the culture points needed to own villages
// villages (the capital counts), on a world at speed.
func CulturePointsNeeded(villages, speed int) int64 {
	table := culturePointsNeeded[speed > 1]
	if villages < 1 {
		return 0
	}
	if villages > len(table) {
		villages = len(table)
	}
	return table[villages-1]
}
