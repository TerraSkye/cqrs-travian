package support

// troopUpgradeCost is ported from GameEngine/Data/resdata.php ($ab1..$ab48).
// Levels 1-20; index 0 unused. Field order: {Wood, Clay, Iron, Crop}, TimeSecs.
// The legacy source uses the SAME table for both weapon (Blacksmith) and
// armor (Armoury) upgrades of a given troop type.
var troopUpgradeCost = map[TroopType][21]troopUpgradeLevel{
	1: {
		{}, // index 0 unused
		{Cost: Resources{940, 800, 1250, 370}, TimeSecs: 6600},       // level 1
		{Cost: Resources{1635, 1395, 2175, 645}, TimeSecs: 11491},    // level 2
		{Cost: Resources{2265, 1925, 3010, 890}, TimeSecs: 15894},    // level 3
		{Cost: Resources{2850, 2425, 3790, 1120}, TimeSecs: 20007},   // level 4
		{Cost: Resources{3405, 2900, 4530, 1340}, TimeSecs: 23918},   // level 5
		{Cost: Resources{3940, 3355, 5240, 1550}, TimeSecs: 27674},   // level 6
		{Cost: Resources{4460, 3795, 5930, 1755}, TimeSecs: 31306},   // level 7
		{Cost: Resources{4960, 4220, 6600, 1955}, TimeSecs: 34835},   // level 8
		{Cost: Resources{5450, 4640, 7250, 2145}, TimeSecs: 38277},   // level 9
		{Cost: Resources{5930, 5050, 7885, 2335}, TimeSecs: 41643},   // level 10
		{Cost: Resources{6400, 5450, 8510, 2520}, TimeSecs: 44943},   // level 11
		{Cost: Resources{6860, 5840, 9125, 2700}, TimeSecs: 48182},   // level 12
		{Cost: Resources{7315, 6225, 9730, 2880}, TimeSecs: 51369},   // level 13
		{Cost: Resources{7765, 6605, 10325, 3055}, TimeSecs: 54506},  // level 14
		{Cost: Resources{8205, 6980, 10910, 3230}, TimeSecs: 57599},  // level 15
		{Cost: Resources{8640, 7350, 11485, 3400}, TimeSecs: 60651},  // level 16
		{Cost: Resources{9065, 7715, 12060, 3570}, TimeSecs: 63665},  // level 17
		{Cost: Resources{9490, 8080, 12620, 3735}, TimeSecs: 66644},  // level 18
		{Cost: Resources{9910, 8435, 13180, 3900}, TimeSecs: 69590},  // level 19
		{Cost: Resources{10325, 8790, 13730, 4065}, TimeSecs: 72505}, // level 20
	},
	2: {
		{}, // index 0 unused
		{Cost: Resources{800, 1010, 1320, 650}, TimeSecs: 7080},      // level 1
		{Cost: Resources{1395, 1760, 2300, 1130}, TimeSecs: 12327},   // level 2
		{Cost: Resources{1925, 2430, 3180, 1565}, TimeSecs: 17050},   // level 3
		{Cost: Resources{2425, 3060, 4000, 1970}, TimeSecs: 21463},   // level 4
		{Cost: Resources{2900, 3660, 4785, 2355}, TimeSecs: 25657},   // level 5
		{Cost: Resources{3355, 4235, 5535, 2725}, TimeSecs: 29686},   // level 6
		{Cost: Resources{3795, 4790, 6260, 3085}, TimeSecs: 33582},   // level 7
		{Cost: Resources{4220, 5330, 6965, 3430}, TimeSecs: 37368},   // level 8
		{Cost: Resources{4640, 5860, 7655, 3770}, TimeSecs: 41061},   // level 9
		{Cost: Resources{5050, 6375, 8330, 4100}, TimeSecs: 44672},   // level 10
		{Cost: Resources{5450, 6880, 8990, 4425}, TimeSecs: 48211},   // level 11
		{Cost: Resources{5840, 7375, 9635, 4745}, TimeSecs: 51687},   // level 12
		{Cost: Resources{6225, 7860, 10275, 5060}, TimeSecs: 55105},  // level 13
		{Cost: Resources{6605, 8340, 10900, 5370}, TimeSecs: 58470},  // level 14
		{Cost: Resources{6980, 8815, 11520, 5675}, TimeSecs: 61788},  // level 15
		{Cost: Resources{7350, 9280, 12130, 5975}, TimeSecs: 65062},  // level 16
		{Cost: Resources{7715, 9745, 12735, 6270}, TimeSecs: 68296},  // level 17
		{Cost: Resources{8080, 10200, 13330, 6565}, TimeSecs: 71491}, // level 18
		{Cost: Resources{8435, 10650, 13920, 6855}, TimeSecs: 74651}, // level 19
		{Cost: Resources{8790, 11095, 14500, 7140}, TimeSecs: 77778}, // level 20
	},
	3: {
		{}, // index 0 unused
		{Cost: Resources{1150, 1220, 1670, 720}, TimeSecs: 7560},      // level 1
		{Cost: Resources{2000, 2125, 2910, 1255}, TimeSecs: 13163},    // level 2
		{Cost: Resources{2770, 2940, 4020, 1735}, TimeSecs: 18206},    // level 3
		{Cost: Resources{3485, 3700, 5060, 2185}, TimeSecs: 22918},    // level 4
		{Cost: Resources{4165, 4420, 6050, 2610}, TimeSecs: 27397},    // level 5
		{Cost: Resources{4820, 5115, 7000, 3020}, TimeSecs: 31699},    // level 6
		{Cost: Resources{5455, 5785, 7920, 3415}, TimeSecs: 35859},    // level 7
		{Cost: Resources{6070, 6440, 8815, 3800}, TimeSecs: 39902},    // level 8
		{Cost: Resources{6670, 7075, 9685, 4175}, TimeSecs: 43845},    // level 9
		{Cost: Resources{7255, 7700, 10535, 4545}, TimeSecs: 47700},   // level 10
		{Cost: Resources{7830, 8310, 11370, 4905}, TimeSecs: 51480},   // level 11
		{Cost: Resources{8395, 8905, 12190, 5255}, TimeSecs: 55191},   // level 12
		{Cost: Resources{8950, 9495, 13000, 5605}, TimeSecs: 58841},   // level 13
		{Cost: Resources{9495, 10075, 13790, 5945}, TimeSecs: 62434},  // level 14
		{Cost: Resources{10035, 10645, 14575, 6285}, TimeSecs: 65977}, // level 15
		{Cost: Resources{10570, 11210, 15345, 6615}, TimeSecs: 69473}, // level 16
		{Cost: Resources{11095, 11770, 16110, 6945}, TimeSecs: 72926}, // level 17
		{Cost: Resources{11610, 12320, 16865, 7270}, TimeSecs: 76338}, // level 18
		{Cost: Resources{12125, 12865, 17610, 7590}, TimeSecs: 79712}, // level 19
		{Cost: Resources{12635, 13400, 18345, 7910}, TimeSecs: 83051}, // level 20
	},
	4: {
		{}, // index 0 unused
		{Cost: Resources{540, 610, 170, 220}, TimeSecs: 5880},      // level 1
		{Cost: Resources{940, 1060, 295, 385}, TimeSecs: 10238},    // level 2
		{Cost: Resources{1300, 1470, 410, 530}, TimeSecs: 14160},   // level 3
		{Cost: Resources{1635, 1850, 515, 665}, TimeSecs: 17825},   // level 4
		{Cost: Resources{1955, 2210, 615, 795}, TimeSecs: 21309},   // level 5
		{Cost: Resources{2265, 2560, 715, 920}, TimeSecs: 24655},   // level 6
		{Cost: Resources{2560, 2895, 805, 1045}, TimeSecs: 27890},  // level 7
		{Cost: Resources{2850, 3220, 895, 1160}, TimeSecs: 31035},  // level 8
		{Cost: Resources{3130, 3540, 985, 1275}, TimeSecs: 34101},  // level 9
		{Cost: Resources{3405, 3850, 1075, 1390}, TimeSecs: 37100}, // level 10
		{Cost: Resources{3675, 4155, 1160, 1500}, TimeSecs: 40040}, // level 11
		{Cost: Resources{3940, 4455, 1240, 1605}, TimeSecs: 42926}, // level 12
		{Cost: Resources{4205, 4750, 1325, 1710}, TimeSecs: 45765}, // level 13
		{Cost: Resources{4460, 5040, 1405, 1815}, TimeSecs: 48560}, // level 14
		{Cost: Resources{4715, 5325, 1485, 1920}, TimeSecs: 51316}, // level 15
		{Cost: Resources{4960, 5605, 1560, 2020}, TimeSecs: 54035}, // level 16
		{Cost: Resources{5210, 5885, 1640, 2120}, TimeSecs: 56720}, // level 17
		{Cost: Resources{5455, 6160, 1715, 2220}, TimeSecs: 59374}, // level 18
		{Cost: Resources{5695, 6430, 1790, 2320}, TimeSecs: 61998}, // level 19
		{Cost: Resources{5930, 6700, 1870, 2415}, TimeSecs: 64595}, // level 20
	},
	5: {
		{}, // index 0 unused
		{Cost: Resources{1315, 1060, 815, 285}, TimeSecs: 9720},       // level 1
		{Cost: Resources{2290, 1845, 1415, 500}, TimeSecs: 16924},     // level 2
		{Cost: Resources{3170, 2555, 1960, 690}, TimeSecs: 23408},     // level 3
		{Cost: Resources{3990, 3215, 2465, 870}, TimeSecs: 29466},     // level 4
		{Cost: Resources{4770, 3840, 2945, 1040}, TimeSecs: 35224},    // level 5
		{Cost: Resources{5520, 4445, 3410, 1200}, TimeSecs: 40756},    // level 6
		{Cost: Resources{6245, 5030, 3860, 1360}, TimeSecs: 46105},    // level 7
		{Cost: Resources{6950, 5595, 4295, 1515}, TimeSecs: 51302},    // level 8
		{Cost: Resources{7635, 6150, 4715, 1665}, TimeSecs: 56372},    // level 9
		{Cost: Resources{8310, 6690, 5130, 1810}, TimeSecs: 61329},    // level 10
		{Cost: Resources{8965, 7220, 5540, 1950}, TimeSecs: 66188},    // level 11
		{Cost: Resources{9610, 7740, 5940, 2095}, TimeSecs: 70960},    // level 12
		{Cost: Resources{10250, 8250, 6330, 2230}, TimeSecs: 75652},   // level 13
		{Cost: Resources{10875, 8755, 6715, 2365}, TimeSecs: 80273},   // level 14
		{Cost: Resources{11490, 9250, 7100, 2500}, TimeSecs: 84828},   // level 15
		{Cost: Resources{12100, 9740, 7475, 2635}, TimeSecs: 89323},   // level 16
		{Cost: Resources{12700, 10225, 7845, 2765}, TimeSecs: 93762},  // level 17
		{Cost: Resources{13295, 10705, 8215, 2895}, TimeSecs: 98149},  // level 18
		{Cost: Resources{13885, 11175, 8575, 3025}, TimeSecs: 102487}, // level 19
		{Cost: Resources{14465, 11645, 8935, 3150}, TimeSecs: 106780}, // level 20
	},
	6: {
		{}, // index 0 unused
		{Cost: Resources{990, 1145, 1450, 355}, TimeSecs: 12360},       // level 1
		{Cost: Resources{1720, 1995, 2525, 620}, TimeSecs: 21520},      // level 2
		{Cost: Resources{2380, 2755, 3490, 855}, TimeSecs: 29766},      // level 3
		{Cost: Resources{2995, 3470, 4395, 1075}, TimeSecs: 37469},     // level 4
		{Cost: Resources{3580, 4150, 5255, 1285}, TimeSecs: 44791},     // level 5
		{Cost: Resources{4140, 4800, 6080, 1490}, TimeSecs: 51825},     // level 6
		{Cost: Resources{4685, 5430, 6880, 1685}, TimeSecs: 58627},     // level 7
		{Cost: Resources{5210, 6045, 7655, 1875}, TimeSecs: 65236},     // level 8
		{Cost: Resources{5725, 6640, 8410, 2060}, TimeSecs: 71682},     // level 9
		{Cost: Resources{6230, 7225, 9150, 2240}, TimeSecs: 77986},     // level 10
		{Cost: Resources{6725, 7795, 9875, 2415}, TimeSecs: 84165},     // level 11
		{Cost: Resources{7210, 8360, 10585, 2590}, TimeSecs: 90233},    // level 12
		{Cost: Resources{7685, 8910, 11285, 2765}, TimeSecs: 96200},    // level 13
		{Cost: Resources{8155, 9455, 11975, 2930}, TimeSecs: 102075},   // level 14
		{Cost: Resources{8620, 9995, 12655, 3100}, TimeSecs: 107868},   // level 15
		{Cost: Resources{9075, 10520, 13325, 3260}, TimeSecs: 113583},  // level 16
		{Cost: Resources{9525, 11045, 13985, 3425}, TimeSecs: 119228},  // level 17
		{Cost: Resources{9970, 11560, 14640, 3585}, TimeSecs: 124806},  // level 18
		{Cost: Resources{10410, 12075, 15290, 3745}, TimeSecs: 130323}, // level 19
		{Cost: Resources{10850, 12580, 15930, 3900}, TimeSecs: 135782}, // level 20
	},
	7: {
		{}, // index 0 unused
		{Cost: Resources{2135, 875, 1235, 215}, TimeSecs: 15600},      // level 1
		{Cost: Resources{3715, 1520, 2145, 375}, TimeSecs: 27161},     // level 2
		{Cost: Resources{5140, 2105, 2970, 520}, TimeSecs: 37568},     // level 3
		{Cost: Resources{6465, 2645, 3740, 655}, TimeSecs: 47290},     // level 4
		{Cost: Resources{7730, 3165, 4470, 785}, TimeSecs: 56533},     // level 5
		{Cost: Resources{8945, 3660, 5170, 910}, TimeSecs: 65410},     // level 6
		{Cost: Resources{10120, 4140, 5850, 1030}, TimeSecs: 73995},   // level 7
		{Cost: Resources{11260, 4610, 6510, 1145}, TimeSecs: 82337},   // level 8
		{Cost: Resources{12370, 5065, 7155, 1255}, TimeSecs: 90473},   // level 9
		{Cost: Resources{13460, 5510, 7780, 1365}, TimeSecs: 98429},   // level 10
		{Cost: Resources{14525, 5945, 8400, 1475}, TimeSecs: 106228},  // level 11
		{Cost: Resources{15575, 6375, 9005, 1580}, TimeSecs: 113886},  // level 12
		{Cost: Resources{16605, 6795, 9600, 1685}, TimeSecs: 121417},  // level 13
		{Cost: Resources{17620, 7210, 10185, 1790}, TimeSecs: 128833}, // level 14
		{Cost: Resources{18620, 7620, 10765, 1890}, TimeSecs: 136144}, // level 15
		{Cost: Resources{19605, 8025, 11335, 1990}, TimeSecs: 143358}, // level 16
		{Cost: Resources{20580, 8425, 11895, 2090}, TimeSecs: 150482}, // level 17
		{Cost: Resources{21540, 8820, 12455, 2190}, TimeSecs: 157523}, // level 18
		{Cost: Resources{22495, 9210, 13005, 2285}, TimeSecs: 164485}, // level 19
		{Cost: Resources{23435, 9595, 13550, 2380}, TimeSecs: 171375}, // level 20
	},
	8: {
		{}, // index 0 unused
		{Cost: Resources{1125, 1590, 735, 130}, TimeSecs: 28800},      // level 1
		{Cost: Resources{1960, 2770, 1275, 230}, TimeSecs: 50144},     // level 2
		{Cost: Resources{2710, 3835, 1765, 315}, TimeSecs: 69357},     // level 3
		{Cost: Resources{3410, 4825, 2225, 400}, TimeSecs: 87305},     // level 4
		{Cost: Resources{4075, 5770, 2660, 475}, TimeSecs: 104368},    // level 5
		{Cost: Resources{4715, 6675, 3075, 550}, TimeSecs: 120757},    // level 6
		{Cost: Resources{5335, 7550, 3480, 625}, TimeSecs: 136606},    // level 7
		{Cost: Resources{5940, 8400, 3870, 695}, TimeSecs: 152007},    // level 8
		{Cost: Resources{6525, 9230, 4255, 765}, TimeSecs: 167027},    // level 9
		{Cost: Resources{7100, 10045, 4625, 830}, TimeSecs: 181716},   // level 10
		{Cost: Resources{7660, 10840, 4995, 895}, TimeSecs: 196113},   // level 11
		{Cost: Resources{8215, 11620, 5355, 960}, TimeSecs: 210251},   // level 12
		{Cost: Resources{8755, 12390, 5710, 1025}, TimeSecs: 224154},  // level 13
		{Cost: Resources{9290, 13145, 6055, 1085}, TimeSecs: 237845},  // level 14
		{Cost: Resources{9820, 13890, 6400, 1150}, TimeSecs: 251342},  // level 15
		{Cost: Resources{10340, 14625, 6740, 1210}, TimeSecs: 264660}, // level 16
		{Cost: Resources{10850, 15355, 7075, 1270}, TimeSecs: 277812}, // level 17
		{Cost: Resources{11360, 16070, 7405, 1330}, TimeSecs: 290811}, // level 18
		{Cost: Resources{11860, 16780, 7730, 1390}, TimeSecs: 303665}, // level 19
		{Cost: Resources{12360, 17485, 8055, 1445}, TimeSecs: 316385}, // level 20
	},
	11: {
		{}, // index 0 unused
		{Cost: Resources{765, 625, 480, 440}, TimeSecs: 3960},      // level 1
		{Cost: Resources{1330, 1090, 835, 765}, TimeSecs: 6895},    // level 2
		{Cost: Resources{1840, 1505, 1155, 1060}, TimeSecs: 9537},  // level 3
		{Cost: Resources{2320, 1895, 1455, 1335}, TimeSecs: 12004}, // level 4
		{Cost: Resources{2770, 2265, 1740, 1595}, TimeSecs: 14351}, // level 5
		{Cost: Resources{3210, 2620, 2015, 1845}, TimeSecs: 16604}, // level 6
		{Cost: Resources{3630, 2965, 2275, 2085}, TimeSecs: 18783}, // level 7
		{Cost: Resources{4040, 3300, 2535, 2320}, TimeSecs: 20901}, // level 8
		{Cost: Resources{4435, 3625, 2785, 2550}, TimeSecs: 22966}, // level 9
		{Cost: Resources{4825, 3945, 3030, 2775}, TimeSecs: 24986}, // level 10
		{Cost: Resources{5210, 4255, 3270, 2995}, TimeSecs: 26966}, // level 11
		{Cost: Resources{5585, 4565, 3505, 3210}, TimeSecs: 28909}, // level 12
		{Cost: Resources{5955, 4865, 3735, 3425}, TimeSecs: 30821}, // level 13
		{Cost: Resources{6320, 5160, 3965, 3635}, TimeSecs: 32704}, // level 14
		{Cost: Resources{6675, 5455, 4190, 3840}, TimeSecs: 34560}, // level 15
		{Cost: Resources{7030, 5745, 4410, 4045}, TimeSecs: 36391}, // level 16
		{Cost: Resources{7380, 6030, 4630, 4245}, TimeSecs: 38199}, // level 17
		{Cost: Resources{7725, 6310, 4845, 4445}, TimeSecs: 39986}, // level 18
		{Cost: Resources{8065, 6590, 5060, 4640}, TimeSecs: 41754}, // level 19
		{Cost: Resources{8405, 6865, 5275, 4835}, TimeSecs: 43503}, // level 20
	},
	12: {
		{}, // index 0 unused
		{Cost: Resources{1115, 590, 795, 440}, TimeSecs: 5160},      // level 1
		{Cost: Resources{1940, 1025, 1385, 765}, TimeSecs: 8984},    // level 2
		{Cost: Resources{2685, 1420, 1915, 1060}, TimeSecs: 12426},  // level 3
		{Cost: Resources{3380, 1790, 2410, 1335}, TimeSecs: 15642},  // level 4
		{Cost: Resources{4040, 2140, 2880, 1595}, TimeSecs: 18699},  // level 5
		{Cost: Resources{4675, 2475, 3335, 1845}, TimeSecs: 21636},  // level 6
		{Cost: Resources{5290, 2800, 3770, 2085}, TimeSecs: 24475},  // level 7
		{Cost: Resources{5885, 3115, 4195, 2320}, TimeSecs: 27235},  // level 8
		{Cost: Resources{6465, 3420, 4610, 2550}, TimeSecs: 29926},  // level 9
		{Cost: Resources{7035, 3725, 5015, 2775}, TimeSecs: 32557},  // level 10
		{Cost: Resources{7595, 4020, 5415, 2995}, TimeSecs: 35137},  // level 11
		{Cost: Resources{8140, 4305, 5805, 3210}, TimeSecs: 37670},  // level 12
		{Cost: Resources{8680, 4590, 6190, 3425}, TimeSecs: 40161},  // level 13
		{Cost: Resources{9210, 4875, 6565, 3635}, TimeSecs: 42614},  // level 14
		{Cost: Resources{9730, 5150, 6940, 3840}, TimeSecs: 45032},  // level 15
		{Cost: Resources{10245, 5420, 7305, 4045}, TimeSecs: 47418}, // level 16
		{Cost: Resources{10755, 5690, 7670, 4245}, TimeSecs: 49775}, // level 17
		{Cost: Resources{11260, 5960, 8030, 4445}, TimeSecs: 52104}, // level 18
		{Cost: Resources{11755, 6220, 8380, 4640}, TimeSecs: 54407}, // level 19
		{Cost: Resources{12250, 6480, 8735, 4835}, TimeSecs: 56686}, // level 20
	},
	13: {
		{}, // index 0 unused
		{Cost: Resources{1010, 940, 1390, 650}, TimeSecs: 5400},       // level 1
		{Cost: Resources{1760, 1635, 2420, 1130}, TimeSecs: 9402},     // level 2
		{Cost: Resources{2430, 2265, 3345, 1565}, TimeSecs: 13004},    // level 3
		{Cost: Resources{3060, 2850, 4215, 1970}, TimeSecs: 16370},    // level 4
		{Cost: Resources{3660, 3405, 5035, 2355}, TimeSecs: 19569},    // level 5
		{Cost: Resources{4235, 3940, 5830, 2725}, TimeSecs: 22642},    // level 6
		{Cost: Resources{4790, 4460, 6595, 3085}, TimeSecs: 25614},    // level 7
		{Cost: Resources{5330, 4960, 7335, 3430}, TimeSecs: 28501},    // level 8
		{Cost: Resources{5860, 5450, 8060, 3770}, TimeSecs: 31318},    // level 9
		{Cost: Resources{6375, 5930, 8770, 4100}, TimeSecs: 34072},    // level 10
		{Cost: Resources{6880, 6400, 9465, 4425}, TimeSecs: 36771},    // level 11
		{Cost: Resources{7375, 6860, 10150, 4745}, TimeSecs: 39422},   // level 12
		{Cost: Resources{7860, 7315, 10820, 5060}, TimeSecs: 42029},   // level 13
		{Cost: Resources{8340, 7765, 11480, 5370}, TimeSecs: 44596},   // level 14
		{Cost: Resources{8815, 8205, 12130, 5675}, TimeSecs: 47127},   // level 15
		{Cost: Resources{9280, 8640, 12775, 5975}, TimeSecs: 49624},   // level 16
		{Cost: Resources{9745, 9065, 13410, 6270}, TimeSecs: 52090},   // level 17
		{Cost: Resources{10200, 9490, 14035, 6565}, TimeSecs: 54527},  // level 18
		{Cost: Resources{10650, 9910, 14655, 6855}, TimeSecs: 56937},  // level 19
		{Cost: Resources{11095, 10325, 15270, 7140}, TimeSecs: 59322}, // level 20
	},
	14: {
		{}, // index 0 unused
		{Cost: Resources{1220, 800, 550, 510}, TimeSecs: 5160},      // level 1
		{Cost: Resources{2125, 1395, 960, 890}, TimeSecs: 8984},     // level 2
		{Cost: Resources{2940, 1925, 1325, 1230}, TimeSecs: 12426},  // level 3
		{Cost: Resources{3700, 2425, 1665, 1545}, TimeSecs: 15642},  // level 4
		{Cost: Resources{4420, 2900, 1995, 1850}, TimeSecs: 18699},  // level 5
		{Cost: Resources{5115, 3355, 2305, 2140}, TimeSecs: 21636},  // level 6
		{Cost: Resources{5785, 3795, 2610, 2420}, TimeSecs: 24475},  // level 7
		{Cost: Resources{6440, 4220, 2905, 2690}, TimeSecs: 27235},  // level 8
		{Cost: Resources{7075, 4640, 3190, 2960}, TimeSecs: 29926},  // level 9
		{Cost: Resources{7700, 5050, 3470, 3220}, TimeSecs: 32557},  // level 10
		{Cost: Resources{8310, 5450, 3745, 3475}, TimeSecs: 35137},  // level 11
		{Cost: Resources{8905, 5840, 4015, 3725}, TimeSecs: 37670},  // level 12
		{Cost: Resources{9495, 6225, 4280, 3970}, TimeSecs: 40161},  // level 13
		{Cost: Resources{10075, 6605, 4540, 4210}, TimeSecs: 42614}, // level 14
		{Cost: Resources{10645, 6980, 4800, 4450}, TimeSecs: 45032}, // level 15
		{Cost: Resources{11210, 7350, 5055, 4685}, TimeSecs: 47418}, // level 16
		{Cost: Resources{11770, 7715, 5305, 4920}, TimeSecs: 49775}, // level 17
		{Cost: Resources{12320, 8080, 5555, 5150}, TimeSecs: 52104}, // level 18
		{Cost: Resources{12865, 8435, 5800, 5375}, TimeSecs: 54407}, // level 19
		{Cost: Resources{13400, 8790, 6040, 5605}, TimeSecs: 56686}, // level 20
	},
	15: {
		{}, // index 0 unused
		{Cost: Resources{1345, 995, 1115, 345}, TimeSecs: 9000},       // level 1
		{Cost: Resources{2340, 1730, 1940, 595}, TimeSecs: 15670},     // level 2
		{Cost: Resources{3240, 2395, 2685, 825}, TimeSecs: 21674},     // level 3
		{Cost: Resources{4075, 3015, 3380, 1040}, TimeSecs: 27283},    // level 4
		{Cost: Resources{4875, 3605, 4040, 1240}, TimeSecs: 32615},    // level 5
		{Cost: Resources{5640, 4170, 4675, 1435}, TimeSecs: 37737},    // level 6
		{Cost: Resources{6380, 4720, 5290, 1625}, TimeSecs: 42689},    // level 7
		{Cost: Resources{7100, 5250, 5885, 1810}, TimeSecs: 47502},    // level 8
		{Cost: Resources{7800, 5770, 6465, 1985}, TimeSecs: 52196},    // level 9
		{Cost: Resources{8485, 6280, 7035, 2160}, TimeSecs: 56786},    // level 10
		{Cost: Resources{9160, 6775, 7595, 2330}, TimeSecs: 61285},    // level 11
		{Cost: Resources{9820, 7265, 8140, 2500}, TimeSecs: 65703},    // level 12
		{Cost: Resources{10470, 7745, 8680, 2665}, TimeSecs: 70048},   // level 13
		{Cost: Resources{11110, 8215, 9210, 2830}, TimeSecs: 74327},   // level 14
		{Cost: Resources{11740, 8685, 9730, 2990}, TimeSecs: 78544},   // level 15
		{Cost: Resources{12360, 9145, 10245, 3145}, TimeSecs: 82706},  // level 16
		{Cost: Resources{12975, 9600, 10755, 3305}, TimeSecs: 86816},  // level 17
		{Cost: Resources{13580, 10045, 11260, 3460}, TimeSecs: 90878}, // level 18
		{Cost: Resources{14180, 10490, 11755, 3610}, TimeSecs: 94895}, // level 19
		{Cost: Resources{14775, 10930, 12250, 3765}, TimeSecs: 98870}, // level 20
	},
	16: {
		{}, // index 0 unused
		{Cost: Resources{1085, 1235, 1185, 240}, TimeSecs: 10680},      // level 1
		{Cost: Resources{1885, 2150, 2065, 420}, TimeSecs: 18595},      // level 2
		{Cost: Resources{2610, 2975, 2860, 580}, TimeSecs: 25720},      // level 3
		{Cost: Resources{3285, 3745, 3595, 730}, TimeSecs: 32376},      // level 4
		{Cost: Resources{3925, 4475, 4300, 870}, TimeSecs: 38703},      // level 5
		{Cost: Resources{4540, 5180, 4975, 1005}, TimeSecs: 44781},     // level 6
		{Cost: Resources{5140, 5860, 5630, 1140}, TimeSecs: 50658},     // level 7
		{Cost: Resources{5720, 6520, 6265, 1265}, TimeSecs: 56369},     // level 8
		{Cost: Resources{6285, 7160, 6880, 1390}, TimeSecs: 61939},     // level 9
		{Cost: Resources{6835, 7790, 7485, 1515}, TimeSecs: 67386},     // level 10
		{Cost: Resources{7375, 8410, 8080, 1635}, TimeSecs: 72725},     // level 11
		{Cost: Resources{7910, 9015, 8665, 1750}, TimeSecs: 77968},     // level 12
		{Cost: Resources{8430, 9610, 9235, 1870}, TimeSecs: 83124},     // level 13
		{Cost: Resources{8945, 10200, 9800, 1980}, TimeSecs: 88201},    // level 14
		{Cost: Resources{9455, 10780, 10355, 2095}, TimeSecs: 93206},   // level 15
		{Cost: Resources{9955, 11350, 10905, 2205}, TimeSecs: 98145},   // level 16
		{Cost: Resources{10450, 11915, 11445, 2315}, TimeSecs: 103022}, // level 17
		{Cost: Resources{10940, 12470, 11980, 2425}, TimeSecs: 107842}, // level 18
		{Cost: Resources{11425, 13020, 12510, 2530}, TimeSecs: 112609}, // level 19
		{Cost: Resources{11900, 13565, 13035, 2635}, TimeSecs: 117326}, // level 20
	},
	17: {
		{}, // index 0 unused
		{Cost: Resources{2365, 735, 885, 215}, TimeSecs: 14400},      // level 1
		{Cost: Resources{4120, 1275, 1540, 375}, TimeSecs: 25072},    // level 2
		{Cost: Resources{5700, 1765, 2125, 520}, TimeSecs: 34678},    // level 3
		{Cost: Resources{7175, 2225, 2680, 655}, TimeSecs: 43653},    // level 4
		{Cost: Resources{8575, 2660, 3200, 785}, TimeSecs: 52184},    // level 5
		{Cost: Resources{9925, 3075, 3705, 910}, TimeSecs: 60379},    // level 6
		{Cost: Resources{11225, 3480, 4190, 1030}, TimeSecs: 68303},  // level 7
		{Cost: Resources{12490, 3870, 4660, 1145}, TimeSecs: 76004},  // level 8
		{Cost: Resources{13725, 4255, 5125, 1255}, TimeSecs: 83513},  // level 9
		{Cost: Resources{14935, 4625, 5575, 1365}, TimeSecs: 90858},  // level 10
		{Cost: Resources{16115, 4995, 6015, 1475}, TimeSecs: 98057},  // level 11
		{Cost: Resources{17280, 5355, 6450, 1580}, TimeSecs: 105125}, // level 12
		{Cost: Resources{18420, 5710, 6875, 1685}, TimeSecs: 112077}, // level 13
		{Cost: Resources{19545, 6055, 7295, 1790}, TimeSecs: 118923}, // level 14
		{Cost: Resources{20655, 6400, 7710, 1890}, TimeSecs: 125671}, // level 15
		{Cost: Resources{21750, 6740, 8115, 1990}, TimeSecs: 132330}, // level 16
		{Cost: Resources{22830, 7075, 8520, 2090}, TimeSecs: 138906}, // level 17
		{Cost: Resources{23900, 7405, 8920, 2190}, TimeSecs: 145405}, // level 18
		{Cost: Resources{24955, 7730, 9315, 2285}, TimeSecs: 151833}, // level 19
		{Cost: Resources{26000, 8055, 9705, 2380}, TimeSecs: 158193}, // level 20
	},
	18: {
		{}, // index 0 unused
		{Cost: Resources{1065, 1415, 735, 95}, TimeSecs: 28800},       // level 1
		{Cost: Resources{1855, 2465, 1275, 170}, TimeSecs: 50144},     // level 2
		{Cost: Resources{2570, 3410, 1765, 235}, TimeSecs: 69357},     // level 3
		{Cost: Resources{3235, 4295, 2225, 295}, TimeSecs: 87305},     // level 4
		{Cost: Resources{3865, 5135, 2660, 350}, TimeSecs: 104368},    // level 5
		{Cost: Resources{4470, 5940, 3075, 405}, TimeSecs: 120757},    // level 6
		{Cost: Resources{5060, 6720, 3480, 460}, TimeSecs: 136606},    // level 7
		{Cost: Resources{5630, 7475, 3870, 510}, TimeSecs: 152007},    // level 8
		{Cost: Resources{6185, 8215, 4255, 560}, TimeSecs: 167027},    // level 9
		{Cost: Resources{6730, 8940, 4625, 610}, TimeSecs: 181716},    // level 10
		{Cost: Resources{7265, 9645, 4995, 660}, TimeSecs: 196113},    // level 11
		{Cost: Resources{7785, 10340, 5355, 705}, TimeSecs: 210251},   // level 12
		{Cost: Resources{8300, 11025, 5710, 750}, TimeSecs: 224154},   // level 13
		{Cost: Resources{8810, 11700, 6055, 800}, TimeSecs: 237845},   // level 14
		{Cost: Resources{9310, 12365, 6400, 845}, TimeSecs: 251342},   // level 15
		{Cost: Resources{9800, 13020, 6740, 890}, TimeSecs: 264660},   // level 16
		{Cost: Resources{10290, 13665, 7075, 930}, TimeSecs: 277812},  // level 17
		{Cost: Resources{10770, 14305, 7405, 975}, TimeSecs: 290811},  // level 18
		{Cost: Resources{11245, 14935, 7730, 1020}, TimeSecs: 303665}, // level 19
		{Cost: Resources{11720, 15565, 8055, 1060}, TimeSecs: 316385}, // level 20
	},
	21: {
		{}, // index 0 unused
		{Cost: Resources{800, 1010, 585, 370}, TimeSecs: 4920},      // level 1
		{Cost: Resources{1395, 1760, 1020, 645}, TimeSecs: 8566},    // level 2
		{Cost: Resources{1925, 2430, 1410, 890}, TimeSecs: 11848},   // level 3
		{Cost: Resources{2425, 3060, 1775, 1120}, TimeSecs: 14915},  // level 4
		{Cost: Resources{2900, 3660, 2120, 1340}, TimeSecs: 17830},  // level 5
		{Cost: Resources{3355, 4235, 2455, 1550}, TimeSecs: 20629},  // level 6
		{Cost: Resources{3795, 4790, 2775, 1755}, TimeSecs: 23337},  // level 7
		{Cost: Resources{4220, 5330, 3090, 1955}, TimeSecs: 25968},  // level 8
		{Cost: Resources{4640, 5860, 3395, 2145}, TimeSecs: 28534},  // level 9
		{Cost: Resources{5050, 6375, 3690, 2335}, TimeSecs: 31043},  // level 10
		{Cost: Resources{5450, 6880, 3985, 2520}, TimeSecs: 33503},  // level 11
		{Cost: Resources{5840, 7375, 4270, 2700}, TimeSecs: 35918},  // level 12
		{Cost: Resources{6225, 7860, 4555, 2880}, TimeSecs: 38293},  // level 13
		{Cost: Resources{6605, 8340, 4830, 3055}, TimeSecs: 40632},  // level 14
		{Cost: Resources{6980, 8815, 5105, 3230}, TimeSecs: 42938},  // level 15
		{Cost: Resources{7350, 9280, 5375, 3400}, TimeSecs: 45213},  // level 16
		{Cost: Resources{7715, 9745, 5645, 3570}, TimeSecs: 47460},  // level 17
		{Cost: Resources{8080, 10200, 5905, 3735}, TimeSecs: 49680}, // level 18
		{Cost: Resources{8435, 10650, 6170, 3900}, TimeSecs: 51876}, // level 19
		{Cost: Resources{8790, 11095, 6425, 4065}, TimeSecs: 54049}, // level 20
	},
	22: {
		{}, // index 0 unused
		{Cost: Resources{1080, 1150, 1495, 580}, TimeSecs: 6120},      // level 1
		{Cost: Resources{1880, 2000, 2605, 1010}, TimeSecs: 10656},    // level 2
		{Cost: Resources{2600, 2770, 3600, 1395}, TimeSecs: 14738},    // level 3
		{Cost: Resources{3275, 3485, 4530, 1760}, TimeSecs: 18552},    // level 4
		{Cost: Resources{3915, 4165, 5420, 2100}, TimeSecs: 22178},    // level 5
		{Cost: Resources{4530, 4820, 6270, 2430}, TimeSecs: 25661},    // level 6
		{Cost: Resources{5125, 5455, 7090, 2750}, TimeSecs: 29029},    // level 7
		{Cost: Resources{5700, 6070, 7890, 3060}, TimeSecs: 32302},    // level 8
		{Cost: Resources{6265, 6670, 8670, 3365}, TimeSecs: 35493},    // level 9
		{Cost: Resources{6815, 7255, 9435, 3660}, TimeSecs: 38615},    // level 10
		{Cost: Resources{7355, 7830, 10180, 3950}, TimeSecs: 41674},   // level 11
		{Cost: Resources{7885, 8395, 10915, 4235}, TimeSecs: 44678},   // level 12
		{Cost: Resources{8405, 8950, 11635, 4515}, TimeSecs: 47633},   // level 13
		{Cost: Resources{8920, 9495, 12345, 4790}, TimeSecs: 50542},   // level 14
		{Cost: Resources{9425, 10035, 13045, 5060}, TimeSecs: 53410},  // level 15
		{Cost: Resources{9925, 10570, 13740, 5330}, TimeSecs: 56240},  // level 16
		{Cost: Resources{10420, 11095, 14420, 5595}, TimeSecs: 59035}, // level 17
		{Cost: Resources{10905, 11610, 15095, 5855}, TimeSecs: 61797}, // level 18
		{Cost: Resources{11385, 12125, 15765, 6115}, TimeSecs: 64529}, // level 19
		{Cost: Resources{11865, 12635, 16425, 6370}, TimeSecs: 67232}, // level 20
	},
	23: {
		{}, // index 0 unused
		{Cost: Resources{645, 575, 170, 220}, TimeSecs: 5880},      // level 1
		{Cost: Resources{1125, 1000, 295, 385}, TimeSecs: 10238},   // level 2
		{Cost: Resources{1555, 1385, 410, 530}, TimeSecs: 14160},   // level 3
		{Cost: Resources{1955, 1745, 515, 665}, TimeSecs: 17825},   // level 4
		{Cost: Resources{2335, 2085, 615, 795}, TimeSecs: 21309},   // level 5
		{Cost: Resources{2705, 2410, 715, 920}, TimeSecs: 24655},   // level 6
		{Cost: Resources{3060, 2725, 805, 1045}, TimeSecs: 27890},  // level 7
		{Cost: Resources{3405, 3035, 895, 1160}, TimeSecs: 31035},  // level 8
		{Cost: Resources{3740, 3335, 985, 1275}, TimeSecs: 34101},  // level 9
		{Cost: Resources{4070, 3630, 1075, 1390}, TimeSecs: 37100}, // level 10
		{Cost: Resources{4390, 3915, 1160, 1500}, TimeSecs: 40040}, // level 11
		{Cost: Resources{4710, 4200, 1240, 1605}, TimeSecs: 42926}, // level 12
		{Cost: Resources{5020, 4475, 1325, 1710}, TimeSecs: 45765}, // level 13
		{Cost: Resources{5325, 4750, 1405, 1815}, TimeSecs: 48560}, // level 14
		{Cost: Resources{5630, 5020, 1485, 1920}, TimeSecs: 51316}, // level 15
		{Cost: Resources{5925, 5285, 1560, 2020}, TimeSecs: 54035}, // level 16
		{Cost: Resources{6220, 5545, 1640, 2120}, TimeSecs: 56720}, // level 17
		{Cost: Resources{6515, 5805, 1715, 2220}, TimeSecs: 59374}, // level 18
		{Cost: Resources{6800, 6065, 1790, 2320}, TimeSecs: 61998}, // level 19
		{Cost: Resources{7085, 6315, 1870, 2415}, TimeSecs: 64595}, // level 20
	},
	24: {
		{}, // index 0 unused
		{Cost: Resources{1275, 1625, 905, 290}, TimeSecs: 9240},       // level 1
		{Cost: Resources{2220, 2830, 1575, 505}, TimeSecs: 16088},     // level 2
		{Cost: Resources{3070, 3915, 2180, 700}, TimeSecs: 22252},     // level 3
		{Cost: Resources{3865, 4925, 2745, 880}, TimeSecs: 28010},     // level 4
		{Cost: Resources{4620, 5890, 3280, 1050}, TimeSecs: 33485},    // level 5
		{Cost: Resources{5345, 6815, 3795, 1215}, TimeSecs: 38743},    // level 6
		{Cost: Resources{6050, 7710, 4295, 1375}, TimeSecs: 43828},    // level 7
		{Cost: Resources{6730, 8575, 4775, 1530}, TimeSecs: 48769},    // level 8
		{Cost: Resources{7395, 9425, 5250, 1680}, TimeSecs: 53588},    // level 9
		{Cost: Resources{8045, 10255, 5710, 1830}, TimeSecs: 58300},   // level 10
		{Cost: Resources{8680, 11065, 6165, 1975}, TimeSecs: 62920},   // level 11
		{Cost: Resources{9310, 11865, 6605, 2115}, TimeSecs: 67455},   // level 12
		{Cost: Resources{9925, 12650, 7045, 2255}, TimeSecs: 71916},   // level 13
		{Cost: Resources{10530, 13420, 7475, 2395}, TimeSecs: 76309},  // level 14
		{Cost: Resources{11125, 14180, 7900, 2530}, TimeSecs: 80639},  // level 15
		{Cost: Resources{11715, 14935, 8315, 2665}, TimeSecs: 84912},  // level 16
		{Cost: Resources{12300, 15675, 8730, 2795}, TimeSecs: 89131},  // level 17
		{Cost: Resources{12875, 16410, 9140, 2930}, TimeSecs: 93302},  // level 18
		{Cost: Resources{13445, 17135, 9540, 3060}, TimeSecs: 97426},  // level 19
		{Cost: Resources{14005, 17850, 9940, 3185}, TimeSecs: 101507}, // level 20
	},
	25: {
		{}, // index 0 unused
		{Cost: Resources{1310, 1205, 1080, 500}, TimeSecs: 9480},       // level 1
		{Cost: Resources{2280, 2100, 1880, 870}, TimeSecs: 16506},      // level 2
		{Cost: Resources{3155, 2900, 2600, 1205}, TimeSecs: 22830},     // level 3
		{Cost: Resources{3970, 3655, 3275, 1515}, TimeSecs: 28738},     // level 4
		{Cost: Resources{4745, 4365, 3915, 1810}, TimeSecs: 34355},     // level 5
		{Cost: Resources{5495, 5055, 4530, 2095}, TimeSecs: 39749},     // level 6
		{Cost: Resources{6215, 5715, 5125, 2370}, TimeSecs: 44966},     // level 7
		{Cost: Resources{6915, 6360, 5700, 2640}, TimeSecs: 50036},     // level 8
		{Cost: Resources{7595, 6990, 6265, 2900}, TimeSecs: 54980},     // level 9
		{Cost: Resources{8265, 7605, 6815, 3155}, TimeSecs: 59815},     // level 10
		{Cost: Resources{8920, 8205, 7355, 3405}, TimeSecs: 64554},     // level 11
		{Cost: Resources{9565, 8795, 7885, 3650}, TimeSecs: 69208},     // level 12
		{Cost: Resources{10195, 9380, 8405, 3890}, TimeSecs: 73784},    // level 13
		{Cost: Resources{10820, 9950, 8920, 4130}, TimeSecs: 78291},    // level 14
		{Cost: Resources{11435, 10515, 9425, 4365}, TimeSecs: 82733},   // level 15
		{Cost: Resources{12040, 11075, 9925, 4595}, TimeSecs: 87117},   // level 16
		{Cost: Resources{12635, 11625, 10420, 4825}, TimeSecs: 91447},  // level 17
		{Cost: Resources{13230, 12170, 10905, 5050}, TimeSecs: 95725},  // level 18
		{Cost: Resources{13815, 12705, 11385, 5270}, TimeSecs: 99957},  // level 19
		{Cost: Resources{14390, 13240, 11865, 5495}, TimeSecs: 104144}, // level 20
	},
	26: {
		{}, // index 0 unused
		{Cost: Resources{1200, 1480, 1640, 450}, TimeSecs: 11160},      // level 1
		{Cost: Resources{2090, 2575, 2860, 785}, TimeSecs: 19431},      // level 2
		{Cost: Resources{2890, 3565, 3955, 1085}, TimeSecs: 26876},     // level 3
		{Cost: Resources{3640, 4485, 4975, 1365}, TimeSecs: 33831},     // level 4
		{Cost: Resources{4350, 5365, 5950, 1630}, TimeSecs: 40443},     // level 5
		{Cost: Resources{5030, 6205, 6885, 1885}, TimeSecs: 46793},     // level 6
		{Cost: Resources{5690, 7020, 7785, 2135}, TimeSecs: 52935},     // level 7
		{Cost: Resources{6335, 7810, 8665, 2375}, TimeSecs: 58903},     // level 8
		{Cost: Resources{6960, 8585, 9520, 2610}, TimeSecs: 64723},     // level 9
		{Cost: Resources{7570, 9340, 10360, 2840}, TimeSecs: 70415},    // level 10
		{Cost: Resources{8170, 10080, 11180, 3065}, TimeSecs: 75994},   // level 11
		{Cost: Resources{8760, 10805, 11985, 3285}, TimeSecs: 81472},   // level 12
		{Cost: Resources{9340, 11520, 12775, 3500}, TimeSecs: 86860},   // level 13
		{Cost: Resources{9910, 12225, 13560, 3715}, TimeSecs: 92165},   // level 14
		{Cost: Resources{10475, 12915, 14325, 3925}, TimeSecs: 97395},  // level 15
		{Cost: Resources{11030, 13600, 15085, 4135}, TimeSecs: 102556}, // level 16
		{Cost: Resources{11575, 14275, 15835, 4340}, TimeSecs: 107652}, // level 17
		{Cost: Resources{12115, 14945, 16575, 4545}, TimeSecs: 112689}, // level 18
		{Cost: Resources{12655, 15605, 17310, 4745}, TimeSecs: 117670}, // level 19
		{Cost: Resources{13185, 16260, 18035, 4945}, TimeSecs: 122599}, // level 20
	},
	27: {
		{}, // index 0 unused
		{Cost: Resources{2250, 1330, 835, 230}, TimeSecs: 16800},      // level 1
		{Cost: Resources{3915, 2315, 1455, 400}, TimeSecs: 29250},     // level 2
		{Cost: Resources{5420, 3200, 2015, 550}, TimeSecs: 40458},     // level 3
		{Cost: Resources{6820, 4025, 2535, 690}, TimeSecs: 50928},     // level 4
		{Cost: Resources{8155, 4815, 3030, 825}, TimeSecs: 60881},     // level 5
		{Cost: Resources{9435, 5570, 3510, 955}, TimeSecs: 70442},     // level 6
		{Cost: Resources{10670, 6300, 3970, 1085}, TimeSecs: 79687},   // level 7
		{Cost: Resources{11875, 7010, 4415, 1205}, TimeSecs: 88671},   // level 8
		{Cost: Resources{13050, 7705, 4850, 1325}, TimeSecs: 97432},   // level 9
		{Cost: Resources{14195, 8380, 5280, 1440}, TimeSecs: 106001},  // level 10
		{Cost: Resources{15320, 9045, 5695, 1555}, TimeSecs: 114399},  // level 11
		{Cost: Resources{16425, 9695, 6110, 1665}, TimeSecs: 122646},  // level 12
		{Cost: Resources{17510, 10340, 6510, 1775}, TimeSecs: 130757}, // level 13
		{Cost: Resources{18580, 10970, 6910, 1885}, TimeSecs: 138743}, // level 14
		{Cost: Resources{19635, 11595, 7300, 1995}, TimeSecs: 146616}, // level 15
		{Cost: Resources{20675, 12205, 7690, 2100}, TimeSecs: 154385}, // level 16
		{Cost: Resources{21705, 12815, 8070, 2205}, TimeSecs: 162057}, // level 17
		{Cost: Resources{22720, 13415, 8450, 2305}, TimeSecs: 169640}, // level 18
		{Cost: Resources{23725, 14005, 8820, 2410}, TimeSecs: 177138}, // level 19
		{Cost: Resources{24720, 14595, 9190, 2510}, TimeSecs: 184558}, // level 20
	},
	28: {
		{}, // index 0 unused
		{Cost: Resources{1135, 1710, 770, 130}, TimeSecs: 28800},      // level 1
		{Cost: Resources{1980, 2975, 1340, 230}, TimeSecs: 50144},     // level 2
		{Cost: Resources{2735, 4115, 1850, 315}, TimeSecs: 69357},     // level 3
		{Cost: Resources{3445, 5180, 2330, 400}, TimeSecs: 87305},     // level 4
		{Cost: Resources{4120, 6190, 2785, 475}, TimeSecs: 104368},    // level 5
		{Cost: Resources{4765, 7165, 3220, 550}, TimeSecs: 120757},    // level 6
		{Cost: Resources{5390, 8105, 3645, 625}, TimeSecs: 136606},    // level 7
		{Cost: Resources{6000, 9015, 4055, 695}, TimeSecs: 152007},    // level 8
		{Cost: Resources{6590, 9910, 4455, 765}, TimeSecs: 167027},    // level 9
		{Cost: Resources{7170, 10780, 4850, 830}, TimeSecs: 181716},   // level 10
		{Cost: Resources{7740, 11635, 5230, 895}, TimeSecs: 196113},   // level 11
		{Cost: Resources{8300, 12470, 5610, 960}, TimeSecs: 210251},   // level 12
		{Cost: Resources{8845, 13295, 5980, 1025}, TimeSecs: 224154},  // level 13
		{Cost: Resources{9385, 14110, 6345, 1085}, TimeSecs: 237845},  // level 14
		{Cost: Resources{9920, 14910, 6705, 1150}, TimeSecs: 251342},  // level 15
		{Cost: Resources{10445, 15700, 7060, 1210}, TimeSecs: 264660}, // level 16
		{Cost: Resources{10965, 16480, 7410, 1270}, TimeSecs: 277812}, // level 17
		{Cost: Resources{11480, 17250, 7760, 1330}, TimeSecs: 290811}, // level 18
		{Cost: Resources{11985, 18015, 8100, 1390}, TimeSecs: 303665}, // level 19
		{Cost: Resources{12485, 18765, 8440, 1445}, TimeSecs: 316385}, // level 20
	},
}
